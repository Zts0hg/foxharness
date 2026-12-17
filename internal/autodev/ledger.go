package autodev

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

// LedgerItem is one item's authoritative identity, frozen requirement
// revision, source-reconciliation state, and workflow progress record.
type LedgerItem struct {
	ItemID               ItemID              `json:"item_id"`
	SourceID             string              `json:"source_id,omitempty"`
	Slug                 string              `json:"slug"`
	Title                string              `json:"title"`
	Description          string              `json:"description"`
	RequirementBytes     int                 `json:"requirement_bytes"`
	RequirementHash      string              `json:"requirement_hash"`
	RevisionFrozen       bool                `json:"revision_frozen"`
	LegacyBindingPending bool                `json:"legacy_binding_pending,omitempty"`
	SourceState          SourceState         `json:"source_state"`
	SourceOrder          int                 `json:"source_order"`
	Priority             Priority            `json:"priority"`
	Status               Status              `json:"status"`
	Branch               string              `json:"branch,omitempty"`
	Stage                PipelineStage       `json:"stage,omitempty"`
	StageState           StageState          `json:"stage_state"`
	Issue                int                 `json:"issue,omitempty"`
	PR                   int                 `json:"pr,omitempty"`
	Outbox               []RemoteEventRecord `json:"outbox,omitempty"`
	CoreAttempts         []CoreAttemptRecord `json:"core_attempts,omitempty"`
	FeatureDir           string              `json:"feature_dir,omitempty"`
	UpdatedAt            time.Time           `json:"updated_at,omitempty"`
}

// CoreAttemptState distinguishes durable pre-side-effect intent from the one
// terminal outcome later observed for that attempt.
type CoreAttemptState string

const (
	CoreAttemptRunning  CoreAttemptState = "running"
	CoreAttemptTerminal CoreAttemptState = "terminal"
)

// CoreAttemptRecord is the durable retry and side-effect correlation history.
type CoreAttemptRecord struct {
	AttemptID     string            `json:"attempt_id"`
	CorrelationID string            `json:"correlation_id"`
	Stage         PipelineStage     `json:"stage"`
	Ordinal       int               `json:"ordinal"`
	State         CoreAttemptState  `json:"state"`
	OutcomeStatus CoreOutcomeStatus `json:"outcome_status,omitempty"`
	SessionID     string            `json:"session_id,omitempty"`
	RunID         string            `json:"run_id,omitempty"`
	RetryClass    CoreRetryClass    `json:"retry_class,omitempty"`
	Cause         string            `json:"cause,omitempty"`
}

// PipelineStage is the closed vocabulary of durable workflow positions.
// StageContext.Stage remains a runtime string; only values in this set may
// control crash recovery.
type PipelineStage string

const (
	StageNone                    PipelineStage = ""
	StageMaterializeRequirements PipelineStage = "materialize-requirements"
	StageGenerateSpec            PipelineStage = "generate-spec"
	StageSpecToPlan              PipelineStage = "spec-to-plan"
	StagePlanToTasks             PipelineStage = "plan-to-tasks"
	StageImplementTasks          PipelineStage = "implement-tasks"
	StagePublish                 PipelineStage = "publish"
	StageStageChanges            PipelineStage = "stage-changes"
	StageCommitStaged            PipelineStage = "commit-staged"
	StagePush                    PipelineStage = "push"
	StageIssue                   PipelineStage = "issue"
	StagePR                      PipelineStage = "pr"
	StageDone                    PipelineStage = "done"
)

// StageState records whether a stage is awaiting execution, has a durable
// execution intent, or has passed ground-truth verification.
type StageState string

const (
	StageStatePending  StageState = "pending"
	StageStateRunning  StageState = "running"
	StageStateVerified StageState = "verified"
)

// Ledger is the durable, authoritative progress store backed by a JSON file
// (default .vulpine/autodev-state.json). It seeds entries from the
// backlog, never lets backlog status override recorded progress, and
// selects pending work by priority (REQ-021/022/028).
type Ledger struct {
	path        string
	clock       Clock
	items       []*LedgerItem
	persistence ledgerPersistenceOps
}

type ledgerTempFile interface {
	Name() string
	Write([]byte) (int, error)
	Sync() error
	Close() error
}

type ledgerDirFile interface {
	Sync() error
	Close() error
}

type ledgerPersistenceOps struct {
	mkdirAll   func(string, os.FileMode) error
	encode     func(ledgerFile) ([]byte, error)
	createTemp func(string, string) (ledgerTempFile, error)
	rename     func(string, string) error
	remove     func(string) error
	openDir    func(string) (ledgerDirFile, error)
	syncDir    bool
}

func defaultLedgerPersistenceOps() ledgerPersistenceOps {
	return ledgerPersistenceOps{
		mkdirAll: os.MkdirAll,
		encode: func(file ledgerFile) ([]byte, error) {
			return json.MarshalIndent(file, "", "  ")
		},
		createTemp: func(dir, pattern string) (ledgerTempFile, error) {
			return os.CreateTemp(dir, pattern)
		},
		rename:  os.Rename,
		remove:  os.Remove,
		openDir: func(path string) (ledgerDirFile, error) { return os.Open(path) },
		syncDir: runtime.GOOS != "windows",
	}
}

