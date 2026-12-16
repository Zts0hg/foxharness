package agentops

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Zts0hg/foxharness/internal/app"
	"github.com/Zts0hg/foxharness/internal/provider"
	"github.com/Zts0hg/foxharness/internal/schema"
	"github.com/Zts0hg/foxharness/internal/tools"
)

func TestDVAOP002RunnerWaitsForAcceptedWork(t *testing.T) {
	for _, test := range []struct {
		name string
		stop func(context.CancelFunc, chan Task)
	}{
		{name: "task channel closed", stop: func(_ context.CancelFunc, tasks chan Task) { close(tasks) }},
		{name: "context cancelled", stop: func(cancel context.CancelFunc, tasks chan Task) {
			cancel()
			close(tasks)
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			started := make(chan struct{})
			release := make(chan struct{})
			finished := make(chan struct{})
			runner := &Runner{runTask: func(context.Context, Task) error {
				close(started)
				<-release
				close(finished)
				return nil
			}}
			tasks := make(chan Task)
			ctx, cancel := context.WithCancel(context.Background())
			returned := make(chan struct{})
			go func() {
				runner.Start(ctx, tasks)
				close(returned)
			}()
			tasks <- Task{TaskID: "accepted"}
			<-started
			test.stop(cancel, tasks)
			select {
			case <-returned:
				t.Fatal("Runner.Start returned before accepted work finished")
			case <-time.After(20 * time.Millisecond):
			}
			close(release)
			<-finished
			<-returned
			cancel()
		})
	}
}

func TestDVAOP002AcceptedPermitWaiterIsCancelledWithoutStarting(t *testing.T) {
	firstStarted := make(chan struct{})
	var secondStarted atomic.Bool
	observer := &recordingAgentOpsTaskOutcomeObserver{}
	runner := &Runner{
		maxConcurrentTasks:  1,
		taskOutcomeObserver: observer,
		runTask: func(ctx context.Context, task Task) error {
			if task.TaskID == "first" {
				close(firstStarted)
				<-ctx.Done()
				return ctx.Err()
			}
			secondStarted.Store(true)
			return ctx.Err()
		},
	}
	tasks := make(chan Task)
	ctx, cancel := context.WithCancel(context.Background())
	returned := make(chan struct{})
	go func() {
		runner.Start(ctx, tasks)
		close(returned)
	}()
	tasks <- Task{TaskID: "first"}
	<-firstStarted
	secondAccepted := make(chan struct{})
	go func() {
		tasks <- Task{TaskID: "second"}
		close(secondAccepted)
	}()
	<-secondAccepted
	cancel()
	close(tasks)
	<-returned
	if secondStarted.Load() {
		t.Fatal("accepted permit waiter started after process cancellation")
	}
	seen := make(map[string]TaskOutcome)
	for _, outcome := range observer.snapshot() {
		seen[outcome.TaskID] = outcome
	}
	if got := seen["second"]; got.Status != TaskOutcomeCancelled || got.Reason != TaskOutcomeReasonCancellation {
		t.Fatalf("second outcome = %#v, want correlated cancellation without execution", got)
	}
}

