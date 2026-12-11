package packageconfig

import (
	"context"
	"github.com/Zts0hg/foxharness/agent"
	"testing"
)

/* TestAllSelectionsRetainShadowedAndInvalidScopes preserves visibility without fallback. */
func TestAllSelectionsRetainShadowedAndInvalidScopes(t *testing.T) {
	stores, _, _ := storeFixture(t)
	for i, scope := range []agent.Scope{agent.ScopeUser, agent.ScopeProject} {
		record := testRecord("1.0.0", string(rune('a'+i)))
		_, err := stores.Update(context.Background(), scope, func(tx *Transaction) error { return tx.Select(record) })
		if err != nil {
			t.Fatal(err)
		}
	}
	snapshot, err := stores.SnapshotAllLeased(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer snapshot.Close()
	if len(snapshot.Selections) != 2 {
		t.Fatalf("missing scope: %+v", snapshot.Selections)
	}
	for _, s := range snapshot.Selections {
		if s.Shadowed != (s.Scope == agent.ScopeUser) || s.Err == nil {
			t.Fatalf("lost invalid/shadowed state: %+v", s)
		}
	}
	effective, err := stores.SnapshotLeased(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer effective.Close()
	if len(effective.Selections) != 1 || effective.Selections[0].Scope != agent.ScopeProject {
		t.Fatal("management altered startup precedence")
	}
}
