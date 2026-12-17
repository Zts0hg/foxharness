package chatgpt

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

const (
	issuer    = "https://auth.openai.com"
	resource  = "https://api.openai.com/v1"
	planScope = "chatgpt.tokens.use.direct"
	usage     = "https://chatgpt.com/settings/usage"
)

var connectionFailed = errors.New("ChatGPT connection failed, retry later")
var loginRequired = errors.New("ChatGPT authorization required, run vulpine config login")
var invalidGrant = errors.New("ChatGPT session expired, run vulpine config login")

type grant struct {
	Access   string          `json:"access_token"`
	Refresh  string          `json:"refresh_token"`
	Identity string          `json:"id_token"`
	Scope    string          `json:"scope"`
	Lifetime int64           `json:"expires_in"`
	Error    json.RawMessage `json:"error"`
	Code     string          `json:"code"`
}

/* terminalRefreshError recognizes both OAuth string errors and structured codes. */
func (g grant) terminalRefreshError() bool {
	code := g.Code
	if len(g.Error) > 0 {
		var detail struct{ Code string }
		var value string
		if json.Unmarshal(g.Error, &value) == nil && value != "" {
			code = value
		} else if json.Unmarshal(g.Error, &detail) == nil && detail.Code != "" {
			code = detail.Code
		}
	}
	switch code {
	case "invalid_grant", "invalid_refresh_token", "token_expired", "refresh_token_expired", "refresh_token_invalidated", "refresh_token_reused":
		return true
	}
	return false
}

/* allowed requires explicit permission to charge plan usage. */
func allowed(scope string) bool { return slices.Contains(strings.Fields(scope), planScope) }

/* requestError preserves cancellation and timeouts without exposing transport or response data. */
func requestError(ctx context.Context, err, fallback error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if errors.Is(err, context.Canceled) {
		return context.Canceled
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return context.DeadlineExceeded
	}
	return fallback
}

/* send prohibits redirects from the official endpoints. */
func (c *Client) send(r *http.Request) (*http.Response, error) {
	client := http.Client{Transport: c.transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(r)
	if err != nil {
		return nil, requestError(r.Context(), err, connectionFailed)
	}
	return resp, nil
}

/* authorizationFailure describes temporary service errors without exposing the response body. */
func authorizationFailure(status int, operation string, fallback error) error {
	switch {
	case status == http.StatusTooManyRequests:
		return fmt.Errorf("ChatGPT %s rate limited, try again later", operation)
	case status >= 500 && status < 600:
		return fmt.Errorf("ChatGPT %s temporarily unavailable, try again later", operation)
	}
	return fallback
}

/* form posts account operations with a bounded lifetime. */
func (c *Client) form(ctx context.Context, action string, v url.Values) (grant, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	r, err := http.NewRequestWithContext(ctx, "POST", issuer+"/api/accounts/oauth/"+action, strings.NewReader(v.Encode()))
	if err != nil {
		return grant{}, err
	}
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.send(r)
	if err != nil {
		return grant{}, err
	}
	defer resp.Body.Close()
	if action == "revoke" && resp.StatusCode == 200 {
		return grant{}, nil
	}
	var g grant
	err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&g)
	if err == nil && v.Get("grant_type") == "refresh_token" && resp.StatusCode >= 400 && resp.StatusCode < 500 && resp.StatusCode != 429 && g.terminalRefreshError() {
		return grant{}, invalidGrant
	}
	if err != nil || resp.StatusCode != 200 || g.Access == "" || g.Lifetime <= 0 || g.Lifetime > 31536000 {
		operation := "sign-in"
		if v.Get("grant_type") == "refresh_token" {
			operation = "authorization renewal"
		}
		failure := authorizationFailure(resp.StatusCode, operation, errors.New("ChatGPT authorization failed, retry sign-in with vulpine config login"))
		return grant{}, requestError(ctx, err, failure)
	}
	return g, nil
}

/* token refreshes under the account lock so a second process reads the rotation. */
func (c *Client) token(ctx context.Context, id string) (string, error) {
	var access string
	var rejected error
	err := c.transaction(ctx, func(d *database) (bool, error) {
		a, ok := d.Accounts[id]
		if !ok || !a.summary().SignedIn {
			return false, loginRequired
		}
		if a.Expires > time.Now().Unix()+60 {
			access = a.Access
			return false, nil
		}
		if a.Refresh == "" {
			return false, loginRequired
		}
		g, err := c.form(ctx, "token", url.Values{"grant_type": {"refresh_token"}, "client_id": {id}, "refresh_token": {a.Refresh}, "resource": {resource}})
		if errors.Is(err, invalidGrant) || (err == nil && g.Scope != "" && !allowed(g.Scope)) {
			rejected = loginRequired
			a.clear()
			d.Accounts[id] = a
			return true, nil
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return false, fmt.Errorf("ChatGPT authorization renewal timed out, check your connection and try again (%w)", err)
		}
		if errors.Is(err, connectionFailed) {
			return false, errors.New("ChatGPT authorization renewal failed, check your connection and try again")
		}
		if err != nil {
			return false, err
		}
		a.Access = g.Access
		a.Expires = time.Now().Unix() + g.Lifetime
		if g.Scope != "" {
			a.Scope = g.Scope
		}
		if g.Refresh != "" {
			a.Refresh = g.Refresh
		}
		a.Generation++
		d.Accounts[id] = a
		access = a.Access
		return true, nil
	})
	if err != nil {
		return "", err
	}
	return access, rejected
}

/* clear retains registration identity for a later sign-in. */
func (a *record) clear() {
	a.Access = ""
	a.Refresh = ""
	a.Scope = ""
	a.Expires = 0
	a.Generation++
}

/* Logout removes local tokens even when remote revocation is unavailable. */
func (c *Client) Logout(ctx context.Context, id string) error {
	// Once sign-out starts, a catchable interruption cancels the HTTP request
	// but must leave time to acquire the file lock and retire the local grant.
	local, cancel := context.WithTimeout(context.WithoutCancel(ctx), 45*time.Second)
	defer cancel()
	var warning error
	err := c.transaction(local, func(d *database) (bool, error) {
		a, ok := d.Accounts[id]
		if !ok {
			return false, loginRequired
		}
		if a.Refresh != "" {
			v := url.Values{"token": {a.Refresh}, "token_type_hint": {"refresh_token"}, "client_id": {id}}
			_, err := c.form(ctx, "revoke", v)
			if err != nil {
				select {
				case <-time.After(150 * time.Millisecond):
					_, err = c.form(ctx, "revoke", v)
				case <-ctx.Done():
				}
			}
			if err != nil {
				warning = errors.New("signed out locally, remote revocation unconfirmed. Disconnect Vulpine in ChatGPT settings")
			}
		}
		a.clear()
		d.Accounts[id] = a
		return true, nil
	})
	if err != nil {
		return fmt.Errorf("local ChatGPT sign-out not confirmed, check vulpine config status: %w", err)
	}
	return warning
}
