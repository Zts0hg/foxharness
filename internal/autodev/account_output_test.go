package autodev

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
	result, err := runSupervisedCommand(t.Context(), dir, "sh", "-c", "cat fixture; cat fixture >&2")
	if err != nil {
		t.Fatal(err)
	}
	got := result.Output()
	if strings.Contains(got, "fixture-only") || !strings.Contains(got, "private") {
		t.Error("unprotected diagnostic")
	}
}
