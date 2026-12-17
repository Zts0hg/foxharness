package chatgpt

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Zts0hg/vulpine/internal/privatefile"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func reply(code int, s string) *http.Response {
	return &http.Response{StatusCode: code, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(s))}
}
func fixture(t *testing.T) *Client {
	t.Helper()
	c := New(t.TempDir())
	c.transport = roundTrip(func(*http.Request) (*http.Response, error) { return nil, errors.New("no network") })
	return c
}
func seed(t *testing.T, c *Client, id string) record {
	t.Helper()
	a := record{ID: id, Subject: "user", Email: "same@example.org", Access: "old", Refresh: "renew", Scope: planScope, Expires: time.Now().Add(time.Hour).Unix()}
	if err := c.save(t.Context(), a, 0); err != nil {
		t.Fatal(err)
	}
	return a
}
func TestPrivateRegistrations(t *testing.T) {
	c := fixture(t)
	seed(t, c, "one")
	seed(t, c, "two")
	first, err := c.read(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	second, err := New(c.home).read(t.Context())
	if err != nil || len(second.Accounts) != 2 || first.Host == "" || first.Host != second.Host {
		t.Fatal("lost registration or host", err)
	}
}
func TestUnsafeStore(t *testing.T) {
	c := fixture(t)
	seed(t, c, "one")
	path := filepath.Join(c.home, ".vulpine", "chatgpt", "accounts.json")
	info, err := os.Stat(path)
	if err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0600) {
		t.Fatal(info, err)
	}
	if err := os.Rename(path, path+".bak"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("accounts.json.bak", path); err != nil {
		t.Skip(err)
	}
	if _, err := c.read(t.Context()); err == nil {
		t.Fatal("accepted symlink")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path+".bak", path); err != nil {
		t.Fatal(err)
	}
	if _, err := c.token(t.Context(), "one"); err != nil {
		t.Fatal(err)
	}
}
func TestPrivateStoreRejectsHardLinks(t *testing.T) {
	c := fixture(t)
	seed(t, c, "one")
	file := filepath.Join(c.home, ".vulpine", "chatgpt", "accounts.json")
	if err := os.Link(file, file+".alias"); err != nil {
		t.Skip(err)
	}
	if _, err := c.read(t.Context()); err == nil {
		t.Fatal("accepted multiply linked credential file")
	}
}

func TestPrivateStoreRejectsUnprotectedFormat(t *testing.T) {
	c := fixture(t)
	seed(t, c, "one")
	path := filepath.Join(c.home, ".vulpine", "chatgpt", "accounts.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := protectStore(raw, false)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		_, payload, found := bytes.Cut(raw, []byte{0})
		if !found {
			t.Fatal("missing sealed store header")
		}
		if _, err := protectStore(payload, false); err == nil {
			t.Fatal("accepted a sealed account file without its protected header")
		}
	}
	for name, data := range map[string][]byte{
		"unsupported version": bytes.Replace(plain, []byte("Vulpine-ChatGPT-Store-v1"), []byte("Other-ChatGPT-Store-v1"), 1),
		"unrecognized header": bytes.Replace(plain, []byte(`{"Format":`), []byte(`{ "Format":`), 1),
	} {
		t.Run(name, func(t *testing.T) {
			if privatefile.ContainsStore(string(data)) {
				t.Fatal("fixture should fall outside the output guard")
			}
			file, err := protectStore(data, true)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, file, 0600); err != nil {
				t.Fatal(err)
			}
			if token, err := c.token(t.Context(), "one"); token != "" || err == nil || !strings.Contains(err.Error(), "vulpine config login") {
				t.Error("expected the client to refuse the grant and explain how to sign in again")
			}
			if accounts, err := c.Accounts(t.Context()); err == nil || len(accounts) != 0 {
				t.Error("exposed an unsupported registration")
			}
			if after, err := os.ReadFile(path); err != nil || !bytes.Equal(after, file) {
				t.Error("changed the unsupported account file", err)
			}
		})
	}
}

func TestPrivateStorePreservesReadableGrant(t *testing.T) {
	c := fixture(t)
	a := seed(t, c, "one")
	a.Refresh = strings.Repeat("x", 4<<20)
	if err := c.save(t.Context(), a, 1); err == nil {
		t.Fatal("saved an unreadable file")
	}
	d, err := c.read(t.Context())
	if err != nil || d.Accounts["one"].Refresh != "renew" {
		t.Fatal("lost grant", err)
	}
}

