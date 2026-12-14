package slash

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Zts0hg/foxharness/internal/toolprotocol"
)

/* TestStructuredArgumentsPreserveValuesThroughPreparedExecution covers T018-S01. */
func TestStructuredArgumentsPreserveValuesThroughPreparedExecution(t *testing.T) {
	executor := NewExecutor()
	command := &Command{Content: "[$0]|[$1]|[$2]|[$3]|[$4]|${FOXHARNESS_SESSION_ID}"}
	args := []string{"", " ", `a"b`, "'literal'", "two words"}
	plan, err := executor.PlanArguments(command, args, "session")
	if err != nil {
		t.Fatal(err)
	}
	args[2] = "mutated"
	command.Content = "changed"
	result, err := executor.ExecutePrepared(context.Background(), plan)
	if err != nil {
		t.Fatal(err)
	}
	if result.Content != `[]|[ ]|[a"b]|['literal']|[two words]|session` {
		t.Fatalf("structured content=%q", result.Content)
	}
	legacy, err := executor.Plan(&Command{Content: "[$0]|[$1]|[$2]"}, `left "" right`, "session")
	if err != nil {
		t.Fatal(err)
	}
	if legacy.Template != "[left]|[right]|[]" {
		t.Fatalf("legacy parser changed: %q", legacy.Template)
	}
}

/* structuredFork records frozen fork configuration without creating another runtime. */
type structuredFork struct {
	task, agent string
	allowed     []string
	calls       int
}

/* Run captures the exact slice, including an explicit empty selection. */
func (f *structuredFork) Run(_ context.Context, task, agent string, allowed []string) (string, error) {
	f.task = task
	f.agent = agent
	f.allowed = allowed
	f.calls++
	return "executed child", nil
}

/* TestPreparedExecutionUsesAssessedMetadataAndPreservesEmptyTools covers T018-S02. */
func TestPreparedExecutionUsesAssessedMetadataAndPreservesEmptyTools(t *testing.T) {
	for _, fork := range []bool{false, true} {
		t.Run(map[bool]string{false: "inline", true: "fork"}[fork], func(t *testing.T) {
			work := t.TempDir()
			runner := &structuredFork{}
			executor := NewExecutor(WithWorkDir(work), WithForkRunner(runner))
			command := &Command{Content: "task [$0]", SkillDir: "original", Frontmatter: Frontmatter{Agent: "explore", Effort: "low", AllowedTools: []string{}, Hooks: &FrontmatterHooks{Before: "printf before >> hooks.log", After: "printf after >> hooks.log"}}}
			if fork {
				command.Frontmatter.Context = "fork"
			}
			plan, err := executor.PlanArguments(command, []string{""}, "session")
			if err != nil {
				t.Fatal(err)
			}
			if plan.AllowedTools == nil || !reflect.DeepEqual(plan.Commands, []string{"printf before >> hooks.log", "printf after >> hooks.log"}) {
				t.Fatalf("assessed plan=%+v", plan)
			}
			command.Frontmatter.Agent = "general-purpose"
			command.Frontmatter.Context = "inline"
			command.Frontmatter.Effort = "high"
			command.Frontmatter.AllowedTools = []string{"bash"}
			command.Frontmatter.Hooks.Before = "exit 7"
			command.Frontmatter.Hooks.After = "exit 8"
			command.Content = "mutated"
			result, err := executor.ExecutePrepared(context.Background(), plan)
			if err != nil {
				t.Fatal(err)
			}
			if fork {
				if !result.Fork || runner.calls != 1 || runner.task != "task []" || runner.agent != "explore" || runner.allowed == nil || len(runner.allowed) != 0 || result.Content != "executed child" || result.AfterHook != nil {
					t.Fatalf("fork=%+v result=%+v", runner, result)
				}
			} else {
				if result.Fork || result.Content != "task []" || result.Effort != "low" || result.AllowedTools == nil || len(result.AllowedTools) != 0 || result.AfterHook == nil {
					t.Fatalf("inline=%+v", result)
				}
				result.AfterHook(context.Background())
			}
			data, err := os.ReadFile(filepath.Join(work, "hooks.log"))
			if err != nil || string(data) != "beforeafter" {
				t.Fatalf("assessed hooks=%q %v", data, err)
			}
		})
	}
}

