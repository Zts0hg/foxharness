package slash

import (
	"context"
	"errors"
	"os/exec"
	"sync"
	"testing"
	"time"
)

/* TestHookObserverRetainsRawErrorsWithoutChangingExecution covers T019-S01/S03. */
func TestHookObserverRetainsRawErrorsWithoutChangingExecution(t *testing.T) {
	for _, fork := range []bool{false, true} {
		t.Run(map[bool]string{false: "inline", true: "fork"}[fork], func(t *testing.T) {
			var observed []HookDiagnostic
			ctx := WithHookObserver(context.Background(), func(diagnostic HookDiagnostic) { observed = append(observed, diagnostic) })
			runner := &structuredFork{}
			executor := NewExecutor(WithWorkDir(t.TempDir()), WithForkRunner(runner))
			command := &Command{Content: "task", Frontmatter: Frontmatter{Hooks: &FrontmatterHooks{Before: "exit 7", After: "exit 9"}}}
			if fork {
				command.Frontmatter.Context = "fork"
			}
			plan, err := executor.PlanArguments(command, nil, "")
			if err != nil {
				t.Fatal(err)
			}
			result, err := executor.ExecutePrepared(ctx, plan)
			if err != nil {
				t.Fatalf("nonblocking hook became terminal: %v", err)
			}
			if !fork {
				if len(observed) != 1 || result.AfterHook == nil {
					t.Fatalf("before observations=%+v", observed)
				}
				result.AfterHook(context.Background())
			}
			if len(observed) != 2 {
				t.Fatalf("hook observations=%+v", observed)
			}
			for index, code := range []int{7, 9} {
				var exit *exec.ExitError
				if !errors.As(observed[index].Err, &exit) || exit.ExitCode() != code || observed[index].Phase != []string{"before", "after"}[index] {
					t.Fatalf("raw diagnostic=%+v", observed[index])
				}
			}
			if fork && runner.calls != 1 {
				t.Fatal("hook observer repeated fork")
			}
		})
	}
	if err := ExecuteHooks(context.Background(), &FrontmatterHooks{Before: "exit 3"}, t.TempDir(), time.Second); err != nil {
		t.Fatal("legacy hook failure became blocking")
	}
}

/* TestHookObserversRemainInvocationLocal covers T019-S02 under concurrent shared executors. */
func TestHookObserversRemainInvocationLocal(t *testing.T) {
	executor := NewExecutor(WithWorkDir(t.TempDir()))
	var group sync.WaitGroup
	for _, command := range []string{"exit 7", "exit 9"} {
		group.Add(1)
		go func() {
			defer group.Done()
			var observations []HookDiagnostic
			ctx := WithHookObserver(context.Background(), func(diagnostic HookDiagnostic) { observations = append(observations, diagnostic) })
			plan, err := executor.PlanArguments(&Command{Content: "task", Frontmatter: Frontmatter{Hooks: &FrontmatterHooks{Before: command, After: command}}}, nil, "")
			if err != nil {
				t.Error(err)
				return
			}
			result, err := executor.ExecutePrepared(ctx, plan)
			if err != nil {
				t.Error(err)
				return
			}
			result.AfterHook(context.Background())
			if len(observations) != 2 {
				t.Errorf("diagnostics=%+v", observations)
				return
			}
			expected := 7
			if command == "exit 9" {
				expected = 9
			}
			for _, observation := range observations {
				var exit *exec.ExitError
				if !errors.As(observation.Err, &exit) || exit.ExitCode() != expected {
					t.Errorf("cross-invocation diagnostic=%+v", observation)
				}
			}
		}()
	}
	group.Wait()
	count := 0
	ctx := WithHookObserver(context.Background(), func(HookDiagnostic) { count++ })
	ExecuteHooks(ctx, &FrontmatterHooks{Before: "true"}, t.TempDir(), time.Second)
	ExecuteAfterHook(ctx, &FrontmatterHooks{After: "true"}, t.TempDir(), time.Second)
	if count != 0 {
		t.Fatal("successful hook reported failure")
	}
}
