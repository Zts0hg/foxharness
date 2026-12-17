package architecturetest

import (
	"os"
	"path/filepath"
	"testing"
)

/*
TestPublicPackageImportPolicies verifies each public package's implementation
imports independently from the exported-type check.
*/
func TestPublicPackageImportPolicies(t *testing.T) {
	for _, tc := range []struct {
		name          string
		packageName   string
		importPath    string
		wantViolation bool
	}{
		{"extension standard library", "extension", "context", false},
		{"extension public contracts", "extension", modulePath + "/agent", false},
		{"extension default constructor", "extension", modulePath + "/vulpine", true},
		{"extension default assembly", "extension", modulePath + "/internal/agenthost", true},
		{"extension third party", "extension", "example.invalid/contracts", true},
		{"vulpine public contracts", "vulpine", modulePath + "/agent", false},
		{"vulpine default assembly", "vulpine", modulePath + "/internal/agenthost", false},
		{"vulpine runtime mechanism", "vulpine", modulePath + "/internal/runtime", true},
		{"vulpine third party", "vulpine", "example.invalid/contracts", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := "package " + tc.packageName + "\nimport dependency \"" + tc.importPath + "\"\n"
			if err := os.WriteFile(filepath.Join(dir, "contracts.go"), []byte(source), 0o600); err != nil {
				t.Fatal(err)
			}
			got, err := publicPackageImportViolations(tc.packageName, dir)
			if err != nil {
				t.Fatalf("scan fixture: %v", err)
			}
			if (len(got) > 0) != tc.wantViolation {
				t.Fatalf("unapproved imports = %v, want violation = %t", got, tc.wantViolation)
			}
		})
	}
}

/*
TestForthcomingPublicPackageImports checks the real import boundary automatically
when each package is introduced; missing packages remain explicitly unverified.
*/
func TestForthcomingPublicPackageImports(t *testing.T) {
	for _, name := range []string{"extension", "vulpine"} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(moduleRoot(t), name)
			if _, err := os.Stat(dir); os.IsNotExist(err) {
				t.Skipf("%s has not been introduced; only fixture assertions apply yet", name)
			} else if err != nil {
				t.Fatal(err)
			}
			got, err := publicPackageImportViolations(name, dir)
			if err != nil {
				t.Fatalf("scan public package: %v", err)
			}
			if len(got) != 0 {
				t.Fatalf("public package imports unapproved dependencies: %v", got)
			}
		})
	}
}

/*
publicPackageImportViolations applies the standard-library provenance scanner to
the construction and extension boundaries.
*/
func publicPackageImportViolations(name, dir string) ([]string, error) {
	switch name {
	case "extension":
		return nonStandardProductionImports(dir, modulePath+"/agent")
	case "vulpine":
		return nonStandardProductionImports(dir, modulePath+"/agent", modulePath+"/internal/agenthost")
	default:
		return nonStandardProductionImports(dir)
	}
}
