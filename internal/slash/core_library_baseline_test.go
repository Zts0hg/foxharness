package slash

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

/* TestCoreLibraryBaselineRawArguments records the existing raw parser's
 * empty-value, quote and backslash behavior before adding structured inputs. */
func TestCoreLibraryBaselineRawArguments(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  []string
	}{
		{name: "empty_quoted_value_is_omitted", input: "\"\"", want: nil},
		{name: "empty_middle_value_is_omitted", input: "left \"\" right", want: []string{"left", "right"}},
		{name: "double_quotes_are_removed_inside_value", input: "a\"b c\"d", want: []string{"ab cd"}},
		{name: "single_quotes_are_literal", input: "'two words'", want: []string{"'two", "words'"}},
		{name: "backslash_does_not_escape_space", input: "alpha\\ beta", want: []string{"alpha\\", "beta"}},
		{name: "backslash_does_not_escape_quote", input: "a\\\"b", want: []string{"a\\b"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := ParseArguments(testCase.input); !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("ParseArguments(%q) = %#v, want %#v", testCase.input, got, testCase.want)
			}
		})
	}
}

/* coreLibraryBaselineForkRunner counts the one controlled fork invocation. */
type coreLibraryBaselineForkRunner struct {
	calls  int
	result string
	err    error
}

/* Run returns the configured report and terminal error without another agent. */
func (r *coreLibraryBaselineForkRunner) Run(context.Context, string, string, []string) (string, error) {
	r.calls++
	return r.result, r.err
}

/* TestCoreLibraryBaselineForkFailureAfterHook records ownership and the ignored
 * after-hook failure policy when a fork already has a partial report/error. */
func TestCoreLibraryBaselineForkFailureAfterHook(t *testing.T) {
	for _, testCase := range []struct {
		name string
		hook string
	}{
		{name: "successful_after_hook", hook: "printf 'after\\n' >> after.log"},
		{name: "failing_after_hook", hook: "printf 'after\\n' >> after.log; exit 7"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			workDir := t.TempDir()
			forkErr := errors.New("controlled fork failure")
			fork := &coreLibraryBaselineForkRunner{result: "partial fork report", err: forkErr}
			executor := NewExecutor(WithWorkDir(workDir), WithForkRunner(fork))
			result, err := executor.Execute(context.Background(), &Command{
				Type:    CommandPrompt,
				Content: "controlled task",
				Frontmatter: Frontmatter{
					Context: "fork",
					Hooks:   &FrontmatterHooks{After: testCase.hook},
				},
			}, "", "baseline-session")
			if err != forkErr {
				t.Fatalf("terminal error = %v, want original fork error %v", err, forkErr)
			}
			if result.Content != "partial fork report" || !result.Fork || result.AfterHook != nil {
				t.Fatalf("fork failure result = %#v, want retained report with no deferred hook", result)
			}
			if fork.calls != 1 {
				t.Fatalf("fork calls = %d, want 1", fork.calls)
			}
			hookOutput, readErr := os.ReadFile(filepath.Join(workDir, "after.log"))
			if readErr != nil || string(hookOutput) != "after\n" {
				t.Fatalf("synchronous hook output = %q/%v, want exactly one after line", hookOutput, readErr)
			}
		})
	}
}