func TestDVAOP003EveryExecutionPathEmitsOneTypedOutcome(t *testing.T) {
	tests := []struct {
		name         string
		parent       func() context.Context
		runTask      func(context.Context, Task) error
		wantStatus   TaskOutcomeStatus
		wantReason   TaskOutcomeReason
		wantDelivery bool
	}{
		{
			name:   "success",
			parent: context.Background,
			runTask: func(context.Context, Task) error {
				return nil
			},
			wantStatus: TaskOutcomeCompleted,
			wantReason: TaskOutcomeReasonCompleted,
		},
		{
			name:   "ordinary failure",
			parent: context.Background,
			runTask: func(context.Context, Task) error {
				return errors.New("ordinary")
			},
			wantStatus:   TaskOutcomeFailed,
			wantReason:   TaskOutcomeReasonFailure,
			wantDelivery: true,
		},
		{
			name:   "timeout",
			parent: context.Background,
			runTask: func(ctx context.Context, _ Task) error {
				<-ctx.Done()
				return ctx.Err()
			},
			wantStatus:   TaskOutcomeCancelled,
			wantReason:   TaskOutcomeReasonTimeout,
			wantDelivery: true,
		},
		{
			name: "cancellation",
			parent: func() context.Context {
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				return ctx
			},
			runTask: func(ctx context.Context, _ Task) error {
				return ctx.Err()
			},
			wantStatus:   TaskOutcomeCancelled,
			wantReason:   TaskOutcomeReasonCancellation,
			wantDelivery: true,
		},
		{
			name:   "panic",
			parent: context.Background,
			runTask: func(context.Context, Task) error {
				panic("task panic")
			},
			wantStatus:   TaskOutcomeFailed,
			wantReason:   TaskOutcomeReasonPanic,
			wantDelivery: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			messenger := &verificationMessenger{
				contextErrors: make(chan error, 1),
				deadlines:     make(chan bool, 1),
			}
			observer := &recordingAgentOpsTaskOutcomeObserver{}
			runner := &Runner{messenger: messenger, runTask: test.runTask, taskOutcomeObserver: observer}
			if test.name == "timeout" {
				runner.taskTimeout = time.Nanosecond
			}
			runner.Run(test.parent(), Task{TaskID: test.name, ChatID: "chat"})
			outcomes := observer.snapshot()
			if len(outcomes) != 1 {
				t.Fatalf("outcomes = %#v, want exactly one", outcomes)
			}
			outcome := outcomes[0]
			if outcome.TaskID != test.name || outcome.ChatID != "chat" || outcome.Status != test.wantStatus || outcome.Reason != test.wantReason {
				t.Fatalf("outcome = %#v, want task/chat/status/reason %s/chat/%s/%s", outcome, test.name, test.wantStatus, test.wantReason)
			}
			wantCalls := int32(0)
			if test.wantDelivery {
				wantCalls = 1
			}
			if calls := messenger.calls.Load(); calls != wantCalls {
				t.Fatalf("terminal deliveries = %d, want %d", calls, wantCalls)
			}
			if !test.wantDelivery {
				return
			}
			if got := <-messenger.contextErrors; got != nil {
				t.Fatalf("terminal delivery context error = %v, want fresh context", got)
			}
			if hasDeadline := <-messenger.deadlines; !hasDeadline {
				t.Fatal("terminal delivery context has no deadline")
			}
		})
	}
}

func TestDVAOP003PanicReleasesCapacityBeforeTerminalTransition(t *testing.T) {
	observer := &blockingAgentOpsTaskOutcomeObserver{
		panicObserved: make(chan struct{}),
		releasePanic:  make(chan struct{}),
	}
	afterStarted := make(chan struct{})
	runner := &Runner{
		maxConcurrentTasks:  1,
		taskOutcomeObserver: observer,
		runTask: func(_ context.Context, task Task) error {
			if task.TaskID == "panic" {
				panic("task panic")
			}
			close(afterStarted)
			return nil
		},
	}
	tasks := make(chan Task, 2)
	tasks <- Task{TaskID: "panic", ChatID: "chat"}
	tasks <- Task{TaskID: "after", ChatID: "chat"}
	close(tasks)
	done := make(chan struct{})
	go func() {
		runner.Start(context.Background(), tasks)
		close(done)
	}()
	<-observer.panicObserved
	select {
	case <-afterStarted:
	case <-time.After(time.Second):
		t.Fatal("successor did not start while panic terminal observer was blocked")
	}
	close(observer.releasePanic)
	<-done
	outcomes := observer.snapshot()
	if len(outcomes) != 2 {
		t.Fatalf("outcomes = %#v, want one per accepted task", outcomes)
	}
	seen := make(map[string]TaskOutcome)
	for _, outcome := range outcomes {
		seen[outcome.TaskID] = outcome
	}
	if seen["panic"].Reason != TaskOutcomeReasonPanic || seen["after"].Status != TaskOutcomeCompleted {
		t.Fatalf("outcomes = %#v, want correlated panic and successor completion", outcomes)
	}
}

type blockingAgentOpsTaskOutcomeObserver struct {
	recordingAgentOpsTaskOutcomeObserver
	panicObserved chan struct{}
	releasePanic  chan struct{}
}

