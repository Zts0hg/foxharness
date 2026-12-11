package packageloader

import (
	"context"
	"github.com/Zts0hg/foxharness/internal/slash"
	"testing"
)

/* TestAuxiliarySkillsMountWithoutPublishingAdditionalEntries uses the actual loaded fixed resources. */
func TestAuxiliarySkillsMountWithoutPublishingAdditionalEntries(t *testing.T) {
	manager, home, project := loaderFixture(t)
	source := packageFixture(t, "sample", "skill")
	installFixture(t, manager, "project", source)
	owner, err := Load(context.Background(), manager.Stores, Config{ReservedCommands: []string{"guide"}})
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	if owner.Catalog().Packages[0].Status != "enabled" {
		t.Fatal("auxiliary skill incorrectly used programmatic conflict policy")
	}
	r := slash.NewRegistry(project).WithUserHome(home)
	if err := r.Load(); err != nil {
		t.Fatal(err)
	}
	r.WithFixedSkills(owner.Skills())
	cmd, ok := r.Lookup("guide")
	if !ok || cmd.Content != "Original fixture $ARGUMENTS" {
		t.Fatalf("missing skill: %+v", cmd)
	}
	if len(owner.Catalog().Entries) != 1 || owner.Catalog().Entries[0].ID != "sample:guide" {
		t.Fatal("auxiliary skill became another public entry")
	}
}
