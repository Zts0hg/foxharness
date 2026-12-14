package tui

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Zts0hg/foxharness/internal/app"
	"github.com/Zts0hg/foxharness/internal/collaboration"
	"github.com/Zts0hg/foxharness/internal/slash"
)

func TestHandlePromptCommandReadyRetainsForkPartialOutcomeAsFailure(t *testing.T) {
	m := Model{running: true, runStartedAt: time.Now(), cancelRun: func() {}}
	next, _ := m.handlePromptCommandReady(promptCommandReadyMsg{
		result: slash.ExecutionResult{Content: "Status: failed\n\nPartial Report:\ncommitted partial", Fork: true},
		err:    errors.New("provider failed"),
	})
	got := next.(Model)
	if got.status != "Command failed" || got.running || got.cancelRun != nil {
		t.Fatalf("fork failure state = status %q running %t cancel nil %t", got.status, got.running, got.cancelRun == nil)
	}
	for _, want := range []string{"Status: failed", "Partial Report:", "committed partial", "provider failed"} {
		if !entriesContain(got.entries, "error", want) {
			t.Fatalf("fork failure transcript missing %q: %#v", want, got.entries)
		}
	}
	if entriesContain(got.entries, "assistant", "committed partial") {
		t.Fatalf("fork partial outcome was presented as success: %#v", got.entries)
	}
}

type restrictedFakeRunner struct {
	*fakeRunner
	restrictedRuns   []string
	restrictedAllow  []string
	restrictedModes  []collaboration.Mode
	restrictedResult *app.RunOutcome
}

type effortFakeRunner struct {
	*fakeRunner
	effortRuns     []string
	effortValues   []string
	effortDisplays []string
}

type recordingTUIForkRunner struct {
	calls int
}

func (r *recordingTUIForkRunner) Run(context.Context, string, string, []string) (string, error) {
	r.calls++
	return "fork report", nil
}

func (r *restrictedFakeRunner) Run(ctx context.Context, command app.RunCommand, sink app.NotificationSink) (*app.RunOutcome, error) {
	if command.AllowedTools == nil {
		return r.fakeRunner.Run(ctx, command, sink)
	}
	r.restrictedRuns = append(r.restrictedRuns, command.Prompt)
	r.restrictedAllow = append([]string{}, command.AllowedTools...)
	r.restrictedModes = append(r.restrictedModes, collaboration.Normalize(collaboration.Mode(command.CollaborationMode)))
	// Emit a minimal run lifecycle through the reporter so the TUI's
	// channelReporter pipeline completes — without delegating to the
	// underlying fakeRunner.RunInCollaborationMode (which would mutate fakeRunner.runs and
	// hide whether the unrestricted path was used).
	runID := "restricted-1"
	notifyFakeRun(ctx, sink, app.Notification{Kind: app.NotificationRunStarted, SessionID: r.fakeRunner.sessionID, RunID: runID})
	notifyFakeRun(ctx, sink, app.Notification{Kind: app.NotificationMessage, SessionID: r.fakeRunner.sessionID, RunID: runID, Content: "restricted answer: " + command.Prompt})
	if r.restrictedResult != nil {
		notifyFakeRun(ctx, sink, app.Notification{Kind: app.NotificationRunCompleted, SessionID: r.fakeRunner.sessionID, RunID: r.restrictedResult.RunID})
		return &app.RunOutcome{FinalMessage: r.restrictedResult.FinalMessage, SessionID: r.restrictedResult.SessionID, RunID: r.restrictedResult.RunID}, nil
	}
	res := &app.RunOutcome{
		FinalMessage: "restricted answer: " + command.Prompt,
		SessionID:    r.fakeRunner.sessionID,
		RunID:        runID,
	}
	notifyFakeRun(ctx, sink, app.Notification{Kind: app.NotificationRunCompleted, SessionID: r.fakeRunner.sessionID, RunID: runID})
	return res, nil
}

func (r *effortFakeRunner) Run(ctx context.Context, command app.RunCommand, sink app.NotificationSink) (*app.RunOutcome, error) {
	r.effortRuns = append(r.effortRuns, command.Prompt)
	r.effortDisplays = append(r.effortDisplays, command.DisplayPrompt)
	r.effortValues = append(r.effortValues, command.Effort)
	return r.fakeRunner.Run(ctx, command, sink)
}

func newRegistryWithPromptCommand(t *testing.T, name, body string) *slash.Registry {
	t.Helper()
	return newRegistryWithPromptCommandFrontmatter(t, name, body, slash.Frontmatter{UserInvocable: true})
}

