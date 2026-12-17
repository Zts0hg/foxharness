package vulpine_test

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zts0hg/vulpine/agent"
	"github.com/Zts0hg/vulpine/internal/packageconfig"
	"github.com/Zts0hg/vulpine/internal/packageinstall"
	"github.com/Zts0hg/vulpine/internal/packageloader"
)

/* TestIndependentPublicConsumer builds a different Go module with only supported public imports. */
func TestIndependentPublicConsumer(t *testing.T) {
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	consumer, source, home, project := t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir()
	for from, to := range map[string]string{
		"go.mod": "go.mod",
		"go.sum": "go.sum",
		"internal/testsupport/scenariofixture/consumer/main_test.go": "main_test.go",
		"internal/testsupport/scenariofixture/worker/main.go":        "worker/main.go",
	} {
		raw, err := os.ReadFile(filepath.Join(root, from))
		if err != nil {
			t.Fatal(err)
		}
		destination := filepath.Join(consumer, to)
		if err := os.MkdirAll(filepath.Dir(destination), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(destination, raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	command := func(arguments ...string) *exec.Cmd {
		cmd := exec.CommandContext(t.Context(), "go", arguments...)
		cmd.Dir = consumer
		cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off", "GOSUMDB=off", "VULPINE_CONSUMER_HOME="+home, "VULPINE_CONSUMER_PROJECT="+project)
		return cmd
	}
	/*
		Keep the pinned requirements so an offline build can prune dependencies
		whose go.mod files a fresh repository test run never downloads.
	*/
	const vulpineModule = "github.com/Zts0hg/vulpine"
	if output, err := command("mod", "edit", "-module=example.org/vulpine-consumer",
		"-require="+vulpineModule+"@v0.0.0", "-replace="+vulpineModule+"="+root).CombinedOutput(); err != nil {
		t.Fatalf("external consumer module setup: %v\n%s", err, output)
	}
	if output, err := command("build", "-mod=readonly", "-o", filepath.Join(source, "worker"), "./worker").CombinedOutput(); err != nil {
		t.Fatalf("external worker build: %v\n%s", err, output)
	}
	consumerBinary := filepath.Join(consumer, "consumer.test")
	if output, err := command("test", "-mod=readonly", consumerRaceFlag, "-c", "-o", consumerBinary, ".").CombinedOutput(); err != nil {
		t.Fatalf("external consumer build: %v\n%s", err, output)
	}
	/* Execution has its own bound; compiler scheduling does not consume it. */
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	manifest := packageconfig.Manifest{ManifestVersion: 1, Name: "fixture", Version: "1.0.0", HostAPI: packageconfig.VersionRange{MinInclusive: "1.0.0", MaxExclusive: "2.0.0"}, Worker: &packageconfig.Worker{Command: []string{"./worker", "--two-stage"}}, Entries: []packageconfig.Entry{{Name: "run", Kind: "worker", ArgumentsSchema: json.RawMessage(`{"type":"object"}`)}}, Tools: []packageconfig.Tool{{Name: "echo", InputSchema: json.RawMessage(`{"type":"object"}`)}}}
	raw, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, packageconfig.ManifestFile), raw, 0600); err != nil {
		t.Fatal(err)
	}
	stores, err := packageconfig.OpenStores(home, project)
	if err != nil {
		t.Fatal(err)
	}
	defer stores.Close()
	manager := packageinstall.Manager{Stores: stores, Acquirer: packageinstall.Acquirer{Probe: packageloader.CandidateProbe{}}}
	if _, err := manager.Install(ctx, agent.ScopeProject, agent.PackageSource{Kind: agent.SourceLocal, Path: source}); err != nil {
		t.Fatal(err)
	}
	guideSource := t.TempDir()
	guideManifest := packageconfig.Manifest{ManifestVersion: 1, Name: "guides", Version: "1.0.0", HostAPI: packageconfig.VersionRange{MinInclusive: "1.0.0", MaxExclusive: "2.0.0"}, Skills: []string{"skills"}}
	for _, kind := range []string{"inline", "fork"} {
		resource := "skills/" + kind + "/SKILL.md"
		path := filepath.Join(guideSource, filepath.FromSlash(resource))
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		body := "---\ndescription: generic fixture\nallowed-tools: []\nhooks:\n  before: 'exit 7'\n  after: 'printf after >> consumer-hooks; exit 9'\n"
		if kind == "fork" {
			body += "context: fork\nagent: general-purpose\n"
		}
		body += "---\nExact [$0][$1][$2]"
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		guideManifest.Entries = append(guideManifest.Entries, packageconfig.Entry{Name: kind, Kind: "skill", Path: resource})
	}
	guideRaw, _ := json.Marshal(guideManifest)
	if err := os.WriteFile(filepath.Join(guideSource, packageconfig.ManifestFile), guideRaw, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Install(ctx, agent.ScopeProject, agent.PackageSource{Kind: agent.SourceLocal, Path: guideSource}); err != nil {
		t.Fatal(err)
	}
	run := exec.CommandContext(ctx, consumerBinary, "-test.count=1", "-test.timeout=60s")
	run.Dir = consumer
	run.Env = command().Env
	output, err := run.CombinedOutput()
	if err != nil {
		t.Fatalf("external consumer: %v\n%s", err, output)
	}
	if !strings.Contains(string(output), "PASS\n") {
		t.Fatalf("consumer produced no successful test result: %s", output)
	}
}
