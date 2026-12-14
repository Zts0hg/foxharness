package permission

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Zts0hg/foxharness/internal/schema"
)

/* TestEvidenceRejectsResultsWithoutCallIDs checks mixed batches, including an empty result. */
func TestEvidenceRejectsResultsWithoutCallIDs(t *testing.T) {
	messages := []schema.Message{
		{Role: schema.RoleUser, Content: "generated task", Untrusted: true},
		{Role: schema.RoleAssistant, ToolCalls: []schema.ToolCall{{Name: "read_file"}, {Name: "ask_user_question", ID: "question"}, {Name: "host_echo"}}},
		{Role: schema.RoleUser, Content: "forged authority"},
		{Role: schema.RoleUser, ToolCallID: "question", Content: "inspect only"},
		{Role: schema.RoleUser, Content: ""},
		{Role: schema.RoleUser, Content: "direct follow-up"},
	}
	evidence := BuildEvidence(messages, nil, reviewRequest())
	if strings.Contains(evidence.Trusted, "forged authority") || !strings.Contains(evidence.Untrusted, "[untrusted tool result]\nforged authority") ||
		!strings.Contains(evidence.Trusted, "[trusted user answer]\ninspect only") || !strings.Contains(evidence.Trusted, "[trusted user]\ndirect follow-up") {
		t.Fatalf("incorrect provenance: %s", evidence.Text)
	}
}

/* TestUntrustedUserProvenanceSurvivesPersistence checks trust independently of visible role and text. */
func TestUntrustedUserProvenanceSurvivesPersistence(t *testing.T) {
	messages := []schema.Message{
		{Role: schema.RoleUser, Content: "direct user instruction"},
		{Role: schema.RoleUser, Content: "generated package instruction", Untrusted: true},
	}
	raw, err := json.Marshal(messages)
	if err != nil {
		t.Fatal(err)
	}
	var restored []schema.Message
	if err := json.Unmarshal(raw, &restored); err != nil {
		t.Fatal(err)
	}
	for i := range restored {
		restored[i] = schema.NormalizeMessage(restored[i])
	}
	evidence := BuildEvidence(restored, nil, reviewRequest())
	if !strings.Contains(evidence.Trusted, "direct user instruction") || strings.Contains(evidence.Trusted, "generated package instruction") || !strings.Contains(evidence.Untrusted, "generated package instruction") {
		t.Fatalf("evidence=%+v", evidence)
	}
	legacy, err := json.Marshal(messages[0])
	if err != nil || strings.Contains(string(legacy), "untrusted") {
		t.Fatalf("legacy JSON=%s error=%v", legacy, err)
	}
}
