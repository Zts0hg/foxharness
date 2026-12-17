package architecturetest

import (
	"os"
	"path/filepath"
	"testing"
)

/*
TestPublicAPITypeBoundary distinguishes private construction from public types,
including local aliases that would otherwise conceal an internal dependency.
*/
func TestPublicAPITypeBoundary(t *testing.T) {
	for _, tc := range []struct {
		name          string
		body          string
		extra         string
		wantViolation bool
	}{
		{
			name: "constructor body may assemble the private host",
			body: `func New(ctx context.Context, config agent.Config) (agent.Host, error) {
	return host.New(ctx, config)
}`,
		},
		{
			name:          "internal parameter",
			body:          `func New(config host.Config) (agent.Host, error) { return nil, nil }`,
			wantViolation: true,
		},
		{
			name:          "internal return",
			body:          `func New() (*host.Host, error) { return nil, nil }`,
			wantViolation: true,
		},
		{
			name:          "exported alias",
			body:          `type Host = host.Host`,
			wantViolation: true,
		},
		{
			name:          "private alias chain",
			body:          `type first = host.Host; type second = first; func New() second { panic("fixture") }`,
			wantViolation: true,
		},
		{
			name:          "cross file alias uses its own import names",
			body:          `func New() hidden { panic("fixture") }`,
			extra:         "package vulpine\nimport private \"" + modulePath + "/internal/agenthost\"\ntype hidden = private.Host\n",
			wantViolation: true,
		},
		{
			name:          "owned type with internal field",
			body:          `type Result struct { Value host.Host }`,
			wantViolation: true,
		},
		{
			name:          "function and interface types",
			body:          `type Factory interface { Build(func(*host.Host)) }`,
			wantViolation: true,
		},
		{
			name:          "generic constraint",
			body:          `func New[T host.Constraint](value T) T { return value }`,
			wantViolation: true,
		},
		{
			name:          "inferred exported value",
			body:          `var Default = host.Host{}`,
			wantViolation: true,
		},
		{
			name: "explicit public value type hides construction",
			body: `var Default agent.Host = host.New()`,
		},
		{
			name: "unexposed private implementation method",
			body: `type implementation struct{}
func (*implementation) Inspect(value host.Host) {}
func New() agent.Host { return nil }`,
		},
		{
			name: "returned private type exposes exported methods",
			body: `type value struct{}
func New() value { return value{} }
func (value) Inspect() host.Host { panic("fixture") }`,
			wantViolation: true,
		},
		{
			name: "generic parameter shadows a private alias",
			body: `type t = host.Host
func New[t any](value t) t { return value }`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := "package vulpine\nimport (\n\"context\"\n\"" + modulePath + "/agent\"\nhost \"" + modulePath + "/internal/agenthost\"\n)\n" + tc.body
			if err := os.WriteFile(filepath.Join(dir, "vulpine.go"), []byte(source), 0o600); err != nil {
				t.Fatal(err)
			}
			if tc.extra != "" {
				if err := os.WriteFile(filepath.Join(dir, "types.go"), []byte(tc.extra), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			got, err := publicAPIInternalTypeUses(dir)
			if err != nil {
				t.Fatalf("scan public API fixture: %v", err)
			}
			if (len(got) > 0) != tc.wantViolation {
				t.Fatalf("public internal-type uses = %v, want violation = %t", got, tc.wantViolation)
			}
		})
	}
}

/*
TestPublicPackagesDoNotExposeInternalTypes checks implemented public packages.
Absent forthcoming packages are reported as absent rather than scanned green.
*/
func TestPublicPackagesDoNotExposeInternalTypes(t *testing.T) {
	for _, name := range []string{"agent", "extension", "vulpine"} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(moduleRoot(t), name)
			if _, err := os.Stat(dir); os.IsNotExist(err) && name != "agent" {
				t.Skipf("%s has not been introduced; only fixture assertions apply yet", name)
			} else if err != nil {
				t.Fatal(err)
			}
			got, err := publicAPIInternalTypeUses(dir)
			if err != nil {
				t.Fatalf("scan public API: %v", err)
			}
			if len(got) != 0 {
				t.Fatalf("public API exposes internal implementation types: %v", got)
			}
		})
	}
}
