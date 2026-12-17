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
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"testing/iotest"
	"time"
)

func TestLogin(t *testing.T) {
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	enc := base64.RawURLEncoding.EncodeToString
	for _, mode := range []string{"new", "return", "denied", "state", "signature", "nonce", "subject", "audience", "expired", "scope", "client", "cancel", "token-cancel", "token-timeout", "keys-cancel", "keys-timeout", "token-transport", "keys-transport", "token-offline",
		"keys-429", "keys-503", "token-429", "token-503"} {
		t.Run(mode, func(t *testing.T) {
			c := fixture(t)
			var q url.Values
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			id := ""
			if mode != "new" {
				id = "one"
				seed(t, c, id)
			}
			c.transport = roundTrip(func(r *http.Request) (*http.Response, error) {
				keys := r.URL.String() == issuer+"/.well-known/jwks.json"
				if (keys && strings.HasPrefix(mode, "keys-")) || (!keys && strings.HasPrefix(mode, "token-")) {
					switch {
					case strings.HasSuffix(mode, "-429"):
						return reply(429, "private detail"), nil
					case strings.HasSuffix(mode, "-503"):
						return reply(503, "private detail"), nil
					}
					if strings.HasSuffix(mode, "-transport") {
						return nil, &net.DNSError{IsTimeout: true, Err: "network timeout"}
					}
					if strings.HasSuffix(mode, "-offline") {
						return nil, errors.New("offline")
					}
					return interruptedReply(strings.HasSuffix(mode, "-cancel")), nil
				}
				if keys {
					return reply(200, fmt.Sprintf(`{"keys":[{"kty":"RSA","kid":"a","n":"%s","e":"AQAB"}]}`, enc(k.N.Bytes()))), nil
				}
				if r.URL.Host != "auth.openai.com" || r.FormValue("client_id") != "one" || r.FormValue("redirect_uri") != q.Get("redirect_uri") {
					t.Error("bad exchange")
				}
				hash := sha256.Sum256([]byte(r.FormValue("code_verifier")))
				if enc(hash[:]) != q.Get("code_challenge") {
					t.Error("bad PKCE")
				}
				claims := map[string]any{"aud": "one", "sub": "user", "exp": time.Now().Unix() + 3600, "nonce": q.Get("nonce"), "iss": issuer, "email": "test@example.org"}
				switch mode {
				case "nonce":
					claims["nonce"] = "bad"
				case "subject":
					claims["sub"] = "other"
				case "audience":
					claims["aud"] = "other"
				case "expired":
					claims["exp"] = 1
				}
				data, _ := json.Marshal(claims)
				payload := enc([]byte(`{"alg":"RS256","kid":"a"}`)) + "." + enc(data)
				digest := sha256.Sum256([]byte(payload))
				sig, _ := rsa.SignPKCS1v15(rand.Reader, k, crypto.SHA256, digest[:])
				if mode == "signature" {
					sig[0] ^= 1
				}
				scope := planScope
				if mode == "scope" {
					scope = "openid"
				}
				raw, _ := json.Marshal(grant{Identity: payload + "." + enc(sig), Access: "secret", Refresh: "renew", Scope: scope, Lifetime: 3600})
				return reply(200, string(raw)), nil
			})
			got, err := c.Login(ctx, id, func(link string) {
				u, _ := url.Parse(link)
				q = u.Query()
				if mode == "new" && q.Get("agent_name_hint") != "Vulpine" {
					t.Error("unexpected product name during registration")
				}
				if q.Get("nonce") == "" || q.Get("client_id") == "" || !allowed(q.Get("scope")) || q.Get("resource") != resource {
					t.Error("incomplete request")
				}
				if mode == "cancel" {
					cancel()
					return
				}
				state := q.Get("state")
				if mode == "state" {
					state = "bad"
				}
				result := url.Values{"state": {state}, "code": {"abc"}, "client_id": {"one"}}
				if mode == "client" {
					result.Set("client_id", "different")
				}
				if mode == "denied" {
					result.Set("error", "access_denied")
				}
				resp, e := http.Get(q.Get("redirect_uri") + "?" + result.Encode())
				if e != nil {
					t.Error(e)
				} else {
					body, readErr := io.ReadAll(resp.Body)
					resp.Body.Close()
					if readErr != nil || !strings.Contains(string(body), "Return to Vulpine to check sign-in.") {
						t.Error("missing Vulpine sign-in instructions", readErr)
					}
				}
			})
			if strings.HasSuffix(mode, "-429") || strings.HasSuffix(mode, "-503") {
				checkTemporaryAdvice(t, err, "sign-in", strings.HasSuffix(mode, "-429"))
			}
			if strings.HasSuffix(mode, "-transport") || strings.HasSuffix(mode, "-offline") {
				a, readErr := c.Accounts(t.Context())
				if readErr != nil || len(a) != 1 || !a[0].SignedIn {
					t.Fatal("lost registration", readErr)
				}
				if err == nil || !strings.Contains(err.Error(), "sign-in") || !strings.Contains(err.Error(), "try again") {
					t.Errorf("missing sign-in guidance: %v", err)
				}
			}
			if strings.HasSuffix(mode, "-cancel") && err != context.Canceled {
				t.Errorf("body cancellation reported as %v", err)
			}
			if strings.HasSuffix(mode, "-timeout") && (!errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "sign-in timed out") || !strings.Contains(err.Error(), "try again")) {
				t.Errorf("body timeout reported as %v", err)
			}
			if mode == "new" || mode == "return" {
				if err != nil || got.ID != "one" || !got.SignedIn {
					t.Fatal(got, err)
				}
			} else if err == nil {
				t.Fatal("accepted invalid grant")
			}
		})
	}
}
func TestCatalog(t *testing.T) {
	c := fixture(t)
	seed(t, c, "one")
	second := seed(t, c, "two")
	second.Access = "distinct"
	if err := c.save(t.Context(), second, 1); err != nil {
		t.Fatal(err)
	}
	token := "old"
	var code int
	var body string
	c.transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != resource+"/models" || r.Header.Get("Authorization") != "Bearer "+token {
			t.Fatal("wrong endpoint or auth")
		}
		res := reply(code, body)
		res.Header.Set("Location", "https://example.org")
		return res, nil
	})
	code = 200
	body = `{"models":[{"slug":"new-x","display_name":"New","visibility":"list"},{"slug":"hidden","visibility":"hide"},{"slug":"a","display_name":"A","visibility":"list"}]}`
	got, err := c.Models(t.Context(), "one")
	if err != nil || len(got) != 2 || got[0].ID != "new-x" || got[1].Name != "A" {
		t.Fatal(got, err)
	}
	token = "distinct"
	body = `{"models":[]}`
	if _, err := c.Models(t.Context(), "two"); err == nil {
		t.Fatal("empty catalog")
	}
	for _, body = range []string{`bad`, `{"models":[{"slug":"","visibility":"list"}]}`} {
		if _, err := c.Models(t.Context(), "two"); err == nil || strings.Contains(err.Error(), "/model") {
			t.Error("catalog assumes an interactive profile", err)
		}
	}
	code, body = 404, "models unavailable"
	if _, err := c.Models(t.Context(), "two"); err == nil || strings.Contains(err.Error(), "/model") {
		t.Error("catalog endpoint suggested switching models", err)
	}
	token = "old"
	for _, code = range []int{401, 403, 429, 302, 500} {
		body = "secret"
		if _, err := c.Models(t.Context(), "one"); err == nil || strings.Contains(err.Error(), "secret") {
			t.Fatal(err)
		}
	}
	if _, err := c.Models(t.Context(), "missing"); err == nil {
		t.Fatal("missing grant")
	}
}