func (o *blockingAgentOpsTaskOutcomeObserver) ObserveTaskOutcome(outcome TaskOutcome) {
	o.recordingAgentOpsTaskOutcomeObserver.ObserveTaskOutcome(outcome)
	if outcome.Reason == TaskOutcomeReasonPanic {
		close(o.panicObserved)
		<-o.releasePanic
	}
}

func TestDVAOP005DeliveryFailuresAreTypedBoundedAndNonRecursive(t *testing.T) {
	observer := &recordingAgentOpsDeliveryFailureObserver{}
	outcomeObserver := &recordingAgentOpsTaskOutcomeObserver{}
	messenger := &scriptedAgentOpsMessenger{
		errors: []error{errors.New("session delivery failed"), errors.New("final delivery failed")},
	}
	application := &recordingAgentOpsApplication{outcome: &app.RunOutcome{
		SessionID: "session", RunID: "run", FinalMessage: strings.Repeat("x", 6000),
		TracePath: "/trace", MetricsPath: "/metrics",
	}}
	factory := &recordingAgentOpsExecutionFactory{prepared: PreparedTaskExecution{
		Session: app.SessionInfo{ID: "session"},
		Start:   func(context.Context) (TaskApplication, error) { return application, nil },
	}}
	runner := NewRunner(factory, messenger).
		WithDeliveryFailureObserver(observer)
	runner.taskOutcomeObserver = outcomeObserver
	runner.Run(context.Background(), Task{TaskID: "delivery", ChatID: "chat", SenderID: "sender", Text: "incident"})

	texts := messenger.snapshot()
	if len(texts) != 2 {
		t.Fatalf("delivery attempts = %d, want initial and final only", len(texts))
	}
	if runes := len([]rune(texts[1])); runes > maxAgentOpsTextRunes {
		t.Fatalf("final delivery runes = %d, want <= %d", runes, maxAgentOpsTextRunes)
	}
	if !strings.Contains(texts[1], "已截断") {
		t.Fatalf("bounded final delivery lacks truncation marker: %q", texts[1])
	}
	failures := observer.snapshot()
	if len(failures) != 2 {
		t.Fatalf("delivery failures = %#v, want session and final records", failures)
	}
	if failures[0].TaskID != "delivery" || failures[0].ChatID != "chat" || failures[0].Stage != DeliveryStageSession || !strings.Contains(failures[0].Cause.Error(), "session delivery failed") {
		t.Fatalf("session failure = %#v, want correlated typed record", failures[0])
	}
	if failures[1].Stage != DeliveryStageFinal || !strings.Contains(failures[1].Cause.Error(), "final delivery failed") {
		t.Fatalf("final failure = %#v, want correlated typed record", failures[1])
	}
	outcomes := outcomeObserver.snapshot()
	if len(outcomes) != 1 || outcomes[0].Status != TaskOutcomeCompleted || outcomes[0].Reason != TaskOutcomeReasonCompleted {
		t.Fatalf("outcomes = %#v, want completed task despite delivery failures", outcomes)
	}
}

func TestDVAOP005TerminalReasonsMapToTypedDeliveryStages(t *testing.T) {
	for _, test := range []struct {
		reason TaskOutcomeReason
		stage  DeliveryStage
	}{
		{reason: TaskOutcomeReasonFailure, stage: DeliveryStageFailure},
		{reason: TaskOutcomeReasonPanic, stage: DeliveryStagePanicFailure},
		{reason: TaskOutcomeReasonTimeout, stage: DeliveryStageCancellation},
		{reason: TaskOutcomeReasonCancellation, stage: DeliveryStageCancellation},
	} {
		t.Run(string(test.reason), func(t *testing.T) {
			observer := &recordingAgentOpsDeliveryFailureObserver{}
			messenger := &scriptedAgentOpsMessenger{errors: []error{errors.New("transport")}}
			runner := (&Runner{messenger: messenger}).WithDeliveryFailureObserver(observer)
			runner.completeTask(Task{TaskID: "task", ChatID: "chat"}, TaskOutcome{
				TaskID: "task", ChatID: "chat", Status: TaskOutcomeFailed, Reason: test.reason, Error: "cause",
			})
			failures := observer.snapshot()
			if len(failures) != 1 || failures[0].Stage != test.stage {
				t.Fatalf("failures = %#v, want one %s stage", failures, test.stage)
			}
			if calls := messenger.snapshot(); len(calls) != 1 {
				t.Fatalf("recursive delivery calls = %d, want one", len(calls))
			}
		})
	}
}