// ledgerFile is the persisted JSON form.
type ledgerFile struct {
	Version int           `json:"version"`
	Items   []*LedgerItem `json:"items"`
}

const ledgerSchemaVersion = 3

// LedgerCommitError reports an authoritative ledger transition that could
// not be durably committed. Callers must stop dependent work and retain any
// recovery evidence such as the item worktree.
type LedgerCommitError struct {
	Operation string
	Err       error
}

// Error implements error.
func (e *LedgerCommitError) Error() string {
	return fmt.Sprintf("commit ledger operation %s: %v", e.Operation, e.Err)
}

// Unwrap returns the underlying persistence error.
func (e *LedgerCommitError) Unwrap() error { return e.Err }

// InvalidLedgerStateError reports a schema version or state combination
// that cannot be interpreted safely. The orchestrator must fail closed
// before invoking external tools.
type InvalidLedgerStateError struct {
	Version int
	Slug    string
	Reason  string
}

// Error implements error.
func (e *InvalidLedgerStateError) Error() string {
	location := "ledger"
	if e.Slug != "" {
		location = fmt.Sprintf("ledger item %q", e.Slug)
	}
	return fmt.Sprintf("invalid %s state (schema version %d): %s", location, e.Version, e.Reason)
}

// ReconciliationError reports an identity or active-revision conflict that
// cannot be resolved without guessing. Blocked item state may accompany the
// error and must be persisted before orchestration stops.
type ReconciliationError struct {
	Reason string
}

// Error implements error.
func (e *ReconciliationError) Error() string {
	return "autodev backlog reconciliation failed: " + e.Reason
}

// LoadLedger reads the ledger at path, returning an empty ledger when the
// file does not exist yet. clock stamps subsequent mutations.
func LoadLedger(path string, clock Clock) (*Ledger, error) {
	if clock == nil {
		clock = SystemClock{}
	}
	led := &Ledger{path: path, clock: clock, persistence: defaultLedgerPersistenceOps()}

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return led, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read ledger: %w", err)
	}
	var file ledgerFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("parse ledger: %w", err)
	}
	switch file.Version {
	case 0:
		if err := migrateLegacyLedger(file.Items); err != nil {
			return nil, err
		}
		initializeLegacyIdentities(file.Items)
		if err := validateLedgerItems(file.Items, ledgerSchemaVersion); err != nil {
			return nil, err
		}
	case 1:
		if err := validateLedgerItems(file.Items, file.Version); err != nil {
			return nil, err
		}
		initializeLegacyIdentities(file.Items)
		if err := validateLedgerItems(file.Items, ledgerSchemaVersion); err != nil {
			return nil, err
		}
	case 2:
		if err := validateLedgerItems(file.Items, file.Version); err != nil {
			return nil, err
		}
		if err := validateLedgerItems(file.Items, ledgerSchemaVersion); err != nil {
			return nil, err
		}
	case ledgerSchemaVersion:
		if err := validateLedgerItems(file.Items, file.Version); err != nil {
			return nil, err
		}
	default:
		return nil, &InvalidLedgerStateError{
			Version: file.Version,
			Reason:  fmt.Sprintf("unsupported schema version; current version is %d", ledgerSchemaVersion),
		}
	}
	led.items = file.Items
	return led, nil
}

func initializeLegacyIdentities(items []*LedgerItem) {
	for _, item := range items {
		item.ItemID = itemIDFromSeed("legacy", item.Slug+"\x00"+item.Title)
		item.RequirementBytes, item.RequirementHash = requirementRevisionIdentity(item.Title, item.Description)
		item.RevisionFrozen = item.Status != StatusPending
		item.LegacyBindingPending = true
		switch item.Status {
		case StatusPending:
			item.SourceState = SourceStateOrphaned
		case StatusInProgress:
			item.SourceState = SourceStateBlocked
		case StatusDone:
			item.SourceState = SourceStateHistorical
		}
	}
}

func migrateLegacyLedger(items []*LedgerItem) error {
	for _, item := range items {
		if item == nil {
			return invalidLedgerItem(0, nil, "item is null")
		}
		if item.StageState != "" {
			return invalidLedgerItem(0, item, "versionless item unexpectedly contains stage_state")
		}
		switch item.Status {
		case StatusPending:
			if item.Stage != StageNone {
				return invalidLedgerItem(0, item, "pending item has a recorded stage")
			}
			item.StageState = StageStatePending
		case StatusInProgress:
			if item.Stage == StageNone {
				item.StageState = StageStatePending
				continue
			}
			if !isExecutableStage(item.Stage) {
				return invalidLedgerItem(0, item, fmt.Sprintf("unknown in-progress stage %q", item.Stage))
			}
			item.StageState = StageStateRunning
		case StatusDone:
			if item.Stage == StageNone {
				item.Stage = StageDone
			}
			if item.Stage != StageDone {
				return invalidLedgerItem(0, item, fmt.Sprintf("done item has stage %q", item.Stage))
			}
			item.StageState = StageStateVerified
		default:
			return invalidLedgerItem(0, item, fmt.Sprintf("unknown status %q", item.Status))
		}
	}
	return validateLedgerItems(items, 0)
}

