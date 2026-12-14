package packageconfig

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zts0hg/foxharness/agent"
)

/* TestGitAddressPathClassification distinguishes a colon in a local name from SCP and URL syntax. */
func TestGitAddressPathClassification(t *testing.T) {
	for address, want := range map[string]bool{
		"./demo:one":               true,
		"sub/path:with-colon":      true,
		"repo":                     true,
		"git@example.org:org/demo": false,
		"host:repo":                false,
		"ssh://host/repo":          false,
		"https://host/repo":        false,
		"file:///tmp/repo":         false,
	} {
		if got := IsLocalGitPath(address); got != want {
			t.Errorf("IsLocalGitPath(%q) = %v, want %v", address, got, want)
		}
	}
}

/* TestGitAddressDoubleColon distinguishes Git helper prefixes from IPv6 hosts and repository paths. */
func TestGitAddressDoubleColon(t *testing.T) {
	for _, address := range []string{
		"./demo::one", "/tmp/demo::one", "git@host:org/demo::one",
		"ssh://git@[2001:db8::1]/org/demo.git", "https://[::1]:8443/demo.git", "git@[::1]:org/demo.git",
	} {
		if err := ValidateGitAddress(address); err != nil {
			t.Errorf("valid Git address %q rejected: %v", address, err)
		}
	}
	for _, address := range []string{
		"ext::command", "custom-helper::repo", "helper::https://[::1]/demo.git",
		"ftp://[::1]/demo.git", "ssh://user:secret@[::1]/demo.git", "https://[::1]/demo.git?token=secret",
	} {
		if err := ValidateGitAddress(address); err == nil {
			t.Errorf("unsupported Git address %q accepted", address)
		}
	}
}

/* TestScopeAliasIsolation keeps a project rooted at home separate even through an alias. */
func TestScopeAliasIsolation(t *testing.T) {
	home := t.TempDir()
	link := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(home, link); err != nil {
		t.Fatal(err)
	}
	stores, err := OpenStores(home, link)
	if err != nil {
		t.Fatal(err)
	}
	defer stores.Close()
	user, project := testRecord("1.0.0", "a"), testRecord("2.0.0", "b")
	publishFixture(t, home, user)
	selectFixture(t, stores, agent.ScopeUser, user)
	selectFixture(t, stores, agent.ScopeProject, project)
	all, err := stores.SnapshotAllLeased(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer all.Close()
	if len(all.Selections) != 2 || all.Selections[0].Record != user || all.Selections[1].Record != project {
		t.Fatalf("same-root selections overwrote one another: %+v", all.Selections)
	}
	other, err := OpenStores(home, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	check := func() {
		t.Helper()
		active, err := other.SnapshotLeased(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		defer active.Close()
		if len(active.Selections) != 1 || active.Selections[0].Record != user || active.Selections[0].Err != nil {
			t.Fatalf("project mutation affected unrelated project: %+v", active.Selections)
		}
	}
	check()
	if _, err := stores.Update(t.Context(), agent.ScopeProject, func(tx *Transaction) error { return tx.Remove(project.Name) }); err != nil {
		t.Fatal(err)
	}
	check()
}

/* TestProjectSelectionRequiresLocalEvidence binds authorization to the home, project and exact source. */
func TestProjectSelectionRequiresLocalEvidence(t *testing.T) {
	for _, change := range []string{"home", "project", "source", "generation"} {
		t.Run(change, func(t *testing.T) {
			stores, home, project := storeFixture(t)
			record := testRecord("1.0.0", "a")
			publishFixture(t, project, record)
			selectFixture(t, stores, agent.ScopeProject, record)
			path := filepath.Join(project, ".foxharness", "packages.json")
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			switch change {
			case "home":
				home = t.TempDir()
			case "project":
				project = t.TempDir()
				publishFixture(t, project, record)
				path = filepath.Join(project, ".foxharness", "packages.json")
			case "source":
				raw = []byte(strings.ReplaceAll(string(raw), record.Source.Path, "/other/source"))
			case "generation":
				next := testRecord("1.0.0", "b")
				publishFixture(t, project, next)
				raw = []byte(strings.ReplaceAll(string(raw), record.Generation, next.Generation))
			}
			if err := os.WriteFile(path, raw, 0600); err != nil {
				t.Fatal(err)
			}
			other, err := OpenStores(home, project)
			if err != nil {
				t.Fatal(err)
			}
			defer other.Close()
			snapshot, err := other.SnapshotLeased(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			defer snapshot.Close()
			if len(snapshot.Selections) != 1 || snapshot.Selections[0].Err == nil || snapshot.Selections[0].Root != nil {
				t.Fatalf("unverified project selection was leased: %+v", snapshot.Selections)
			}
			_, err = other.Update(t.Context(), agent.ScopeProject, func(tx *Transaction) error {
				_, _, err := tx.Record(record.Name)
				return err
			})
			if err == nil {
				t.Fatal("update accepted an unverified source")
			}
		})
	}
}

/* TestRecordCredentialsNeverReachSelection checks diagnostics even when other record fields are invalid. */
func TestRecordCredentialsNeverReachSelection(t *testing.T) {
	for _, address := range []string{"https://reader:secret@example.org/pkg", "https://example.org/pkg?token=secret", "ssh://reader:secret@example.org/pkg"} {
		record := testRecord("1.0.0", "a")
		record.Source = agent.PackageSource{Kind: agent.SourceGit, URL: address, RequestedRevision: "main", ResolvedRevision: strings.Repeat("d", 40)}
		for _, version := range []string{"1.0.0", "invalid"} {
			record.Version = version
			raw, err := json.Marshal(record)
			if err != nil {
				t.Fatal(err)
			}
			got, err := decodeRecord(record.Name, raw)
			if err == nil || strings.Contains(fmt.Sprint(got, err), "secret") {
				t.Errorf("unsafe Git metadata reached selection or diagnostic (version %q)", version)
			}
		}
	}
}
