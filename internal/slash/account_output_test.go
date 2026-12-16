package slash

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zts0hg/foxharness/internal/testsupport/hermetic"
)

/* TestPlanCommandOutput uses only synthetic data in the actual command path. */
func TestPlanCommandOutput(t *testing.T) {
	dir := t.TempDir()
	raw := hermetic.ChatGPTStore
	if err := os.WriteFile(filepath.Join(dir, "fixture"), []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := ExecuteEmbeddedShell(t.Context(), "!`cat fixture`", dir, 0)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "fixture-only") || !strings.Contains(got, "private") {
		t.Error("unprotected diagnostic")
	}
}