func validateLedgerItems(items []*LedgerItem, version int) error {
	itemIDs := make(map[ItemID]bool, len(items))
	sourceIDs := make(map[string]bool, len(items))
	for _, item := range items {
		if item == nil {
			return invalidLedgerItem(version, nil, "item is null")
		}
		if err := validateLedgerPathComponent("slug", item.Slug); err != nil {
			return invalidLedgerItem(version, item, err.Error())
		}
		if item.Branch != "" {
			if err := validateLedgerBranch(item.Branch); err != nil {
				return invalidLedgerItem(version, item, err.Error())
			}
		}
		if item.FeatureDir != "" {
			if err := validateFeatureDir(item.FeatureDir); err != nil {
				return invalidLedgerItem(version, item, err.Error())
			}
		}
		if version >= 2 {
			if item.ItemID == "" {
				return invalidLedgerItem(version, item, "item_id is required")
			}
			if itemIDs[item.ItemID] {
				return invalidLedgerItem(version, item, fmt.Sprintf("duplicate item_id %q", item.ItemID))
			}
			itemIDs[item.ItemID] = true
			if item.SourceID != "" {
				if strings.TrimSpace(item.SourceID) != item.SourceID {
					return invalidLedgerItem(version, item, "source_id is not normalized")
				}
				if sourceIDs[item.SourceID] {
					return invalidLedgerItem(version, item, fmt.Sprintf("duplicate source_id %q", item.SourceID))
				}
				sourceIDs[item.SourceID] = true
			}
			if item.LegacyBindingPending && item.SourceID != "" {
				return invalidLedgerItem(version, item, "legacy binding cannot already have a source_id")
			}
			if item.LegacyBindingPending {
				expected := SourceStateHistorical
				if item.Status == StatusPending {
					expected = SourceStateOrphaned
				} else if item.Status == StatusInProgress {
					expected = SourceStateBlocked
				}
				if item.SourceState != expected {
					return invalidLedgerItem(version, item, fmt.Sprintf("pending legacy binding requires source state %q", expected))
				}
			}
			seenEvents := make(map[string]bool, len(item.Outbox))
			for _, event := range item.Outbox {
				if event.EventID == "" || event.ItemID != item.ItemID || event.Kind != RemoteEventIssue || event.Number <= 0 {
					return invalidLedgerItem(version, item, "outbox event has invalid issue identity")
				}
				if event.EventID != issueEventID(event.ItemID, event.Number) {
					return invalidLedgerItem(version, item, "outbox event_id is not stable for its issue identity")
				}
				if seenEvents[event.EventID] {
					return invalidLedgerItem(version, item, fmt.Sprintf("duplicate outbox event_id %q", event.EventID))
				}
				seenEvents[event.EventID] = true
			}
			if err := validateCoreAttemptHistory(item); err != nil {
				return invalidLedgerItem(version, item, err.Error())
			}
			bytes, hash := requirementRevisionIdentity(item.Title, item.Description)
			if item.RequirementBytes != bytes || item.RequirementHash != hash {
				return invalidLedgerItem(version, item, "requirement byte length or hash does not match the persisted description")
			}
		}
		switch item.Status {
		case StatusPending:
			if item.Stage != StageNone || item.StageState != StageStatePending {
				return invalidLedgerItem(version, item, "pending requires an empty stage and pending stage state")
			}
			if version >= 2 && item.RevisionFrozen {
				return invalidLedgerItem(version, item, "pending requirement revision cannot be frozen")
			}
			if version >= 2 && item.SourceState != SourceStateCurrent && item.SourceState != SourceStateOrphaned {
				return invalidLedgerItem(version, item, "pending source state requires current or orphaned")
			}
		case StatusInProgress:
			if item.Stage == StageNone {
				if item.StageState != StageStatePending {
					return invalidLedgerItem(version, item, "in-progress without a stage requires pending stage state")
				}
			} else {
				if !isExecutableStage(item.Stage) {
					return invalidLedgerItem(version, item, fmt.Sprintf("unknown in-progress stage %q", item.Stage))
				}
				if item.StageState != StageStateRunning && item.StageState != StageStateVerified {
					return invalidLedgerItem(version, item, "in-progress stage requires running or verified stage state")
				}
				if item.Stage == StageIssue && item.StageState == StageStateVerified && item.Issue <= 0 {
					return invalidLedgerItem(version, item, "verified issue stage requires a positive issue binding")
				}
				if item.Stage == StagePR && item.StageState == StageStateVerified && item.PR <= 0 {
					return invalidLedgerItem(version, item, "verified PR stage requires a positive PR binding")
				}
			}
			if version >= 2 && !item.RevisionFrozen {
				return invalidLedgerItem(version, item, "in-progress requirement revision must be frozen")
			}
			if version >= 2 && item.SourceState != SourceStateCurrent && item.SourceState != SourceStateBlocked {
				return invalidLedgerItem(version, item, "in-progress source state requires current or blocked")
			}
		case StatusDone:
			if item.Stage != StageDone || item.StageState != StageStateVerified {
				return invalidLedgerItem(version, item, "done requires the done stage in verified state")
			}
			if version >= 2 && !item.RevisionFrozen {
				return invalidLedgerItem(version, item, "done requirement revision must be frozen")
			}
			if version >= 2 && item.SourceState != SourceStateCurrent && item.SourceState != SourceStateHistorical {
				return invalidLedgerItem(version, item, "done source state requires current or historical")
			}
		default:
			return invalidLedgerItem(version, item, fmt.Sprintf("unknown status %q", item.Status))
		}
	}
	return nil
}