func newRegistryWithPromptCommandFrontmatter(t *testing.T, name, body string, frontmatter slash.Frontmatter) *slash.Registry {
	t.Helper()
	r := slash.NewRegistry(t.TempDir()).WithoutDiscovery()
	frontmatter.UserInvocable = true
	r.Register(&slash.Command{
		Type:        slash.CommandPrompt,
		Name:        name,
		Description: "test " + name,
		Source:      slash.SourceProject,
		Content:     body,
		Frontmatter: frontmatter,
	})
	return r
}

func TestModel_FileBasedCommandAppearsInAutocomplete(t *testing.T) {
	runner := newFakeRunner()
	registry := newRegistryWithPromptCommand(t, "review", "Review: $ARGUMENTS")
	m := NewModel(context.Background(), runner, Config{}).WithRegistry(registry, slash.NewExecutor())

	m, _ = update(t, m, keyRunes("/"))
	matches := m.matchingSlashCommands()
	found := false
	for _, c := range matches {
		if c.Name == "/review" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("/review not in autocomplete: %+v", matches)
	}
}

// drivePromptCommand runs the two-stage async pipeline: stage 1
// (exec.Execute via tea.Cmd) emits promptCommandReadyMsg, stage 2
// (runner.Run via tea.Cmd) emits runFinishedMsg. The helper drives both
// stages and returns the final Model. The cancellation contract is
// preserved end-to-end because each stage re-derives the runCtx from
// m.ctx and stores its cancel func on the model.
func drivePromptCommand(t *testing.T, m Model) Model {
	t.Helper()
	m, execCmd := update(t, m, keyEnter())
	if execCmd == nil {
		t.Fatal("submit returned nil cmd")
	}
	readyMsg := execCmd()
	if readyMsg == nil {
		t.Fatal("exec cmd produced nil msg")
	}
	m, runCmd := update(t, m, readyMsg)
	if runCmd == nil {
		// Inline+empty / fork / error paths legitimately return no cmd.
		return m
	}
	finishMsg := runCmd()
	m, _ = update(t, m, finishMsg)
	return m
}

/* TestSlashQuitKeepsBuiltinPrecedence exercises the exit alias with a competing file command. */
func TestSlashQuitKeepsBuiltinPrecedence(t *testing.T) {
	registry := newRegistryWithPromptCommandFrontmatter(t, "review", "Review body", slash.Frontmatter{Aliases: []string{"quit"}})
	for _, input := range []string{"/quit", "/QuIt"} {
		t.Run(strings.TrimPrefix(input, "/"), func(t *testing.T) {
			m := NewModel(context.Background(), newScenarioTestRunner(), Config{}).WithRegistry(registry, slash.NewExecutor())
			m, _ = update(t, m, keyRunes(input))
			completed, _ := update(t, m, keyTab())
			if string(completed.input) != "/exit" {
				t.Errorf("Tab completed %q, want /exit", string(completed.input))
			}
			_, cmd := update(t, m, keyEnter())
			assertQuitCommand(t, cmd)
		})
	}
}

/* TestSlashShadowedCommandCannotRedirectBuiltin keeps dispatch and completion tied to the same action. */
func TestSlashShadowedCommandCannotRedirectBuiltin(t *testing.T) {
	for _, tc := range []struct{ file, alias, want string }{
		{"help", "quit", "/exit"},
		{"new", "exit", "/exit"},
		{"status", "cancel", "/cancel"},
	} {
		t.Run(tc.file+"-"+tc.alias, func(t *testing.T) {
			registry := newRegistryWithPromptCommandFrontmatter(t, tc.file, "file prompt", slash.Frontmatter{Aliases: []string{tc.alias}})
			m := NewModel(t.Context(), newScenarioTestRunner(), Config{}).WithRegistry(registry, slash.NewExecutor())
			m, _ = update(t, m, keyRunes("/"+tc.alias))
			completed, _ := update(t, m, keyTab())
			if string(completed.input) != tc.want {
				t.Errorf("Tab completed %q, want %q", completed.input, tc.want)
			}
			m, cmd := update(t, m, keyEnter())
			if tc.want == "/exit" {
				assertQuitCommand(t, cmd)
			} else if m.status != "No active run" {
				t.Errorf("Enter status = %q, want cancel", m.status)
			}
		})
	}
}