func TestDVAOP006LogSearchRejectsEscapeAndNonRegularTargets(t *testing.T) {
	logDir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside.log")
	if err := os.WriteFile(outside, []byte("SECRET external evidence\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(logDir, "payment.log")); err != nil {
		t.Fatal(err)
	}
	tool := NewLogSearchTool(logDir)
	_, err := tool.Execute(context.Background(), mustAgentOpsJSON(t, map[string]any{
		"service": "payment",
		"query":   "SECRET",
		"limit":   10,
	}))
	if err == nil {
		t.Fatal("outside-root symlink was opened")
	}

	if err := os.Mkdir(filepath.Join(logDir, "directory.log"), 0o700); err != nil {
		t.Fatal(err)
	}
	_, err = tool.Execute(context.Background(), mustAgentOpsJSON(t, map[string]any{
		"service": "directory",
		"query":   "anything",
		"limit":   10,
	}))
	if err == nil || !strings.Contains(err.Error(), "regular") {
		t.Fatalf("directory target error = %v, want regular-file rejection", err)
	}

	for _, service := range []string{"..", "../outside", `..\outside`, "nested/service", `nested\service`} {
		_, err = tool.Execute(context.Background(), mustAgentOpsJSON(t, map[string]any{
			"service": service,
			"query":   "anything",
			"limit":   10,
		}))
		if err == nil {
			t.Fatalf("invalid service %q was accepted", service)
		}
	}
}

func TestDVAOP006LogSearchResourceBoundsRemainEffective(t *testing.T) {
	logDir := t.TempDir()
	lines := make([]string, 250)
	for i := range lines {
		lines[i] = fmt.Sprintf("ERROR line %03d", i)
	}
	if err := os.WriteFile(filepath.Join(logDir, "bounded.log"), []byte(strings.Join(lines, "\n")), 0o600); err != nil {
		t.Fatal(err)
	}
	tool := NewLogSearchTool(logDir)
	result, err := tool.Execute(context.Background(), mustAgentOpsJSON(t, map[string]any{
		"service": "bounded",
		"query":   "ERROR",
		"limit":   200,
	}))
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got := len(strings.Split(result, "\n")); got != 200 {
		t.Fatalf("matched lines = %d, want 200", got)
	}

	oversized := strings.Repeat("x", maxLogSearchLineBytes+1) + " ERROR\n"
	if err := os.WriteFile(filepath.Join(logDir, "oversized.log"), []byte(oversized), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = tool.Execute(context.Background(), mustAgentOpsJSON(t, map[string]any{
		"service": "oversized",
		"query":   "ERROR",
		"limit":   1,
	}))
	if err == nil || !strings.Contains(err.Error(), "token too long") {
		t.Fatalf("oversized line error = %v, want scanner resource bound", err)
	}
}

type verificationMessenger struct {
	calls         atomic.Int32
	contextErrors chan error
	deadlines     chan bool
}

func (m *verificationMessenger) SendText(ctx context.Context, _ string, _ string) error {
	m.calls.Add(1)
	if m.contextErrors != nil {
		m.contextErrors <- ctx.Err()
	}
	if m.deadlines != nil {
		_, hasDeadline := ctx.Deadline()
		m.deadlines <- hasDeadline
	}
	return nil
}

type recordingAgentOpsTaskOutcomeObserver struct {
	mu       sync.Mutex
	outcomes []TaskOutcome
}

func (o *recordingAgentOpsTaskOutcomeObserver) ObserveTaskOutcome(outcome TaskOutcome) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.outcomes = append(o.outcomes, outcome)
}

func (o *recordingAgentOpsTaskOutcomeObserver) snapshot() []TaskOutcome {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]TaskOutcome(nil), o.outcomes...)
}

type scriptedAgentOpsMessenger struct {
	mu     sync.Mutex
	texts  []string
	errors []error
}

type recordingAgentOpsDeliveryFailureObserver struct {
	mu       sync.Mutex
	failures []DeliveryFailure
}

func (o *recordingAgentOpsDeliveryFailureObserver) ObserveDeliveryFailure(failure DeliveryFailure) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.failures = append(o.failures, failure)
}