func TestConcurrentRenewal(t *testing.T) {
	c := fixture(t)
	a := seed(t, c, "one")
	a.Expires = 0
	if err := c.save(t.Context(), a, 1); err != nil {
		t.Fatal(err)
	}
	var n atomic.Int32
	transport := roundTrip(func(r *http.Request) (*http.Response, error) {
		n.Add(1)
		if r.FormValue("refresh_token") != "renew" || r.FormValue("client_id") != "one" {
			t.Error("wrong refresh")
		}
		return reply(200, `{"access_token":"new","refresh_token":"replacement","expires_in":3600}`), nil
	})
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			other := New(c.home)
			other.transport = transport
			got, err := other.token(t.Context(), "one")
			if err != nil || got != "new" {
				t.Error("renewal failed", err)
			}
		})
	}
	wg.Wait()
	if n.Load() != 1 {
		t.Fatal("refresh count", n.Load())
	}
}
func TestPlanRejectedRefresh(t *testing.T) {
	c := fixture(t)
	a := seed(t, c, "one")
	a.Expires = 0
	if err := c.save(t.Context(), a, 1); err != nil {
		t.Fatal(err)
	}
	c.transport = roundTrip(func(*http.Request) (*http.Response, error) { return reply(400, `{"error":"invalid_grant"}`), nil })
	if _, err := c.token(t.Context(), "one"); !errors.Is(err, loginRequired) {
		t.Fatal(err)
	}
	if err := c.save(t.Context(), a, 2); err == nil {
		t.Fatal("reinstated invalid session")
	}
	accounts, err := c.Accounts(t.Context())
	if err != nil || len(accounts) != 1 || accounts[0].SignedIn {
		t.Fatal(accounts, err)
	}
}
func TestSignoutStopsStaleWrites(t *testing.T) {
	c := fixture(t)
	a := seed(t, c, "one")
	seed(t, c, "two")
	if err := c.Logout(context.Background(), "one"); err == nil {
		t.Fatal("expected unconfirmed revocation")
	}
	if err := c.save(t.Context(), a, 1); err == nil {
		t.Fatal("stale grant replaced logout")
	}
	if _, err := c.token(t.Context(), "one"); err == nil {
		t.Fatal("grant survived logout")
	}
	if _, err := c.token(t.Context(), "two"); err != nil {
		t.Fatal(err)
	}
}

func TestPlanGuardRefresh(t *testing.T) {
	for _, code := range []string{"invalid_grant", "invalid_refresh_token", "token_expired", "refresh_token_expired", "refresh_token_invalidated", "refresh_token_reused", "temporary", "limited"} {
		t.Run(code, func(t *testing.T) {
			c := fixture(t)
			a := seed(t, c, "one")
			a.Expires = 0
			if err := c.save(t.Context(), a, 1); err != nil {
				t.Fatal(err)
			}
			c.transport = roundTrip(func(*http.Request) (*http.Response, error) {
				if code == "limited" {
					return reply(429, "private detail"), nil
				}
				if code == "temporary" {
					return reply(503, `{"error":"temporarily_unavailable"}`), nil
				}
				return reply(401, `{"error":{"code":"`+code+`"}}`), nil
			})
			if _, err := c.token(t.Context(), "one"); err == nil {
				t.Fatal("invalid success")
			} else if code == "temporary" || code == "limited" {
				checkTemporaryAdvice(t, err, "renew", code == "limited")
			}
			d, err := c.read(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			stored := d.Accounts["one"]
			if code == "temporary" || code == "limited" {
				if stored.Refresh != "renew" || stored.Generation != 2 {
					t.Fatal("transient failure retired session")
				}
				return
			}
			if stored.Refresh != "" || stored.Access != "" || stored.Generation <= 2 {
				t.Fatal("permanently invalid grant retained")
			}
		})
	}
}

/* TestPlanInterruptedLogout still clears locally if cancellation precedes lock acquisition. */
func TestPlanInterruptedLogout(t *testing.T) {
	c := fixture(t)
	seed(t, c, "one")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := c.Logout(ctx, "one"); err == nil || !strings.Contains(err.Error(), "unconfirmed") {
		t.Error("missing sign-out result", err)
	}
	if _, err := c.token(t.Context(), "one"); err == nil {
		t.Error("retained grant")
	}
}

/* TestPlanWrittenStore checks the bytes produced by the current platform. */
func TestPlanWrittenStore(t *testing.T) {
	c := fixture(t)
	seed(t, c, "one")
	data, err := os.ReadFile(filepath.Join(c.home, ".vulpine", "chatgpt", "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !privatefile.ContainsStore(string(data)) {
		t.Error("unrecognized account file")
	}
	copyPath := filepath.Join(t.TempDir(), "ordinary")
	if err := os.WriteFile(copyPath, data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := privatefile.ReadFile(copyPath); err != privatefile.ErrPrivate {
		t.Error("read copied file")
	}
	f, err := os.Open(copyPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if privatefile.CheckContent(f) != privatefile.ErrPrivate {
		t.Error("accepted copied backup")
	}
}

/* TestPlanRenewalDeadline covers interruption of automatic renewal ahead of a model request. */
func TestPlanRenewalDeadline(t *testing.T) {
	c := fixture(t)
	a := seed(t, c, "one")
	a.Expires = 0
	if err := c.save(t.Context(), a, 1); err != nil {
		t.Fatal(err)
	}
	for _, body := range []bool{false, true} {
		c.transport = roundTrip(func(r *http.Request) (*http.Response, error) {
			if r.FormValue("grant_type") != "refresh_token" {
				t.Fatal("unexpected model request")
			}
			if body {
				return interruptedReply(false), nil
			}
			return nil, context.DeadlineExceeded
		})
		_, err := c.Responses(t.Context(), "one", nil)
		if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "renew") || !strings.Contains(err.Error(), "try again") {
			t.Errorf("missing renewal guidance (body=%v): %v", body, err)
		}
	}
	d, err := c.read(t.Context())
	if err != nil || d.Accounts["one"].Refresh != "renew" {
		t.Fatal("lost authorization", err)
	}
}