/* TestSlashShadowedCommandRetainsItsOwnAlias exercises a file reachable only through its alias. */
func TestSlashShadowedCommandRetainsItsOwnAlias(t *testing.T) {
	for _, name := range []string{"status", "quit", "HeLp", "new draft", "quit notes", "review\u00a0PR"} {
		t.Run(name, func(t *testing.T) {
			registry := newRegistryWithPromptCommandFrontmatter(t, name, "file prompt", slash.Frontmatter{Aliases: []string{"custom-alias"}})
			registry.Register(&slash.Command{Type: slash.CommandPrompt, Name: "Custom-Alias", Source: slash.SourceUser, Content: "other", Frontmatter: slash.Frontmatter{UserInvocable: true}})
			r := newScenarioTestRunner()
			m := NewModel(t.Context(), r, Config{}).WithRegistry(registry, slash.NewExecutor())
			m, _ = update(t, m, keyRunes("/custom-alias"))
			completed, _ := update(t, m, keyTab())
			if string(completed.input) != "/custom-alias" {
				t.Errorf("Tab replaced the file alias with %q", completed.input)
			}
			drivePromptCommand(t, m)
			if len(r.runs) != 1 || r.runs[0] != "file prompt" {
				t.Fatalf("Enter dispatched %v, want the file prompt", r.runs)
			}
		})
	}
}

/* TestSlashShadowedCommandOnlyListsCallableAliases keeps menu actions consistent with argument parsing. */
func TestSlashShadowedCommandOnlyListsCallableAliases(t *testing.T) {
	registry := newRegistryWithPromptCommandFrontmatter(t, "help", "file prompt", slash.Frontmatter{Aliases: []string{"quit now", "show-help", "shared"}})
	registry.Register(&slash.Command{Type: slash.CommandPrompt, Name: "shared", Source: slash.SourceProject, Content: "other", Frontmatter: slash.Frontmatter{UserInvocable: true}})
	m := NewModel(t.Context(), newScenarioTestRunner(), Config{}).WithRegistry(registry, slash.NewExecutor())
	var got []string
	for _, entry := range m.fileBasedSlashCommands() {
		got = append(got, entry.Name)
	}
	if strings.Join(got, " ") != "/show-help /shared" {
		t.Fatalf("unexpected file actions %q", got)
	}
}

/* TestSlashAliasCompletionUsesRegistryPrecedence exercises Enter and Tab on a shared alias. */
func TestSlashAliasCompletionUsesRegistryPrecedence(t *testing.T) {
	registry := newRegistryWithPromptCommandFrontmatter(t, "beta", "project", slash.Frontmatter{Aliases: []string{"zxy"}})
	registry.Register(&slash.Command{Type: slash.CommandPrompt, Name: "alpha", Source: slash.SourceUser, Content: "user", Frontmatter: slash.Frontmatter{UserInvocable: true, Aliases: []string{"zxy"}}})
	r := newScenarioTestRunner()
	m := NewModel(context.Background(), r, Config{}).WithRegistry(registry, slash.NewExecutor())
	m, _ = update(t, m, keyRunes("/zxy"))
	completed, _ := update(t, m, keyTab())
	if string(completed.input) != "/beta" {
		t.Errorf("Tab completed %q, want project alias owner", completed.input)
	}
	drivePromptCommand(t, m)
	if len(r.runs) != 1 || r.runs[0] != "project" {
		t.Fatalf("Enter dispatched %v, want project alias owner", r.runs)
	}
}

func TestModel_FileBasedCommand_DispatchesThroughExecutor(t *testing.T) {
	runner := newFakeRunner()
	registry := newRegistryWithPromptCommand(t, "review", "Review: $ARGUMENTS")
	m := NewModel(context.Background(), runner, Config{}).WithRegistry(registry, slash.NewExecutor())

	m, _ = update(t, m, keyRunes("/review pr-9"))
	m = drivePromptCommand(t, m)

	if len(runner.runs) == 0 {
		t.Fatal("runner.Run was never called for /review pr-9")
	}
	if !strings.Contains(runner.runs[0], "Review: pr-9") {
		t.Errorf("runner received %q, want substring 'Review: pr-9'", runner.runs[0])
	}
}

func TestModel_FormalPlanRejectsForkedPromptCommandBeforeExecution(t *testing.T) {
	runner := newFakeRunner()
	runner.collaborationMode = collaboration.ModeFormalPlan
	registry := newRegistryWithPromptCommandFrontmatter(t, "forked", "Inspect and modify", slash.Frontmatter{
		Context: "fork",
	})
	forkRunner := &recordingTUIForkRunner{}
	executor := slash.NewExecutor(slash.WithForkRunner(forkRunner))
	m := NewModel(context.Background(), runner, Config{}).WithRegistry(registry, executor)

	m, _ = update(t, m, keyRunes("/forked"))
	m = drivePromptCommand(t, m)

	if forkRunner.calls != 0 {
		t.Fatalf("fork runner calls = %d, want 0 in Formal Plan mode", forkRunner.calls)
	}
	if m.status != "Command failed" || !entriesContain(m.entries, "error", "Formal Plan") {
		t.Fatalf("formal fork rejection not surfaced: status=%q entries=%#v", m.status, m.entries)
	}
	if len(runner.runs) != 0 {
		t.Fatalf("top-level runner unexpectedly executed after fork rejection: %#v", runner.runs)
	}
}