/* TestStructuredForkIntersectsParentCapabilities covers empty and narrower selections. */
func TestStructuredForkIntersectsParentCapabilities(t *testing.T) {
	for _, allowed := range [][]string{nil, {}, {"read_file", "write_file"}} {
		runner := &structuredFork{}
		executor := NewExecutor(WithForkRunner(runner))
		plan, err := executor.PlanArguments(&Command{Content: "task", Frontmatter: Frontmatter{Context: "fork", AllowedTools: allowed}}, nil, "")
		if err != nil {
			t.Fatal(err)
		}
		_, err = executor.ExecutePrepared(toolprotocol.WithCapabilities(context.Background(), []string{"read_file"}), plan)
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"read_file"}
		if allowed != nil && len(allowed) == 0 {
			want = []string{}
		}
		if !reflect.DeepEqual(runner.allowed, want) {
			t.Fatalf("allowed=%#v got=%#v want=%#v", allowed, runner.allowed, want)
		}
	}
}

/* TestStructuredFrontmatterKeepsToolIdentities separates extension names that legacy normalization merges. */
func TestStructuredFrontmatterKeepsToolIdentities(t *testing.T) {
	const names = "fxp_my-pkg__send-note, send-note, send_note, MyTool, Read, Bash(git status:*), Edit, Write, MultiEdit"
	for _, field := range []string{"[" + names + "]", names} {
		raw := []byte("---\nallowed-tools: " + field + "\n---\nbody")
		fm, _, err := ParseStructuredFrontmatter(raw)
		want := []string{"fxp_my-pkg__send-note", "send-note", "send_note", "MyTool", "read_file", "bash", "edit_file", "write_file"}
		if err != nil || !reflect.DeepEqual(fm.AllowedTools, want) {
			t.Errorf("structured %q: tools=%v err=%v", field, fm.AllowedTools, err)
		}
		legacy, _, err := ParseFrontmatter(raw)
		wantLegacy := []string{"fxp_my_pkg__send_note", "send_note", "mytool", "read_file", "bash", "edit_file", "write_file"}
		if err != nil || !reflect.DeepEqual(legacy.AllowedTools, wantLegacy) {
			t.Errorf("legacy %q: tools=%v err=%v", field, legacy.AllowedTools, err)
		}
	}
}

/* TestStructuredFrontmatterRetainsExplicitEmptySelection leaves legacy parsing unchanged. */
func TestStructuredFrontmatterRetainsExplicitEmptySelection(t *testing.T) {
	for _, source := range []string{"---\nallowed-tools: []\n---\nbody", "---\nallowed-tools: null\n---\nbody", "body", "---\nallowed-tools: [read_file]\n---\nbody", "---\nallowed-tools: read_file, bash\n---\nbody"} {
		fm, body, err := ParseStructuredFrontmatter([]byte(source))
		if err != nil {
			t.Fatal(err)
		}
		legacy, legacyBody, err := ParseFrontmatter([]byte(source))
		if err != nil || body != legacyBody {
			t.Fatal("frontmatter body changed")
		}
		if source == "---\nallowed-tools: []\n---\nbody" {
			if fm.AllowedTools == nil || len(fm.AllowedTools) != 0 || legacy.AllowedTools != nil {
				t.Fatalf("new=%#v legacy=%#v", fm.AllowedTools, legacy.AllowedTools)
			}
		} else if !reflect.DeepEqual(fm, legacy) {
			t.Fatalf("unrelated frontmatter changed: %+v %+v", fm, legacy)
		}
	}
}
