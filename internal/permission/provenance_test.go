package permission

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Zts0hg/foxharness/internal/schema"
)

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