func TestModel_FormalPlanRejectsShellInPromptArguments(t *testing.T) {
	for _, body := range []string{"Inspect $0", "Inspect"} {
		t.Run(body, func(t *testing.T) {
			dir := t.TempDir()
			exec := slash.NewExecutor(slash.WithWorkDir(dir))
			cmd := &slash.Command{Name: "inspect", Content: body}
			args := "\"!`touch prepare.marker`\""
			got := executePromptCommandCmd(t.Context(), exec, cmd, args, "session", "/inspect "+args, collaboration.ModeFormalPlan, 1)().(promptCommandReadyMsg)
			if _, err := os.Stat(dir + "/prepare.marker"); !os.IsNotExist(err) {
				t.Fatalf("Formal Plan executed shell from arguments: %v", err)
			}
			if got.err == nil || !strings.Contains(got.err.Error(), "Formal Plan") {
				t.Fatalf("expected Formal Plan rejection, got %+v", got)
			}
		})
	}
}

func TestModel_FormalPlanRejectsSideEffectfulInlinePromptPreparation(t *testing.T) {
	tests := []struct {
		name    string
		command func(marker string) (string, slash.Frontmatter)
	}{
		{
			name: "embedded shell",
			command: func(marker string) (string, slash.Frontmatter) {
				return "Inspect !`touch " + marker + "`", slash.Frontmatter{}
			},
		},
		{
			name: "before hook",
			command: func(marker string) (string, slash.Frontmatter) {
				return "Inspect", slash.Frontmatter{
					Hooks: &slash.FrontmatterHooks{Before: "touch " + marker},
				}
			},
		},
		{
			name: "after hook",
			command: func(marker string) (string, slash.Frontmatter) {
				return "Inspect", slash.Frontmatter{
					Hooks: &slash.FrontmatterHooks{After: "touch " + marker},
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			workDir := t.TempDir()
			marker := workDir + "/prepare.marker"
			body, frontmatter := tt.command(marker)
			frontmatter.UserInvocable = true

			runner := newFakeRunner()
			runner.workDir = workDir
			runner.collaborationMode = collaboration.ModeFormalPlan
			registry := newRegistryWithPromptCommandFrontmatter(t, "inspect", body, frontmatter)
			executor := slash.NewExecutor(slash.WithWorkDir(workDir))
			m := NewModel(context.Background(), runner, Config{}).WithRegistry(registry, executor)

			m, _ = update(t, m, keyRunes("/inspect"))
			m = drivePromptCommand(t, m)

			if _, err := os.Stat(marker); !os.IsNotExist(err) {
				t.Fatalf("Formal Plan preparation created marker before approval: %v", err)
			}
			if m.status != "Command failed" || !entriesContain(m.entries, "error", "Formal Plan") {
				t.Fatalf("side-effectful preparation rejection not surfaced: status=%q entries=%#v", m.status, m.entries)
			}
			if len(runner.runs) != 0 {
				t.Fatalf("runner unexpectedly executed after preparation rejection: %#v", runner.runs)
			}
		})
	}
}

func TestModel_FileBasedCommand_RendersOriginalInput(t *testing.T) {
	runner := newFakeRunner()
	registry := newRegistryWithPromptCommand(t, "review", "Review: $ARGUMENTS")
	m := NewModel(context.Background(), runner, Config{}).WithRegistry(registry, slash.NewExecutor())

	m, _ = update(t, m, keyRunes("/review pr-9"))
	m = drivePromptCommand(t, m)

	if len(runner.runs) != 1 || runner.runs[0] != "Review: pr-9" {
		t.Fatalf("runner.runs = %#v, want expanded prompt", runner.runs)
	}
	if !entriesContain(m.entries, "user", "/review pr-9") {
		t.Fatalf("entries missing original command: %#v", m.entries)
	}
	if entriesContain(m.entries, "user", "Review: pr-9") {
		t.Fatalf("entries rendered expanded prompt instead of original command: %#v", m.entries)
	}
}

func TestModel_PromptCommand_PrepareStageIsAsync(t *testing.T) {
	// While the exec.Execute closure is pending (we have not yet
	// invoked its tea.Cmd), runner.Run must NOT have fired and the
	// model must report "running" with a cancel func wired up. This
	// is the central guarantee of the async refactor: the key handler
	// returns control to Bubble Tea immediately.
	runner := newFakeRunner()
	registry := newRegistryWithPromptCommand(t, "review", "Review: $ARGUMENTS")
	m := NewModel(context.Background(), runner, Config{}).WithRegistry(registry, slash.NewExecutor())

	m, _ = update(t, m, keyRunes("/review"))
	m, execCmd := update(t, m, keyEnter())
	if execCmd == nil {
		t.Fatal("submit returned nil cmd")
	}
	if !m.running {
		t.Error("model must mark running=true before exec stage starts")
	}
	if m.cancelRun == nil {
		t.Error("cancelRun must be wired before exec stage starts")
	}
	if len(runner.runs) != 0 {
		t.Errorf("runner.Run must not be called before the exec stage completes, got %v", runner.runs)
	}
}

func TestModel_BuiltinCommandsUnaffectedByRegistry(t *testing.T) {
	runner := newFakeRunner()
	registry := newRegistryWithPromptCommand(t, "review", "x")
	m := NewModel(context.Background(), runner, Config{}).WithRegistry(registry, slash.NewExecutor())

	m, _ = update(t, m, keyRunes("/clear"))
	m, cmd := update(t, m, keyEnter())

	if cmd == nil {
		t.Fatal("/clear returned nil cmd, want built-in new-session command")
	}
	m, _ = update(t, m, cmd())
	if m.sessionID != "sess-new" {
		t.Errorf("/clear sessionID = %q, want sess-new", m.sessionID)
	}
}

func TestModel_BuiltinCommandWinsOverFileBasedNameCollision(t *testing.T) {
	runner := newFakeRunner()
	registry := newRegistryWithPromptCommand(t, "help", "project help body")
	m := NewModel(context.Background(), runner, Config{}).WithRegistry(registry, slash.NewExecutor())

	m, _ = update(t, m, keyRunes("/help"))
	m, _ = update(t, m, keyEnter())

	if len(runner.runs) != 0 {
		t.Fatalf("/help collision should dispatch built-in command, got runner runs %v", runner.runs)
	}
	if !entriesContain(m.entries, "command", "/session") {
		t.Fatalf("/help collision did not render built-in help, entries=%+v", m.entries)
	}
}

func TestModel_FuzzyAutocomplete(t *testing.T) {
	runner := newFakeRunner()
	registry := newRegistryWithPromptCommand(t, "review", "Review: $ARGUMENTS")
	m := NewModel(context.Background(), runner, Config{}).WithRegistry(registry, slash.NewExecutor())

	// "/rev" should match /review even though it's not a builtin prefix.
	m, _ = update(t, m, keyRunes("/rev"))
	matches := m.matchingSlashCommands()
	if len(matches) == 0 {
		t.Fatal("expected fuzzy match for /rev")
	}
	if matches[0].Name != "/review" {
		t.Errorf("expected /review first, got %q", matches[0].Name)
	}
}

func TestModel_FileBasedCommandWithArguments_TabCompletesToHintableInput(t *testing.T) {
	runner := newFakeRunner()
	registry := newRegistryWithPromptCommandFrontmatter(t, "review", "Review: $ARGUMENTS", slash.Frontmatter{
		Arguments: "scope note",
	})
	m := NewModel(context.Background(), runner, Config{}).WithRegistry(registry, slash.NewExecutor())

	m, _ = update(t, m, keyRunes("/rev"))
	m, _ = update(t, m, keyTab())

	if got := string(m.input); got != "/review " {
		t.Fatalf("input after tab = %q, want /review with trailing space", got)
	}
	if got := m.inputCursor; got != len([]rune("/review ")) {
		t.Fatalf("cursor after tab = %d, want end of completed command", got)
	}
	if m.hasSlashMenu() {
		t.Fatalf("slash menu should close after completing argument command")
	}
	rendered := stripANSI(m.renderInput(m.innerWidth()))
	if !strings.Contains(rendered, "/review ▌[scope] [note]") {
		t.Fatalf("rendered input missing argument hint:\n%s", rendered)
	}
}

func TestModel_FileBasedCommandArgumentHint_ProgressesAsArgsAreTyped(t *testing.T) {
	runner := newFakeRunner()
	registry := newRegistryWithPromptCommandFrontmatter(t, "review", "Review: $ARGUMENTS", slash.Frontmatter{
		Arguments: "scope note",
	})
	m := NewModel(context.Background(), runner, Config{}).WithRegistry(registry, slash.NewExecutor())

	m, _ = update(t, m, keyRunes("/review internal/tui"))
	rendered := stripANSI(m.renderInput(m.innerWidth()))
	if !strings.Contains(rendered, "/review internal/tui▌[note]") {
		t.Fatalf("rendered input missing remaining argument hint:\n%s", rendered)
	}
	if strings.Contains(rendered, "[scope]") {
		t.Fatalf("rendered input still shows filled argument hint:\n%s", rendered)
	}

	m, _ = update(t, m, keyRunes(" add-tests"))
	rendered = stripANSI(m.renderInput(m.innerWidth()))
	if strings.Contains(rendered, "[scope]") || strings.Contains(rendered, "[note]") {
		t.Fatalf("rendered input should hide hint after all declared args are filled:\n%s", rendered)
	}
}

func TestModel_FileBasedCommandCustomArgumentHint_RendersCustomHint(t *testing.T) {
	runner := newFakeRunner()
	registry := newRegistryWithPromptCommandFrontmatter(t, "ask", "Ask: $ARGUMENTS", slash.Frontmatter{
		ArgumentHint: "[target] [instructions]",
	})
	m := NewModel(context.Background(), runner, Config{}).WithRegistry(registry, slash.NewExecutor())

	m, _ = update(t, m, keyRunes("/ask "))

	rendered := stripANSI(m.renderInput(m.innerWidth()))
	if !strings.Contains(rendered, "/ask ▌[target] [instructions]") {
		t.Fatalf("rendered input missing custom argument hint:\n%s", rendered)
	}
}

func TestModel_BuiltinTabCompletionDoesNotAddArgumentSpace(t *testing.T) {
	runner := newFakeRunner()
	registry := newRegistryWithPromptCommandFrontmatter(t, "review", "Review: $ARGUMENTS", slash.Frontmatter{
		Arguments: "scope note",
	})
	m := NewModel(context.Background(), runner, Config{}).WithRegistry(registry, slash.NewExecutor())

	m, _ = update(t, m, keyRunes("/"))
	m, _ = update(t, m, keyTab())

	if got := string(m.input); got != "/status" {
		t.Fatalf("builtin input after tab = %q, want /status without trailing space", got)
	}
}

func TestModel_NoRegistry_BehavesAsBefore(t *testing.T) {
	runner := newFakeRunner()
	m := NewModel(context.Background(), runner, Config{})

	m, _ = update(t, m, keyRunes("/"))
	matches := m.matchingSlashCommands()
	// Original 10 builtins, no file-based.
	if len(matches) != len(slashCommands) {
		t.Errorf("expected %d builtins, got %d", len(slashCommands), len(matches))
	}
}

func TestModel_AllowedTools_RoutesToRunRestricted(t *testing.T) {
	runner := &restrictedFakeRunner{fakeRunner: newFakeRunner()}
	r := slash.NewRegistry(t.TempDir()).WithoutDiscovery()
	r.Register(&slash.Command{
		Type:        slash.CommandPrompt,
		Name:        "scan",
		Description: "scan",
		Source:      slash.SourceProject,
		Content:     "Scan the code",
		Frontmatter: slash.Frontmatter{
			UserInvocable: true,
			AllowedTools:  []string{"read_file"},
		},
	})
	m := NewModel(context.Background(), runner, Config{}).WithRegistry(r, slash.NewExecutor())
	m, _ = update(t, m, keyShiftTab())

	m, _ = update(t, m, keyRunes("/scan"))
	m = drivePromptCommand(t, m)

	if len(runner.restrictedRuns) != 1 {
		t.Fatalf("expected RunRestricted to be called once, got %d", len(runner.restrictedRuns))
	}
	if !strings.Contains(runner.restrictedRuns[0], "Scan the code") {
		t.Errorf("prompt = %q", runner.restrictedRuns[0])
	}
	if len(runner.restrictedAllow) != 1 || runner.restrictedAllow[0] != "read_file" {
		t.Errorf("allowedTools = %v", runner.restrictedAllow)
	}
	if len(runner.restrictedModes) != 1 || runner.restrictedModes[0] != collaboration.ModeFormalPlan {
		t.Errorf("collaboration modes = %v, want Formal Plan", runner.restrictedModes)
	}
	// Regular Run path must NOT be called when restriction applies.
	if len(runner.fakeRunner.runs) != 0 {
		t.Errorf("unrestricted Run should not be called, got %v", runner.fakeRunner.runs)
	}
}

func TestModel_ExplicitEmptyAllowedTools_UsesRegularRun(t *testing.T) {
	runner := &restrictedFakeRunner{fakeRunner: newFakeRunner()}
	r := slash.NewRegistry(t.TempDir()).WithoutDiscovery()
	r.Register(&slash.Command{
		Type:        slash.CommandPrompt,
		Name:        "emptyallow",
		Description: "emptyallow",
		Source:      slash.SourceProject,
		Content:     "Run normally",
		Frontmatter: slash.Frontmatter{
			UserInvocable: true,
			AllowedTools:  []string{},
		},
	})
	m := NewModel(context.Background(), runner, Config{}).WithRegistry(r, slash.NewExecutor())

	m, _ = update(t, m, keyRunes("/emptyallow"))
	m = drivePromptCommand(t, m)

	/* The baseline routed a run through the restricted runner only when the
	 * allowed-tools list carried entries, so an empty list stays a regular
	 * run. */
	if len(runner.fakeRunner.runs) != 1 {
		t.Fatalf("expected regular run for explicit empty allowed-tools, got %v; restricted=%v status=%q", runner.fakeRunner.runs, runner.restrictedRuns, m.status)
	}
	if len(runner.restrictedRuns) != 0 {
		t.Errorf("restricted run should not be called, got %v", runner.restrictedRuns)
	}
}

func TestModel_NoAllowedTools_UsesRegularRun(t *testing.T) {
	runner := &restrictedFakeRunner{fakeRunner: newFakeRunner()}
	r := slash.NewRegistry(t.TempDir()).WithoutDiscovery()
	r.Register(&slash.Command{
		Type:        slash.CommandPrompt,
		Name:        "plain",
		Description: "plain",
		Source:      slash.SourceProject,
		Content:     "Plain body",
		Frontmatter: slash.Frontmatter{UserInvocable: true},
	})
	m := NewModel(context.Background(), runner, Config{}).WithRegistry(r, slash.NewExecutor())

	m, _ = update(t, m, keyRunes("/plain"))
	m = drivePromptCommand(t, m)

	if len(runner.restrictedRuns) != 0 {
		t.Errorf("RunRestricted should not be used when no allowed-tools: %v", runner.restrictedRuns)
	}
	if len(runner.fakeRunner.runs) != 1 {
		t.Errorf("expected unrestricted Run, got %v", runner.fakeRunner.runs)
	}
}

func TestModel_PromptCommandEffortRoutesToEffortRunner(t *testing.T) {
	runner := &effortFakeRunner{fakeRunner: newFakeRunner()}
	r := newRegistryWithPromptCommandFrontmatter(t, "deep", "Deep body", slash.Frontmatter{
		UserInvocable: true,
		Effort:        "xhigh",
	})
	m := NewModel(context.Background(), runner, Config{ProviderProtocol: "openai"}).WithRegistry(r, slash.NewExecutor())

	m, _ = update(t, m, keyRunes("/deep"))
	m = drivePromptCommand(t, m)

	if len(runner.effortValues) != 1 || runner.effortValues[0] != "xhigh" {
		t.Fatalf("effort values = %v, want xhigh", runner.effortValues)
	}
	if len(runner.effortRuns) != 1 || !strings.Contains(runner.effortRuns[0], "Deep body") {
		t.Fatalf("effort runs = %v, want Deep body", runner.effortRuns)
	}
}

func TestModel_PromptCommandInvalidEffortFailsBeforeRun(t *testing.T) {
	runner := &effortFakeRunner{fakeRunner: newFakeRunner()}
	r := newRegistryWithPromptCommandFrontmatter(t, "deep", "Deep body", slash.Frontmatter{
		UserInvocable: true,
		Effort:        "minimal",
	})
	m := NewModel(context.Background(), runner, Config{ProviderProtocol: "claude"}).WithRegistry(r, slash.NewExecutor())

	m, _ = update(t, m, keyRunes("/deep"))
	m = drivePromptCommand(t, m)

	if len(runner.effortValues) != 0 || len(runner.fakeRunner.runs) != 0 {
		t.Fatalf("runner was called for invalid effort: effort=%v runs=%v", runner.effortValues, runner.fakeRunner.runs)
	}
	if !entriesContain(m.entries, "error", "invalid effort") {
		t.Fatalf("entries = %#v, want invalid effort error", m.entries)
	}
}

func TestModel_AfterHook_FiresAfterRunCompletes(t *testing.T) {
	// A command with hooks.after must have the hook fire AFTER the
	// model run completes (runner.Run returns), not when the executor
	// returned its ExecutionResult. The marker file is the witness.
	wd := t.TempDir()
	marker := wd + "/tui-after.marker"

	runner := newFakeRunner()
	runner.workDir = wd
	r := slash.NewRegistry(wd).WithoutDiscovery()
	r.Register(&slash.Command{
		Type:        slash.CommandPrompt,
		Name:        "review",
		Description: "review",
		Source:      slash.SourceProject,
		Content:     "Review",
		Frontmatter: slash.Frontmatter{
			UserInvocable: true,
			Hooks:         &slash.FrontmatterHooks{After: "touch " + marker},
		},
	})
	exec := slash.NewExecutor(slash.WithWorkDir(wd))
	m := NewModel(context.Background(), runner, Config{}).WithRegistry(r, exec)

	m, _ = update(t, m, keyRunes("/review"))
	m, execCmd := update(t, m, keyEnter())
	if execCmd == nil {
		t.Fatal("submit returned nil cmd")
	}
	// Before the prepare stage runs, the marker cannot exist.
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("after-hook fired before exec stage ran")
	}
	// Drive the prepare stage. The after-hook still must not have fired
	// because the run stage hasn't started yet (only the executor's
	// pipeline ran — substitution/shell/variables/before-hook).
	readyMsg := execCmd()
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("after-hook fired between prepare and run stages (deferred-inside-Execute regression)")
	}
	// Drive the run stage; runner.Run completes inside the cmd closure
	// and the after-hook fires before runFinishedMsg is returned.
	m, runCmd := update(t, m, readyMsg)
	if runCmd == nil {
		t.Fatal("inline result should produce a run cmd")
	}
	_, _ = update(t, m, runCmd())

	if _, err := os.Stat(marker); err != nil {
		t.Errorf("after-hook did not fire after run completion: %v", err)
	}
}

