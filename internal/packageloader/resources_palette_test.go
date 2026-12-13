package packageloader

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Zts0hg/foxharness/internal/packageconfig"
)

/* TestPackageSkillDiscoveryExcludesHiddenAndSupportingSkills applies the same discovery boundary to package resources. */
func TestPackageSkillDiscoveryExcludesHiddenAndSupportingSkills(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{".trash/old/SKILL.md", "namespace/.cache/stale/SKILL.md", "namespace/live/SKILL.md", "namespace/live/examples/other/SKILL.md"} {
		file := filepath.Join(dir, "skills", name)
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	p := loadedPackage{manifest: packageconfig.Manifest{Skills: []string{"skills"}}}
	if err := p.loadResources(root); err != nil {
		t.Fatal(err)
	}
	if len(p.skills) != 1 || p.skills[0].Name != "namespace:live" {
		var names []string
		for _, skill := range p.skills {
			names = append(names, skill.Name)
		}
		t.Fatalf("package discovered hidden/supporting skills: %v", names)
	}
}