func (o *recordingAgentOpsDeliveryFailureObserver) snapshot() []DeliveryFailure {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]DeliveryFailure(nil), o.failures...)
}

func (m *scriptedAgentOpsMessenger) SendText(_ context.Context, _ string, text string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.texts = append(m.texts, text)
	index := len(m.texts) - 1
	if index < len(m.errors) {
		return m.errors[index]
	}
	return nil
}

func (m *scriptedAgentOpsMessenger) snapshot() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.texts...)
}

type longFinalProvider struct{}

func (*longFinalProvider) Generate(context.Context, []schema.Message, []schema.ToolDefinition) (*provider.GenerateResponse, error) {
	return &provider.GenerateResponse{Message: &schema.Message{Role: schema.RoleAssistant, Content: strings.Repeat("x", 6000)}}, nil
}

type agentOpsNamedProvider struct {
	model string
}

func (*agentOpsNamedProvider) Generate(context.Context, []schema.Message, []schema.ToolDefinition) (*provider.GenerateResponse, error) {
	return nil, errors.New("not called")
}

func (p *agentOpsNamedProvider) ModelName() string      { return p.model }
func (*agentOpsNamedProvider) ProviderProtocol() string { return "scripted" }

func mustAgentOpsJSON(t *testing.T, value any) json.RawMessage {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

/* TestPlanPublicLogResult keeps the exact selected public line through the tool registry. */
func TestPlanPublicLogResult(t *testing.T) {
	dir := t.TempDir()
	raw := `{
  "Access": "read",
  "Refresh": "daily"
}`
	if err := os.WriteFile(filepath.Join(dir, "sample.log"), []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	registry := tools.NewRegistry()
	registry.Register(NewLogSearchTool(dir))
	got := registry.Execute(t.Context(), schema.ToolCall{ID: "id", Name: "log_search", Arguments: json.RawMessage(`{"service":"sample","query":"Access","limit":1}`)})
	if got.IsError || got.Output != `  "Access": "read",` {
		t.Error("ordinary log was hidden")
	}
}

/* TestPlanPublicReportSelection preserves a checked public record when only its first line is selected. */
func TestPlanPublicReportSelection(t *testing.T) {
	dir := t.TempDir()
	line := `{"ID":"report-42","Subject":"Inventory report","Refresh":"daily",`
	if err := os.WriteFile(filepath.Join(dir, "sample.log"), []byte(line+"\n"+`"format":"plain"}`), 0600); err != nil {
		t.Fatal(err)
	}
	registry := tools.NewRegistry()
	registry.Register(NewLogSearchTool(dir))
	got := registry.Execute(t.Context(), schema.ToolCall{ID: "id", Name: "log_search", Arguments: json.RawMessage(`{"service":"sample","query":"daily","limit":1}`)})
	if got.IsError || got.Output != line {
		t.Error("filtered matching line from a public report")
	}
}

/* TestPlanAccountStatistics returns ordinary metrics unchanged through the registry. */
func TestPlanAccountStatistics(t *testing.T) {
	dir := t.TempDir()
	registry := tools.NewRegistry()
	registry.Register(NewLogSearchTool(dir))
	for _, body := range []string{
		"{\"Host\":\"urn:uuid:00000000-0000-4000-8000-000000000001\",\"Service\":\"usage\",\n\"Accounts\":{\"active\":7}}",
		`{"Host":"urn:uuid:00000000-0000-4000-8000-000000000001","Accounts":{"active":7}}`,
		`{"Host":"urn:uuid:00000000-0000-4000-8000-000000000001","Service":"audit",
"Accounts":{"reader":{"Access":"read","Refresh":"daily"}}}`,
		`{"Host":"urn:uuid:00000000-0000-4000-8000-000000000001","Accounts":{"user":{"ID":"user","Count":7}}}`,
	} {
		if err := os.WriteFile(filepath.Join(dir, "sample.log"), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		got := registry.Execute(t.Context(), schema.ToolCall{ID: "id", Name: "log_search", Arguments: json.RawMessage(`{"service":"sample","query":":","limit":2}`)})
		if got.IsError || got.Output != body {
			t.Error("filtered public statistics")
		}
	}
}
