package chatgpt

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"golang.org/x/oauth2"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const dynamic = "dynamic_agent_client"

var invalidIdentity = errors.New("ChatGPT identity verification failed, restart sign-in")

/* Login authorizes one account using a new or previously issued registration. */
func (c *Client) Login(ctx context.Context, id string, present func(string)) (account Account, err error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	// A deadline can expire while waiting for the callback, exchange or signing keys.
	defer func() {
		if errors.Is(err, context.DeadlineExceeded) {
			err = fmt.Errorf("ChatGPT sign-in timed out, try again with the same sign-in command (%w)", context.DeadlineExceeded)
		} else if errors.Is(err, connectionFailed) {
			err = errors.New("ChatGPT sign-in failed, check your connection and try again with the same sign-in command")
		}
	}()
	d, err := c.read(ctx)
	if err != nil {
		return Account{}, err
	}
	old, found := d.Accounts[id]
	if id != "" && !found {
		return Account{}, loginRequired
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return Account{}, errors.New("cannot start local ChatGPT callback")
	}
	defer listener.Close()
	redirect := "http://" + listener.Addr().String() + "/auth/callback"
	verifier := oauth2.GenerateVerifier()
	state, nonce := rand.Text(), rand.Text()
	q := url.Values{"client_id": {id}, "ext_agent_host_id": {d.Host}, "redirect_uri": {redirect}, "response_type": {"code"}, "resource": {resource}, "scope": {"openid profile email offline_access resource.invoke " + planScope}, "state": {state}, "nonce": {nonce}, "code_challenge_method": {"S256"}, "code_challenge": {oauth2.S256ChallengeFromVerifier(verifier)}}
	if !found {
		q.Set("client_id", dynamic)
		q.Set("agent_name_hint", "Vulpine Harness")
	}
	result := make(chan url.Values, 1)
	var once sync.Once
	server := http.Server{ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, MaxHeaderBytes: 16384, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.Host != listener.Addr().String() || r.URL.Path != "/auth/callback" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		io.WriteString(w, "Return to Vulpine Harness to check sign-in. You can close this page.")
		once.Do(func() { result <- r.URL.Query() })
	})}
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			once.Do(func() { result <- nil })
		}
	}()
	defer server.Close()
	present(issuer + "/api/accounts/authorize?" + q.Encode())
	var callback url.Values
	select {
	case <-ctx.Done():
		return Account{}, ctx.Err()
	case callback = <-result:
	}
	if callback.Get("state") != state || len(callback["state"]) != 1 {
		return Account{}, errors.New("invalid ChatGPT callback state, restart sign-in")
	}
	if callback.Get("error") != "" || len(callback["code"]) != 1 || callback.Get("code") == "" {
		return Account{}, errors.New("ChatGPT sign-in denied or incomplete, authorize plan usage to continue")
	}
	issued := callback.Get("client_id")
	if !found {
		id = issued
	}
	if len(callback["client_id"]) > 1 || !validID(id) || id == dynamic || (issued != "" && issued != id) {
		return Account{}, errors.New("invalid ChatGPT registration, retry sign-in")
	}
	grant, err := c.form(ctx, "token", url.Values{"grant_type": {"authorization_code"}, "code": {callback.Get("code")}, "client_id": {id}, "resource": {resource}, "redirect_uri": {redirect}, "code_verifier": {verifier}})
	if err != nil {
		return Account{}, err
	}
	if !allowed(grant.Scope) || grant.Refresh == "" {
		return Account{}, errors.New("ChatGPT plan permission missing, run vulpine config login and allow plan use")
	}
	ident, err := c.verify(ctx, grant.Identity, id, nonce)
	if err != nil {
		return Account{}, err
	}
	a := record{ID: id, Email: ident.Email, Subject: ident.Sub, Access: grant.Access, Refresh: grant.Refresh, Scope: grant.Scope, Expires: time.Now().Unix() + grant.Lifetime}
	if err := c.save(ctx, a, old.Generation); err != nil {
		return Account{}, err
	}
	return a.summary(), nil
}

type identity struct {
	Iss, Sub, Email, Nonce string
	Aud                    json.RawMessage
	Exp                    int64
}

/* verify accepts only RS256 from the issuer's published signing keys. */
func (c *Client) verify(ctx context.Context, raw, id, nonce string) (identity, error) {
	var claims identity
	bad := identity{}
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return bad, invalidIdentity
	}
	decode := base64.RawURLEncoding.DecodeString
	header, err := decode(parts[0])
	var h struct{ Alg, Kid string }
	if err != nil || json.Unmarshal(header, &h) != nil || h.Alg != "RS256" || h.Kid == "" {
		return bad, invalidIdentity
	}
	sig, err := decode(parts[2])
	if err != nil {
		return bad, invalidIdentity
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", issuer+"/.well-known/jwks.json", nil)
	resp, err := c.send(req)
	if err != nil {
		return bad, err
	}
	defer resp.Body.Close()
	var set struct {
		Keys []struct{ Kid, Kty, Alg, Use, N, E string }
	}
	if resp.StatusCode != 200 {
		return bad, authorizationFailure(resp.StatusCode, "sign-in", invalidIdentity)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&set); err != nil {
		return bad, requestError(ctx, err, invalidIdentity)
	}
	hash := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	for _, key := range set.Keys {
		if key.Kid != h.Kid || key.Kty != "RSA" || (key.Use != "" && key.Use != "sig") || (key.Alg != "" && key.Alg != "RS256") {
			continue
		}
		n, e1 := decode(key.N)
		e, e2 := decode(key.E)
		if e1 != nil || e2 != nil || len(n) < 256 || len(e) > 4 {
			return bad, invalidIdentity
		}
		pub := rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(new(big.Int).SetBytes(e).Int64())}
		if rsa.VerifyPKCS1v15(&pub, crypto.SHA256, hash[:], sig) != nil {
			return bad, invalidIdentity
		}
		body, err := decode(parts[1])
		if err != nil || json.Unmarshal(body, &claims) != nil || claims.Iss != issuer || claims.Sub == "" || claims.Exp <= time.Now().Unix() || claims.Nonce != nonce {
			return bad, invalidIdentity
		}
		var aud string
		var list []string
		if json.Unmarshal(claims.Aud, &aud) != nil && json.Unmarshal(claims.Aud, &list) == nil && len(list) == 1 {
			aud = list[0]
		}
		if aud != id {
			return bad, invalidIdentity
		}
		if !printable(claims.Email) {
			claims.Email = ""
		}
		return claims, nil
	}
	return bad, invalidIdentity
}