/* TestPlanDeadlines exercises timeout guidance without waiting on a real service. */
func TestPlanDeadlines(t *testing.T) {
	c := fixture(t)
	seed(t, c, "saved")
	expired, stop := context.WithDeadline(t.Context(), time.Unix(1, 0))
	defer stop()
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	for _, tc := range []struct {
		name string
		run  func(context.Context) error
	}{
		{"sign-in", func(ctx context.Context) error {
			_, err := c.Login(ctx, "saved", func(string) { t.Fatal("unexpected browser") })
			return err
		}},
		{"catalog", func(ctx context.Context) error { _, err := c.Models(ctx, "saved"); return err }},
	} {
		err := tc.run(expired)
		if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), tc.name) || !strings.Contains(err.Error(), "try again") {
			t.Error(tc.name, "missing deadline guidance", err)
		}
		if err := tc.run(cancelled); !errors.Is(err, context.Canceled) || strings.Contains(err.Error(), "timed out") {
			t.Error("wrong cancellation", err)
		}
	}
	accounts, err := c.Accounts(t.Context())
	if err != nil || len(accounts) != 1 || !accounts[0].SignedIn || accounts[0].ID != "saved" {
		t.Error("registration changed", err)
	}
}

/* interruptedReply simulates a request interrupted while reading the response body. */
func interruptedReply(cancelled bool) *http.Response {
	cause := context.DeadlineExceeded
	if cancelled {
		cause = context.Canceled
	}
	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(iotest.ErrReader(cause))}
}

/* TestCatalogBodyInterruption preserves the user's registration and recovery action. */
func TestCatalogBodyInterruption(t *testing.T) {
	c := fixture(t)
	seed(t, c, "one")
	for _, cancelled := range []bool{false, true} {
		c.transport = roundTrip(func(*http.Request) (*http.Response, error) { return interruptedReply(cancelled), nil })
		_, err := c.Models(t.Context(), "one")
		if cancelled {
			if !errors.Is(err, context.Canceled) {
				t.Error("lost cancellation", err)
			}
		} else if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "catalog timed out") || !strings.Contains(err.Error(), "try again") {
			t.Error("lost catalog timeout", err)
		}
	}
	if a, err := c.Accounts(t.Context()); err != nil || len(a) != 1 || !a[0].SignedIn {
		t.Fatal("registration lost", err)
	}
}

/* TestEffortAdvice checks the HTTP and stream diagnostics against the picker syntax. */
func TestEffortAdvice(t *testing.T) {
	for _, code := range []int{400, 0} {
		message := Failure(code, "unsupported reasoning effort").Error()
		if strings.Contains(message, "/effort auto") || !strings.Contains(message, "/effort") || !strings.Contains(message, "auto") {
			t.Error(message)
		}
	}
}

/* checkTemporaryAdvice checks the operation, reason and retry action without echoing service text. */
func checkTemporaryAdvice(t *testing.T, err error, operation string, limited bool) {
	t.Helper()
	reason := "unavailable"
	if limited {
		reason = "rate limited"
	}
	if err == nil || !strings.Contains(err.Error(), operation) || !strings.Contains(err.Error(), reason) || !strings.Contains(err.Error(), "later") || strings.Contains(err.Error(), "private detail") {
		t.Errorf("missing temporary failure guidance: %v", err)
	}
}
