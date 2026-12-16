package entryfixture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zts0hg/foxharness/internal/provider"
)

/* PlanHome creates a plan profile without a grant and an unrelated API key. */
func PlanHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	dir := filepath.Join(home, ".foxharness")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"llm":{"default_provider":"work","providers":{"work":{"protocol":"openai-responses","auth":"chatgpt","model":"not-bundled","chatgpt_account":"saved"}}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OPENAI_API_KEY", "must-never-be-used")
	return home
}

/* CheckMissingPlan verifies metadata and unattended denial at a real command entry. */
func CheckMissingPlan(t *testing.T, p provider.LLMProvider) {
	t.Helper()
	meta := p.(interface {
		ModelName() string
		ProviderProtocol() string
	})
	if meta.ModelName() != "not-bundled" || meta.ProviderProtocol() != "openai-responses" {
		t.Fatal("lost selection")
	}
	if _, err := p.Generate(t.Context(), nil, nil); err == nil || !strings.Contains(err.Error(), "fox config login") || strings.Contains(err.Error(), "must-never") {
		t.Fatal("incorrect recovery", err)
	}
}
