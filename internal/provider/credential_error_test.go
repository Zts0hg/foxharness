package provider

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/schema"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

/* TestPrivateTransportErrors compares recovery policy without retaining the original error. */
func TestPrivateTransportErrors(t *testing.T) {
	ctx := context.Background()
	for _, cause := range []error{errors.New("connection refused"), context.Canceled, context.DeadlineExceeded, errors.New("invalid request")} {
		original := fmt.Errorf("http://localhost:8111: %w", cause)
		safe := safeProviderError(original, "local")
		if strings.Contains(safe.Error(), "local") || IsRetryableProviderError(ctx, original) != IsRetryableProviderError(ctx, safe) || errors.Is(original, context.Canceled) != errors.Is(safe, context.Canceled) || errors.Is(original, context.DeadlineExceeded) != errors.Is(safe, context.DeadlineExceeded) {
			t.Error("changed recovery policy", cause)
		}
	}
	for _, code := range []int{400, 401, 503} {
		err := credentialFailure{code, "model does not support images · hidden-token"}
		safe := safeProviderError(err, "hidden-token")
		if strings.Contains(safe.Error(), "hidden-token") || IsImageInputUnsupported(err) != IsImageInputUnsupported(safe) {
			t.Error("changed image recovery", code)
		}
	}
}

/* TestCredentialRecovery verifies classifiers on both sides of sanitization. */
func TestCredentialRecovery(t *testing.T) {
	const secret = "sample-private-token"
	for _, c := range []struct {
		text  string
		check func(error) bool
	}{
		{"Unrecognized request argument supplied: stream_options", isOpenAIStreamOptionsRejected},
		{"unsupported stream", IsStreamingUnsupported}, {"unsupported response_format", isStructuredOutputRejection}, {"context_length_exceeded", IsPromptTooLong},
	} {
		e := safeProviderError(credentialFailure{400, c.text + " " + secret}, secret)
		if !c.check(e) || strings.Contains(e.Error(), secret) {
			t.Error("lost safe recovery classification", c.text)
		}
	}
}

/* credentialFailure imitates the provider's typed HTTP error. */
type credentialFailure struct {
	StatusCode int
	message    string
}

/* Error returns the fixture body. */
func (e credentialFailure) Error() string { return e.message }

/* TestStoredKeyRedirect ensures an approved origin cannot transfer authentication. */
func TestStoredKeyRedirect(t *testing.T) {
	var forwarded atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" || r.Header.Get("X-Api-Key") != "" {
			forwarded.Add(1)
		}
		w.WriteHeader(401)
	}))
	defer other.Close()
	var first atomic.Int32
	base := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		first.Add(1)
		http.Redirect(w, r, other.URL, http.StatusTemporaryRedirect)
	}))
	defer base.Close()
	cfg := llmconfig.ResolvedConfig{APIKey: "fake-credential", APIKeyRef: "protected", APIKeySource: "stored", Auth: llmconfig.AuthAPIKey, BaseURL: base.URL, Model: "x"}
	a, e := newOpenAIProviderWithRetry(cfg, RetryConfig{MaxAttempts: 1})
	if e != nil {
		t.Fatal(e)
	}
	b, e := newClaudeProviderWithRetry(cfg, RetryConfig{MaxAttempts: 1})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = a.Generate(context.Background(), nil, nil); e == nil {
		t.Fatal("redirect accepted")
	}
	if _, e = b.Generate(context.Background(), nil, nil); e == nil {
		t.Fatal("redirect accepted")
	}
	if first.Load() != 2 || forwarded.Load() != 0 {
		t.Fatal("unexpected requests", first.Load(), forwarded.Load())
	}
}

/* TestCredentialErrors simulates a gateway reflecting the authentication header. */
func TestCredentialErrors(t *testing.T) {
	const key = "fixture-vault-private-key"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(503)
		fmt.Fprintf(w, `{"type":"error","error":{"message":"unavailable %s %s","type":"api_error"}}`, r.Header.Get("X-Api-Key"), r.Header.Get("Authorization"))
	}))
	defer server.Close()
	var logs bytes.Buffer
	defer log.SetOutput(log.Writer())
	log.SetOutput(&logs)
	cfg := llmconfig.ResolvedConfig{APIKey: key, Auth: llmconfig.AuthAPIKey, BaseURL: server.URL, Model: "test"}
	retry := RetryConfig{MaxAttempts: 2, InitialDelay: time.Millisecond}
	a, e := newOpenAIProviderWithRetry(cfg, retry)
	if e != nil {
		t.Fatal(e)
	}
	b, e := newClaudeProviderWithRetry(cfg, retry)
	if e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	for _, p := range []interface {
		Generate(context.Context, []schema.Message, []schema.ToolDefinition) (*GenerateResponse, error)
		GenerateStream(context.Context, []schema.Message, []schema.ToolDefinition, GenerateOptions, StreamCallbacks) (*GenerateResponse, error)
	}{a, b} {
		logs.Reset()
		_, e := p.Generate(ctx, nil, nil)
		if e == nil || strings.Contains(e.Error(), key) || strings.Contains(logs.String(), key) {
			t.Errorf("%T ordinary error or retry leaked key", p)
		}
		_, e = p.GenerateStream(ctx, nil, nil, GenerateOptions{}, StreamCallbacks{})
		if e == nil || strings.Contains(e.Error(), key) {
			t.Errorf("%T stream error leaked key", p)
		}
		if !IsRetryableProviderError(ctx, e) {
			t.Errorf("%T lost 503 retry classification", p)
		}
	}
}
