package chatgpt

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode"
)

/* UsageURL links to the user's plan and usage controls. */
const UsageURL = usage

/* Model identifies a model offered for selection by the current registration. */
type Model struct {
	ID         string `json:"slug"`
	Name       string `json:"display_name"`
	Visibility string `json:"visibility"`
}

/* printable excludes control characters from server-supplied labels. */
func printable(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return !unicode.IsPrint(r) }) < 0
}

/* validID checks identifiers before presenting them in terminal commands. */
func validID(s string) bool {
	return s != "" && len(s) <= 512 && printable(s) && strings.IndexFunc(s, unicode.IsSpace) < 0
}

/* Models fetches the live model catalog without applying a compiled allowlist. */
func (c *Client) Models(ctx context.Context, id string) ([]Model, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	resp, err := c.api(ctx, id, "GET", "models", nil)
	if err != nil {
		return nil, catalogFailure(err)
	}
	defer resp.Body.Close()
	var catalog struct{ Models []Model }
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&catalog); err != nil {
		return nil, catalogFailure(requestError(ctx, err, errors.New("invalid ChatGPT catalog, retry loading the model list")))
	}
	var result []Model
	for _, m := range catalog.Models {
		if m.Visibility != "list" {
			continue
		}
		if !validID(m.ID) || !printable(m.Name) {
			return nil, errors.New("invalid ChatGPT model entry, retry loading the model list")
		}
		if m.Name == "" {
			m.Name = m.ID
		}
		result = append(result, m)
	}
	if len(result) == 0 {
		return nil, errors.New("no visible ChatGPT models, check the account and workspace. Availability may differ from Codex")
	}
	return result, nil
}

/* catalogFailure gives the same guidance before and after the response headers arrive. */
func catalogFailure(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("ChatGPT catalog timed out, check your connection and try again (%w)", context.DeadlineExceeded)
	}
	return fmt.Errorf("ChatGPT catalog: %w", err)
}

/* Responses starts an authenticated response stream. The caller closes the body. */
func (c *Client) Responses(ctx context.Context, id string, body []byte) (io.ReadCloser, error) {
	resp, err := c.api(ctx, id, "POST", "responses", body)
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

/* api limits access tokens to the live catalog and inference origin. */
func (c *Client) api(ctx context.Context, id, method, path string, body []byte) (*http.Response, error) {
	token, err := c.token(ctx, id)
	if err != nil {
		return nil, err
	}
	r, err := http.NewRequestWithContext(ctx, method, resource+"/"+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	r.Header.Set("Authorization", "Bearer "+token)
	if method == "POST" {
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Accept", "text/event-stream")
	}
	resp, err := c.send(r)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == 200 {
		return resp, nil
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 16384))
	return nil, requestFailure(resp.StatusCode, string(data), path == "models")
}

/* rejection preserves only verified HTTP input rejections for the shared recovery policy. */
type rejection struct {
	StatusCode int
	advice     string
}

/* Error never returns the server body. */
func (r rejection) Error() string { return "ChatGPT (400): " + r.advice }

/* Failure converts untrusted response details to actionable, non-secret errors. */
func Failure(status int, detail string) error {
	return requestFailure(status, detail, false)
}

/* requestFailure reserves inference advice for calls that selected a model. */
func requestFailure(status int, detail string, catalog bool) error {
	detail = strings.ToLower(detail)
	has := func(key string) bool { return strings.Contains(detail, key) }
	advice := "request failed, retry later"
	switch {
	case status == 401:
		advice = "authorization rejected, run vulpine config status and vulpine config login <account-id>"
	case has("usage_limit") || has("usage limit") || has("quota") || has("credits") || status == 402:
		advice = "plan or workspace limit reached, check " + usage + " or contact your workspace administrator"
	case status == 429 || has("rate_limit"):
		advice = "rate limited, retry later"
	case status == 403:
		advice = "access denied, verify ChatGPT plan permission and workspace access"
	case catalog:
		advice = "could not load model list, check account access and retry later"
	case status == http.StatusBadRequest && (has("context_length_exceeded") || has("maximum context length") || has("prompt is too long")):
		return rejection{status, "context_length_exceeded, reduce the conversation size"}
	case status == http.StatusBadRequest && (has("image input is not supported") || has("does not support image input") || has("does not support images") || has("does not support vision") || has("image_url is only supported by certain models")):
		return rejection{status, "model does not support image input"}
	case has("image"):
		advice = "image input rejected, check the selected model"
	case has("schema") || has("text.format"):
		advice = "structured output rejected, check schema and model support"
	case has("effort"):
		advice = "reasoning effort rejected, open /effort and select auto"
	case status == 404 || has("model"):
		advice = "model unavailable, select an available model with /model. Access can differ from Codex"
	case status == 400 || status == 422:
		advice = "request rejected, check model capabilities and input"
	}
	if status == 0 {
		return errors.New("ChatGPT stream failed: " + advice)
	}
	return fmt.Errorf("ChatGPT (%d): %s", status, advice)
}
