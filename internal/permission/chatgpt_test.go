package permission

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/provider"
	"github.com/Zts0hg/vulpine/internal/testsupport/hermetic"
)

type planTransport struct {
	t          *testing.T
	calls      int
	refusal    bool
	invalid    bool
	mixed      bool
	incomplete bool
}

func (tr *planTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	tr.calls++
	body, _ := io.ReadAll(req.Body)
	req.Body.Close()
	if req.URL.String() != "https://api.openai.com/v1/responses" || req.Header.Get("Authorization") != "Bearer fixture-access" || strings.Contains(string(body), "fixture-access") || !strings.Contains(string(body), "permission_review") || strings.Contains(string(body), `"reasoning":`) {
		tr.t.Error("incorrect review request")
	}
	var payload struct {
		Text struct {
			Format struct {
				Strict bool
				Schema struct {
					Properties map[string]any
					Required   []string
				}
			}
		}
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		tr.t.Fatal(err)
	}
	format := payload.Text.Format
	if !format.Strict || len(format.Schema.Properties) != 4 {
		tr.t.Error("missing strict schema")
	}
	for prop := range format.Schema.Properties {
		if !slices.Contains(format.Schema.Required, prop) {
			tr.t.Error("strict schema leaves optional field", prop)
		}
	}
	stream := `data: {"type":"response.completed","response":{"status":"completed","output":[{"type":"message","content":[{"type":"output_text","text":"{\"decision\":\"approve\",\"risk_level\":\"low\",\"user_authorization\":\"medium\",\"rationale\":\"limited\"}"}]}]}}

`
	if tr.incomplete {
		stream = strings.Replace(stream, `"type":"message"`, `"type":"message","status":"incomplete"`, 1)
	}
	if tr.mixed {
		stream = strings.Replace(stream, `"output":[`, `"output":[{"type":"function_call","call_id":"call","name":"unexpected","arguments":"{}"},`, 1)
	}
	if tr.invalid {
		stream = strings.Replace(stream, `"text":"`, `"text":"I cannot approve. Example: `, 1)
	}
	if tr.refusal {
		stream = strings.Replace(stream, `"output_text","text":"`, `"refusal","refusal":"I decline. Example only: `, 1)
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(stream))}, nil
}

/* TestPlanAuxiliaryReview exercises the complete provider path without a real account. */
func TestPlanAuxiliaryReview(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".vulpine", "chatgpt")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	raw := fmt.Sprintf(`{"Format":%q,"Host":"test","Accounts":{"selected":{"ID":"selected","Subject":"test","Access":"fixture-access","Scope":"chatgpt.tokens.use.direct","Expires":4102444800},"other":{"ID":"other","Subject":"other","Access":"wrong","Scope":"chatgpt.tokens.use.direct","Expires":4102444800}}}`, hermetic.ChatGPTStoreFormat)
	fixture, err := planFixture([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "accounts.json"), fixture, 0600); err != nil {
		t.Fatal(err)
	}
	tr := &planTransport{t: t}
	previous := http.DefaultTransport
	http.DefaultTransport = tr
	defer func() { http.DefaultTransport = previous }()
	p, err := provider.NewProvider(llmconfig.ResolvedConfig{Protocol: llmconfig.ProtocolResponses, Auth: llmconfig.AuthChatGPT, ChatGPTAccount: "selected", Model: "next", UserHome: home})
	if err != nil {
		t.Fatal(err)
	}
	reviewer := NewProviderReviewer(func() provider.LLMProvider { return p })
	got, err := reviewer.Review(context.Background(), reviewRequest(), Evidence{Text: "test"})
	if err != nil || got.Decision != ReviewApprove || tr.calls != 1 {
		t.Fatal(got, err, tr.calls)
	}
	tr.refusal = true
	got, err = reviewer.Review(t.Context(), reviewRequest(), Evidence{Text: "test"})
	if got.Decision == ReviewApprove || tr.calls != 2 {
		t.Fatal("refusal misclassified or retried", got.Decision, err, tr.calls)
	}
	tr.refusal = false
	tr.incomplete = true
	got, _ = reviewer.Review(t.Context(), reviewRequest(), Evidence{Text: "test"})
	if got.Decision != ReviewEscalate {
		t.Error("unfinished message was used for permission review", got.Decision)
	}
	tr.incomplete = false
	tr.invalid = true
	got, _ = reviewer.Review(t.Context(), reviewRequest(), Evidence{Text: "test"})
	if got.Decision == ReviewApprove {
		t.Fatal("accepted approval object embedded in non-schema response")
	}
	tr.mixed = true
	for _, invalid := range []bool{true, false} {
		tr.invalid = invalid
		got, _ = reviewer.Review(t.Context(), reviewRequest(), Evidence{Text: "test"})
		if got.Decision == ReviewApprove {
			t.Fatal("unexpected function call bypassed review")
		}
	}
}