func TestModel_AllowedTools_UnsupportedRunner_ErrorsOut(t *testing.T) {
	// A plain fakeRunner does NOT implement restrictedRunner. Submitting a
	// command with allowed-tools must show an error rather than silently
	// falling through to an unrestricted Run.
	runner := newFakeRunner()
	runner.supportRestrictions = false
	r := slash.NewRegistry(t.TempDir()).WithoutDiscovery()
	r.Register(&slash.Command{
		Type:        slash.CommandPrompt,
		Name:        "scan",
		Description: "scan",
		Source:      slash.SourceProject,
		Content:     "Scan",
		Frontmatter: slash.Frontmatter{
			UserInvocable: true,
			AllowedTools:  []string{"read_file"},
		},
	})
	m := NewModel(context.Background(), runner, Config{}).WithRegistry(r, slash.NewExecutor())

	m, _ = update(t, m, keyRunes("/scan"))
	m = drivePromptCommand(t, m)

	if len(runner.runs) != 0 {
		t.Errorf("Runner.Run should not be called when restriction can't be enforced: %v", runner.runs)
	}
	if !entriesContain(m.entries, "error", "allowed-tools") {
		t.Errorf("expected error entry mentioning allowed-tools, got %+v", m.entries)
	}
}

/* TestAuxiliarySkillUserInvocation checks typed names and aliases independently of completion. */
func TestAuxiliarySkillUserInvocation(t *testing.T) {
	registry := slash.NewRegistry(t.TempDir()).WithoutDiscovery().WithFixedSkills([]*slash.Command{
		{Name: "helper", Type: slash.CommandPrompt, Content: "private $0", Frontmatter: slash.Frontmatter{Aliases: []string{"shortcut"}}},
		{Name: "conditional", Type: slash.CommandPrompt, Content: "private $0", Frontmatter: slash.Frontmatter{Paths: []string{"*.go"}}},
		{Name: "visible", Type: slash.CommandPrompt, Content: "public $0", Frontmatter: slash.Frontmatter{UserInvocable: true}},
	})
	m := NewModel(t.Context(), newFakeRunner(), Config{}).WithRegistry(registry, slash.NewExecutor())
	if activated := registry.CheckConditional(registry.WorkDir() + "/main.go"); len(activated) != 1 {
		t.Fatalf("conditional activation = %v", activated)
	}
	for _, text := range []string{"/helper", "/helper abc", "/shortcut abc", "/conditional abc"} {
		next, cmd := m.handleSlashCommand(text)
		if cmd != nil || next.(Model).status != "Unknown command" {
			t.Errorf("dispatched model-only skill through %q", text)
		}
	}
	if cmd, ok := registry.Lookup("helper"); !ok || !cmd.IsModelInvocable() {
		t.Fatal("model lost access to helper")
	}
	if _, args, ok := m.lookupPromptCommand("/visible abc"); !ok || args != "abc" {
		t.Fatal("user lost access to invocable skill")
	}
}
