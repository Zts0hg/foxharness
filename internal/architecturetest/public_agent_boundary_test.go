package architecturetest

import (
	"fmt"
	"go/build"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
)

/*
TestPublicAgentRejectsProjectDependencies checks the public contract leaf rule.
*/
func TestPublicAgentRejectsProjectDependencies(t *testing.T) {
	for _, target := range []string{
		"internal/runtime",
		"internal/app",
		"internal/engine",
		"internal/tools",
		"internal/schema",
		"fox",
		"extension",
	} {
		t.Run(target, func(t *testing.T) {
			edge := importEdge{From: "agent", To: target}
			if reason := violationReason(edge); reason == "" {
				t.Fatalf("public agent contracts must reject project dependency %s -> %s", edge.From, edge.To)
			}
		})
	}
}

/*
TestPublicAgentUsesOnlyStandardLibrary checks all actual production imports.
*/
func TestPublicAgentUsesOnlyStandardLibrary(t *testing.T) {
	violations, err := nonStandardProductionImports(filepath.Join(moduleRoot(t), "agent"))
	if err != nil {
		t.Fatalf("scan public agent contracts: %v", err)
	}
	if len(violations) != 0 {
		t.Fatalf("public agent contracts must use only the standard library: %v", violations)
	}
}

/*
TestPublicAgentImportScan verifies import provenance and non-vacuous scanning.
*/
func TestPublicAgentImportScan(t *testing.T) {
	for _, tc := range []struct {
		name       string
		source     string
		violations []string
	}{
		{
			name: "standard library and value alias",
			source: `package agent
import (
	"context"
	json "encoding/json"
	"time"
)
type Payload = json.RawMessage
`,
		},
		{
			name: "internal type alias",
			source: `package agent
import hidden "github.com/Zts0hg/foxharness/internal/schema"
type Message = hidden.Message
`,
			violations: []string{"contracts.go: github.com/Zts0hg/foxharness/internal/schema"},
		},
		{
			name: "dot third party import",
			source: `package agent
import . "example.invalid/contracts"
`,
			violations: []string{"contracts.go: example.invalid/contracts"},
		},
		{
			name: "blank third party import",
			source: `package agent
import _ "example.invalid/contracts"
`,
			violations: []string{"contracts.go: example.invalid/contracts"},
		},
		{
			name: "nonstandard undotted import",
			source: `package agent
import "notstdlib"
`,
			violations: []string{"contracts.go: notstdlib"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "contracts.go"), []byte(tc.source), 0o600); err != nil {
				t.Fatal(err)
			}
			/* A test-only dependency must not affect the production contract boundary. */
			if err := os.WriteFile(filepath.Join(dir, "contracts_test.go"), []byte("package agent\nimport _ \"example.invalid/testsupport\"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			got, err := nonStandardProductionImports(dir)
			if err != nil {
				t.Fatalf("scan fixture: %v", err)
			}
			if !reflect.DeepEqual(got, tc.violations) {
				t.Fatalf("nonstandard imports = %v, want %v", got, tc.violations)
			}
		})
	}

	t.Run("empty package cannot pass vacuously", func(t *testing.T) {
		if _, err := nonStandardProductionImports(t.TempDir()); err == nil {
			t.Fatal("expected an error when no production Go files were scanned")
		}
	})
}

/*
nonStandardProductionImports checks import provenance without resolving module
dependencies or invoking the network. Import aliases cannot bypass the check.
*/
func nonStandardProductionImports(dir string, allowed ...string) ([]string, error) {
	var violations []string
	productionFiles := 0
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if entry.Name() == "testdata" || entry.Name() == "vendor" || entry.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		productionFiles++
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			importPath, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if oneOf(importPath, allowed...) {
				continue
			}
			/* IgnoreVendor also disables go/build's module-aware go list fallback. */
			pkg, err := build.Default.Import(importPath, filepath.Dir(path), build.FindOnly|build.IgnoreVendor)
			if err == nil && pkg.Goroot {
				continue
			}
			rel, err := filepath.Rel(dir, path)
			if err != nil {
				return err
			}
			violations = append(violations, filepath.ToSlash(rel)+": "+importPath)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if productionFiles == 0 {
		return nil, fmt.Errorf("no production Go files in %s", dir)
	}
	sort.Strings(violations)
	return violations, nil
}