func validateLedgerPathComponent(field, value string) error {
	if value == "" {
		return fmt.Errorf("%s is empty", field)
	}
	if strings.TrimSpace(value) != value {
		return fmt.Errorf("%s %q is not normalized", field, value)
	}
	if strings.Contains(value, "/") || strings.Contains(value, `\`) || filepath.IsAbs(value) {
		return fmt.Errorf("%s %q must be a single relative path component", field, value)
	}
	if value == "." || value == ".." || filepath.Clean(value) != value {
		return fmt.Errorf("%s %q is not a normalized path component", field, value)
	}
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("%s %q contains a control character", field, value)
		}
	}
	return nil
}

func validateLedgerBranch(branch string) error {
	if strings.TrimSpace(branch) != branch {
		return fmt.Errorf("branch %q is not normalized", branch)
	}
	if strings.Contains(branch, `\`) || path.IsAbs(branch) {
		return fmt.Errorf("branch %q is not a normalized relative ref", branch)
	}
	if path.Clean(branch) != branch {
		return fmt.Errorf("branch %q is not a normalized relative ref", branch)
	}
	for _, part := range strings.Split(branch, "/") {
		if part == "" || part == "." || part == ".." {
			return fmt.Errorf("branch %q contains a malformed path segment", branch)
		}
	}
	for _, r := range branch {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("branch %q contains a control character", branch)
		}
	}
	if strings.HasPrefix(branch, "auto/") {
		suffix := strings.TrimPrefix(branch, "auto/")
		if err := validateLedgerPathComponent("branch suffix", suffix); err != nil {
			return err
		}
	}
	return nil
}

func invalidLedgerItem(version int, item *LedgerItem, reason string) error {
	slug := ""
	if item != nil {
		slug = item.Slug
	}
	return &InvalidLedgerStateError{Version: version, Slug: slug, Reason: reason}
}

func isExecutableStage(stage PipelineStage) bool {
	switch stage {
	case StageMaterializeRequirements, StageGenerateSpec, StageSpecToPlan,
		StagePlanToTasks, StageImplementTasks, StagePublish, StageStageChanges,
		StageCommitStaged, StagePush, StageIssue, StagePR:
		return true
	default:
		return false
	}
}

func pipelineStage(name string) (PipelineStage, bool) {
	stage := PipelineStage(name)
	return stage, isExecutableStage(stage)
}

func itemIDFromSeed(namespace, value string) ItemID {
	sum := sha256.Sum256([]byte("vulpine-autodev-item\x00" + namespace + "\x00" + value))
	return ItemID(fmt.Sprintf("item-%x", sum[:16]))
}

func requirementIdentity(description string) (int, string) {
	sum := sha256.Sum256([]byte(description))
	return len([]byte(description)), fmt.Sprintf("sha256:%x", sum)
}

func authoritativeRequirement(title, description string) string {
	if description != "" {
		return description
	}
	return title
}

func requirementRevisionIdentity(title, description string) (int, string) {
	return requirementIdentity(authoritativeRequirement(title, description))
}

// Seed reconciles normalized backlog items against immutable ledger
// identities. It never guesses through duplicate or rename ambiguity.
// Blocked/orphaned state is retained in memory so callers can durably save it
// before returning a ReconciliationError.
func (l *Ledger) Seed(items []Item) error {
	normalized := append([]Item(nil), items...)
	if err := validateSourceItems(normalized); err != nil {
		return err
	}

	candidate := cloneLedgerItems(l.items)
	bySource := make(map[string][]*LedgerItem, len(candidate))
	byTitleWithoutSource := make(map[string][]*LedgerItem, len(candidate))
	takenSlugs := make(map[string]bool, len(candidate))
	for _, item := range candidate {
		takenSlugs[item.Slug] = true
		if item.SourceID != "" {
			bySource[item.SourceID] = append(bySource[item.SourceID], item)
		} else {
			byTitleWithoutSource[item.Title] = append(byTitleWithoutSource[item.Title], item)
		}
	}

	type sourceMatch struct {
		source Item
		order  int
		item   *LedgerItem
	}
	matches := make([]sourceMatch, len(normalized))
	matchedItems := make(map[*LedgerItem]bool, len(candidate))
	for i, source := range normalized {
		matches[i] = sourceMatch{source: source, order: i}
		var choices []*LedgerItem
		if source.SourceID != "" {
			choices = unmatchedLedgerItems(bySource[source.SourceID], matchedItems)
		}
		if len(choices) == 0 {
			choices = unmatchedLedgerItems(byTitleWithoutSource[source.Title], matchedItems)
		}
		if len(choices) > 1 {
			return &ReconciliationError{Reason: fmt.Sprintf("source item %q matches multiple ledger records; add unique **ID** values", source.Title)}
		}
		if len(choices) == 1 {
			matches[i].item = choices[0]
			matchedItems[choices[0]] = true
		}
	}

	for _, match := range matches {
		if match.item != nil {
			continue
		}
		for _, existing := range candidate {
			if matchedItems[existing] {
				continue
			}
			if existing.SourceID == "" || existing.Title == match.source.Title {
				return &ReconciliationError{Reason: fmt.Sprintf(
					"cannot distinguish new item %q from rename or replacement of ledger item %q; add or restore a stable **ID**",
					match.source.Title, existing.Title)}
			}
		}
	}

	var blockedErr error
	for _, match := range matches {
		if match.item == nil {
			continue
		}
		if err := reconcileMatchedItem(match.item, match.source, match.order, l.clock.Now()); err != nil && blockedErr == nil {
			blockedErr = err
		}
	}
	for _, existing := range candidate {
		if matchedItems[existing] {
			continue
		}
		existing.UpdatedAt = l.clock.Now()
		switch existing.Status {
		case StatusPending:
			existing.SourceState = SourceStateOrphaned
		case StatusInProgress:
			existing.SourceState = SourceStateBlocked
			if blockedErr == nil {
				blockedErr = &ReconciliationError{Reason: fmt.Sprintf("in-progress item %q is missing from the current backlog", existing.Title)}
			}
		case StatusDone:
			existing.SourceState = SourceStateHistorical
		}
	}
	for _, match := range matches {
		if match.item != nil {
			continue
		}
		itemID := itemIDFromSeed("title", match.source.Title)
		if match.source.SourceID != "" {
			itemID = itemIDFromSeed("source", match.source.SourceID)
		}
		slug := Slug(match.source.Title, takenSlugs)
		takenSlugs[slug] = true
		bytes, hash := requirementRevisionIdentity(match.source.Title, match.source.Description)
		candidate = append(candidate, &LedgerItem{
			ItemID:           itemID,
			SourceID:         match.source.SourceID,
			Slug:             slug,
			Title:            match.source.Title,
			Description:      match.source.Description,
			RequirementBytes: bytes,
			RequirementHash:  hash,
			SourceState:      SourceStateCurrent,
			SourceOrder:      match.order,
			Priority:         match.source.Priority,
			Status:           StatusPending,
			StageState:       StageStatePending,
			UpdatedAt:        l.clock.Now(),
		})
	}
	l.items = candidate
	return blockedErr
}

func validateSourceItems(items []Item) error {
	sourceIDs := make(map[string]bool, len(items))
	titlesWithoutSource := make(map[string]bool, len(items))
	for i := range items {
		items[i].SourceID = strings.TrimSpace(items[i].SourceID)
		if items[i].SourceID != "" {
			if sourceIDs[items[i].SourceID] {
				return &ReconciliationError{Reason: fmt.Sprintf("duplicate backlog ID %q", items[i].SourceID)}
			}
			sourceIDs[items[i].SourceID] = true
			continue
		}
		if titlesWithoutSource[items[i].Title] {
			return &ReconciliationError{Reason: fmt.Sprintf("duplicate backlog title %q requires explicit unique **ID** values", items[i].Title)}
		}
		titlesWithoutSource[items[i].Title] = true
	}
	return nil
}

func unmatchedLedgerItems(items []*LedgerItem, matched map[*LedgerItem]bool) []*LedgerItem {
	var out []*LedgerItem
	for _, item := range items {
		if !matched[item] {
			out = append(out, item)
		}
	}
	return out
}

func reconcileMatchedItem(item *LedgerItem, source Item, order int, now time.Time) error {
	item.SourceOrder = order
	item.UpdatedAt = now
	if item.LegacyBindingPending {
		item.SourceID = source.SourceID
		item.Title = source.Title
		item.Description = source.Description
		item.RequirementBytes, item.RequirementHash = requirementRevisionIdentity(source.Title, source.Description)
		item.Priority = source.Priority
		item.RevisionFrozen = item.Status != StatusPending
		item.LegacyBindingPending = false
		item.SourceState = SourceStateCurrent
		return nil
	}
	if item.Status == StatusInProgress && (item.Title != source.Title || item.Description != source.Description) {
		item.SourceState = SourceStateBlocked
		return &ReconciliationError{Reason: fmt.Sprintf("in-progress item %q changed in the backlog; resolve the frozen revision explicitly", item.Title)}
	}
	if item.SourceID == "" {
		item.SourceID = source.SourceID
	}
	item.SourceState = SourceStateCurrent
	if item.Status != StatusPending {
		return nil
	}
	item.Title = source.Title
	item.Description = source.Description
	item.RequirementBytes, item.RequirementHash = requirementRevisionIdentity(source.Title, source.Description)
	item.Priority = source.Priority
	return nil
}

// Pending returns items whose authoritative status is pending, ordered by
// priority high → low with ties broken by seed (document) order (REQ-002).
func (l *Ledger) Pending() []LedgerItem {
	return l.selectByStatus(StatusPending)
}

// InProgress returns in-progress items in priority order; the orchestrator
// resumes these before starting new pending work (REQ-022).
func (l *Ledger) InProgress() []LedgerItem {
	return l.selectByStatus(StatusInProgress)
}

func (l *Ledger) selectByStatus(status Status) []LedgerItem {
	type indexed struct {
		item  LedgerItem
		order int
	}
	var picked []indexed
	for i, it := range l.items {
		if it.Status == status && it.SourceState == SourceStateCurrent {
			picked = append(picked, indexed{item: cloneLedgerItem(*it), order: i})
		}
	}
	sort.SliceStable(picked, func(a, b int) bool {
		ra, rb := picked[a].item.Priority.Rank(), picked[b].item.Priority.Rank()
		if ra != rb {
			return ra < rb
		}
		if picked[a].item.SourceOrder != picked[b].item.SourceOrder {
			return picked[a].item.SourceOrder < picked[b].item.SourceOrder
		}
		return picked[a].order < picked[b].order
	})
	out := make([]LedgerItem, 0, len(picked))
	for _, p := range picked {
		out = append(out, p.item)
	}
	return out
}

// Mark applies an in-memory workflow mutation and stamps UpdatedAt. Source
// identity and requirement fields remain owned by reconciliation. Unknown
// slugs are a no-op.
func (l *Ledger) Mark(slug string, mut func(*LedgerItem)) error {
	for _, it := range l.items {
		if it.Slug == slug {
			before := cloneLedgerItem(*it)
			beforeStatus := it.Status
			mut(it)
			freezeRequirementTransition(it, beforeStatus)
			if err := validateWorkflowMutation(before, *it); err != nil {
				*it = before
				return err
			}
			it.UpdatedAt = l.clock.Now()
			return nil
		}
	}
	return nil
}

// Commit applies one item mutation to a candidate snapshot and makes it
// authoritative only after that snapshot has been durably persisted.
func (l *Ledger) Commit(slug string, mut func(*LedgerItem)) error {
	candidate := cloneLedgerItems(l.items)
	for _, it := range candidate {
		if it.Slug != slug {
			continue
		}
		before := cloneLedgerItem(*it)
		beforeStatus := before.Status
		mut(it)
		freezeRequirementTransition(it, beforeStatus)
		if err := validateWorkflowMutation(before, *it); err != nil {
			return err
		}
		it.UpdatedAt = l.clock.Now()
		committed, err := l.persistItems(candidate)
		if committed {
			l.items = candidate
		}
		return err
	}
	return fmt.Errorf("ledger item %q not found", slug)
}

func validateWorkflowMutation(before, after LedgerItem) error {
	if before.ItemID != after.ItemID || before.SourceID != after.SourceID || before.Slug != after.Slug {
		return invalidLedgerItem(ledgerSchemaVersion, &after, "workflow mutation cannot change item or source identity")
	}
	if before.Title != after.Title || before.Description != after.Description ||
		before.RequirementBytes != after.RequirementBytes || before.RequirementHash != after.RequirementHash ||
		before.Priority != after.Priority || before.SourceState != after.SourceState ||
		before.SourceOrder != after.SourceOrder || before.LegacyBindingPending != after.LegacyBindingPending {
		return invalidLedgerItem(ledgerSchemaVersion, &after, "workflow mutation cannot change source-owned requirement fields")
	}
	expectedFrozen := before.RevisionFrozen || (before.Status == StatusPending && after.Status != StatusPending)
	if after.RevisionFrozen != expectedFrozen {
		return invalidLedgerItem(ledgerSchemaVersion, &after, "workflow mutation cannot alter requirement freeze state")
	}
	if before.Issue > 0 && after.Issue != before.Issue {
		return invalidLedgerItem(ledgerSchemaVersion, &after, "workflow mutation cannot change a recorded issue binding")
	}
	if len(after.Outbox) < len(before.Outbox) {
		return invalidLedgerItem(ledgerSchemaVersion, &after, "workflow mutation cannot remove outbox events")
	}
	for i, event := range before.Outbox {
		changedIdentity := event.EventID != after.Outbox[i].EventID || event.ItemID != after.Outbox[i].ItemID ||
			event.Kind != after.Outbox[i].Kind || event.Number != after.Outbox[i].Number
		if changedIdentity || (event.Delivered && !after.Outbox[i].Delivered) {
			return invalidLedgerItem(ledgerSchemaVersion, &after, "workflow mutation cannot rewrite outbox event history")
		}
	}
	if len(after.Outbox) > len(before.Outbox) {
		if len(after.Outbox) != len(before.Outbox)+1 || !(before.Issue == 0 && after.Issue > 0) {
			return invalidLedgerItem(ledgerSchemaVersion, &after, "exactly one outbox issue event may be appended with its issue binding")
		}
	}
	if err := validateCoreAttemptMutation(before, after); err != nil {
		return invalidLedgerItem(ledgerSchemaVersion, &after, err.Error())
	}
	if before.Issue == 0 && after.Issue > 0 && after.Stage == StageIssue && after.StageState == StageStateVerified {
		want := issueEventID(after.ItemID, after.Issue)
		found := false
		for _, event := range after.Outbox {
			found = found || (event.EventID == want && event.ItemID == after.ItemID &&
				event.Kind == RemoteEventIssue && event.Number == after.Issue && !event.Delivered)
		}
		if !found {
			return invalidLedgerItem(ledgerSchemaVersion, &after, "issue binding requires its pending outbox event in the same mutation")
		}
	}
	return nil
}

func validateCoreAttemptHistory(item *LedgerItem) error {
	seen := make(map[string]bool, len(item.CoreAttempts))
	lastOrdinal := 0
	for _, attempt := range item.CoreAttempts {
		if attempt.AttemptID == "" || attempt.CorrelationID == "" || attempt.Ordinal <= lastOrdinal {
			return errors.New("core attempt history has invalid identity or non-increasing ordinal")
		}
		if seen[attempt.AttemptID] || attempt.CorrelationID != attempt.AttemptID {
			return errors.New("core attempt history has duplicate or inconsistent correlation identity")
		}
		if !isExecutableStage(attempt.Stage) {
			return fmt.Errorf("core attempt has unknown stage %q", attempt.Stage)
		}
		wantID := fmt.Sprintf("core:%s:%s:%d", item.ItemID, attempt.Stage, attempt.Ordinal)
		if attempt.AttemptID != wantID {
			return errors.New("core attempt identity does not match item, stage, and ordinal")
		}
		switch attempt.State {
		case CoreAttemptRunning:
			if attempt.OutcomeStatus != "" || attempt.SessionID != "" || attempt.RunID != "" || attempt.RetryClass != "" || attempt.Cause != "" {
				return errors.New("running core attempt carries terminal evidence")
			}
		case CoreAttemptTerminal:
			if err := validateTerminalCoreAttemptRecord(attempt); err != nil {
				return err
			}
		default:
			return fmt.Errorf("core attempt has unknown state %q", attempt.State)
		}
		seen[attempt.AttemptID] = true
		lastOrdinal = attempt.Ordinal
	}
	return nil
}

func validateTerminalCoreAttemptRecord(attempt CoreAttemptRecord) error {
	switch attempt.OutcomeStatus {
	case CoreOutcomeSucceeded:
		if attempt.Cause != "" || attempt.RetryClass != CoreRetryNever {
			return errors.New("succeeded core attempt carries failure evidence")
		}
	case CoreOutcomeCancelled:
		if attempt.Cause == "" || attempt.RetryClass != CoreRetryNever {
			return errors.New("cancelled core attempt has invalid cause or retry class")
		}
	case CoreOutcomeStartFailed:
		if attempt.Cause == "" || attempt.SessionID != "" || attempt.RunID != "" {
			return errors.New("start-failed core attempt carries invalid run evidence")
		}
		if attempt.RetryClass != CoreRetryNever && attempt.RetryClass != CoreRetrySameRunner && attempt.RetryClass != CoreRetryFreshRunner {
			return errors.New("start-failed core attempt has unknown retry class")
		}
	case CoreOutcomeFailed, CoreOutcomeTurnExhausted:
		if attempt.Cause == "" {
			return errors.New("failed core attempt is missing its cause")
		}
		if attempt.RetryClass != CoreRetryNever && attempt.RetryClass != CoreRetrySameRunner && attempt.RetryClass != CoreRetryFreshRunner {
			return errors.New("failed core attempt has unknown retry class")
		}
	default:
		return fmt.Errorf("terminal core attempt has unknown outcome status %q", attempt.OutcomeStatus)
	}
	return nil
}

func validateCoreAttemptMutation(before, after LedgerItem) error {
	if len(after.CoreAttempts) < len(before.CoreAttempts) || len(after.CoreAttempts) > len(before.CoreAttempts)+1 {
		return errors.New("workflow mutation cannot remove or bulk-append core attempt history")
	}
	changed := 0
	for i := range before.CoreAttempts {
		if before.CoreAttempts[i] == after.CoreAttempts[i] {
			continue
		}
		changed++
		if before.CoreAttempts[i].State != CoreAttemptRunning || after.CoreAttempts[i].State != CoreAttemptTerminal ||
			before.CoreAttempts[i].AttemptID != after.CoreAttempts[i].AttemptID ||
			before.CoreAttempts[i].CorrelationID != after.CoreAttempts[i].CorrelationID ||
			before.CoreAttempts[i].Stage != after.CoreAttempts[i].Stage ||
			before.CoreAttempts[i].Ordinal != after.CoreAttempts[i].Ordinal {
			return errors.New("workflow mutation cannot rewrite core attempt identity or terminal history")
		}
	}
	if len(after.CoreAttempts) == len(before.CoreAttempts)+1 {
		if changed != 0 || after.CoreAttempts[len(before.CoreAttempts)].State != CoreAttemptRunning {
			return errors.New("workflow mutation may only append one running core attempt")
		}
	} else if changed > 1 {
		return errors.New("workflow mutation may terminate only one core attempt")
	}
	return nil
}

func updateCoreAttemptRecord(item *LedgerItem, record CoreAttemptRecord) error {
	for i := range item.CoreAttempts {
		existing := item.CoreAttempts[i]
		if existing.AttemptID != record.AttemptID {
			continue
		}
		if existing == record {
			return nil
		}
		if existing.State != CoreAttemptRunning || record.State != CoreAttemptTerminal ||
			existing.CorrelationID != record.CorrelationID || existing.Stage != record.Stage || existing.Ordinal != record.Ordinal {
			return errors.New("core attempt terminal outcome conflicts with durable history")
		}
		item.CoreAttempts[i] = record
		return nil
	}
	if record.State != CoreAttemptRunning {
		return errors.New("core attempt terminal outcome has no durable running intent")
	}
	item.CoreAttempts = append(item.CoreAttempts, record)
	return nil
}

func lastCoreAttemptOrdinal(item LedgerItem) int {
	if len(item.CoreAttempts) == 0 {
		return 0
	}
	return item.CoreAttempts[len(item.CoreAttempts)-1].Ordinal
}

func freezeRequirementTransition(item *LedgerItem, before Status) {
	if before == StatusPending && item.Status != StatusPending {
		item.RevisionFrozen = true
	}
}

func cloneLedgerItems(items []*LedgerItem) []*LedgerItem {
	cloned := make([]*LedgerItem, len(items))
	for i, item := range items {
		copy := cloneLedgerItem(*item)
		cloned[i] = &copy
	}
	return cloned
}

func cloneLedgerItem(item LedgerItem) LedgerItem {
	item.Outbox = append([]RemoteEventRecord(nil), item.Outbox...)
	item.CoreAttempts = append([]CoreAttemptRecord(nil), item.CoreAttempts...)
	return item
}

// Get returns a copy of the item identified by slug.
func (l *Ledger) Get(slug string) (LedgerItem, bool) {
	for _, it := range l.items {
		if it.Slug == slug {
			return cloneLedgerItem(*it), true
		}
	}
	return LedgerItem{}, false
}

// IsDone reports whether the item identified by slug is recorded done.
func (l *Ledger) IsDone(slug string) bool {
	it, ok := l.Get(slug)
	return ok && it.Status == StatusDone
}

// Save persists the ledger to its JSON file, creating parent directories
// as needed. The write is atomic (temp file + rename): the ledger is the
// authoritative resume source (REQ-021), so a crash mid-write must never
// leave a torn file behind.
func (l *Ledger) Save() error {
	_, err := l.persistItems(l.items)
	return err
}

func (l *Ledger) persistItems(items []*LedgerItem) (bool, error) {
	if err := validateLedgerItems(items, ledgerSchemaVersion); err != nil {
		return false, err
	}
	ops := l.persistence
	if ops.mkdirAll == nil {
		ops = defaultLedgerPersistenceOps()
	}
	if err := ops.mkdirAll(filepath.Dir(l.path), 0o755); err != nil {
		return false, fmt.Errorf("create ledger dir: %w", err)
	}
	data, err := ops.encode(ledgerFile{Version: ledgerSchemaVersion, Items: items})
	if err != nil {
		return false, fmt.Errorf("encode ledger: %w", err)
	}
	tmp, err := ops.createTemp(filepath.Dir(l.path), filepath.Base(l.path)+".tmp-*")
	if err != nil {
		return false, fmt.Errorf("create ledger temp file: %w", err)
	}
	tmpPath := tmp.Name()
	payload := append(data, '\n')
	if written, err := tmp.Write(payload); err != nil || written != len(payload) {
		if err == nil {
			err = io.ErrShortWrite
		}
		cleanupErr := errors.Join(tmp.Close(), ops.remove(tmpPath))
		return false, fmt.Errorf("write ledger: %w", errors.Join(err, cleanupErr))
	}
	if err := tmp.Sync(); err != nil {
		cleanupErr := errors.Join(tmp.Close(), ops.remove(tmpPath))
		return false, fmt.Errorf("flush ledger: %w", errors.Join(err, cleanupErr))
	}
	if err := tmp.Close(); err != nil {
		return false, fmt.Errorf("close ledger temp file: %w", errors.Join(err, ops.remove(tmpPath)))
	}
	if err := ops.rename(tmpPath, l.path); err != nil {
		return false, fmt.Errorf("commit ledger: %w", errors.Join(err, ops.remove(tmpPath)))
	}
	if !ops.syncDir {
		return true, nil
	}
	dir, err := ops.openDir(filepath.Dir(l.path))
	if err != nil {
		return true, fmt.Errorf("open ledger dir for flush: %w", err)
	}
	if err := dir.Sync(); err != nil {
		return true, fmt.Errorf("flush ledger dir: %w", errors.Join(err, dir.Close()))
	}
	if err := dir.Close(); err != nil {
		return true, fmt.Errorf("close ledger dir after flush: %w", err)
	}
	return true, nil
}
