/* Package packagecmd parses package management without runtime construction. */
package packagecmd

import (
	"github.com/Zts0hg/foxharness/internal/app"
	"strings"
	"testing"
)

/* TestParseRequiresExplicitScopeAndUnambiguousSource covers all management action shapes. */
func TestParseRequiresExplicitScopeAndUnambiguousSource(t *testing.T) {
	for _, args := range [][]string{
		{"list"}, {"install", "--scope", "project", "--path", "/source with spaces"},
		{"install", "--scope", "user", "--git", "/local/repository", "--revision", "v1"},
		{"update", "sample", "--scope", "user"}, {"update", "sample", "--scope", "project", "--revision", "v2"},
		{"remove", "sample", "--scope", "project"},
	} {
		if _, err := Parse(args); err != nil {
			t.Fatalf("%q: %v", args, err)
		}
	}
	for _, args := range [][]string{
		nil, {"install"}, {"install", "--path", "source"}, {"install", "--scope", "other", "--path", "source"},
		{"install", "--scope", "user", "--path", "x", "--git", "url", "--revision", "v1"},
		{"install", "--scope", "user", "--git", "url"}, {"install", "--scope", "user", "--path", "x", "--revision", "v1"},
		{"install", "--scope", "user", "--path", "x", "extra"}, {"install", "--scope", "user", "--scope", "project", "--path", "x"},
		{"list", "--scope", "project"}, {"remove", "sample"}, {"update", "--scope", "user"},
		{"remove", "sample", "--scope", "user", "--revision", "v1"}, {"update", "sample", "--scope", "user", "--path", "x"},
		{"list", "extra"}, {"other"},
	} {
		if _, err := Parse(args); err == nil {
			t.Fatalf("accepted %q", args)
		}
	}
}

/* TestFormatDistinguishesSelectionActivationAndCleanup exposes management evidence without live-state claims. */
func TestFormatDistinguishesSelectionActivationAndCleanup(t *testing.T) {
	text := Format(app.PackageResult{Message: "next startup", Selected: true, CleanupPending: true, Packages: []app.PackageState{{Name: "sample", Version: "1.2.0", Scope: "user", SourceKind: "git", URL: "/source", RequestedRevision: "v1", ResolvedRevision: "commit", SelectedGeneration: "new", ActiveGeneration: "old", Status: "pending", Shadowed: true, Reason: "fixture reason"}}})
	for _, want := range []string{"next startup", "selected=true", "cleanup_pending=true", "sample", "1.2.0", "user", "git", "/source", "v1", "commit", "selected=new", "active=old", "pending", "shadowed", "fixture reason"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %s: %s", want, text)
		}
	}
}
