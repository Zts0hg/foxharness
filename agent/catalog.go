package agent

import "encoding/json"

/*
Catalog is an owned snapshot of this host's startup activation, not another
process's live state or a later management selection. It remains fixed for the
host, except execution unavailability diagnostics for failed workers.
*/
type Catalog struct {
	/* Packages includes enabled/rejected startup selections and their reasons. */
	Packages []PackageInfo `json:"packages"`
	/* Entries lists enabled public entries with their argument contract. */
	Entries []EntryInfo `json:"entries"`
	/* Tools advertises the exact registered execution names callers may select. */
	Tools []ToolDefinition `json:"tools"`
}

/* Scope identifies package availability, not installation for other users. */
type Scope string

const (
	/* ScopeProject makes a selection available to the selected project. */
	ScopeProject Scope = "project"
	/* ScopeUser makes a selection available to the current operating-system user. */
	ScopeUser Scope = "user"
)

/* SourceKind identifies a supported independently maintained package source. */
type SourceKind string

const (
	/* SourceLocal identifies a developer-owned original directory. */
	SourceLocal SourceKind = "local"
	/* SourceGit identifies a Git source pinned to a resolved commit. */
	SourceGit SourceKind = "git"
)

/*
PackageSource retains original source identity without transferring ownership.
Source URLs/diagnostics supplied by hosts must not disclose credentials.
*/
type PackageSource struct {
	/* Kind distinguishes local and fixed Git acquisition. */
	Kind SourceKind `json:"kind"`
	/* Path is the original local source directory when applicable. */
	Path string `json:"path,omitempty"`
	/* URL identifies the fixed Git source without embedded credentials. */
	URL string `json:"url,omitempty"`
	/* RequestedRevision is the explicitly requested Git revision. */
	RequestedRevision string `json:"requestedRevision,omitempty"`
	/* ResolvedRevision is the stored full Git commit identity. */
	ResolvedRevision string `json:"resolvedRevision,omitempty"`
}

/* PackageStatus describes activation in the owning host's fixed catalog. */
type PackageStatus string

const (
	/* PackageEnabled marks a package initialized and enabled at startup. */
	PackageEnabled PackageStatus = "enabled"
	/* PackageRejected marks a startup selection refused with a reason. */
	PackageRejected PackageStatus = "rejected"
	/* PackageUnavailable marks an enabled worker that can no longer execute. */
	PackageUnavailable PackageStatus = "unavailable"
)

/* PackageInfo describes one startup selection and its managed generation. */
type PackageInfo struct {
	/* Name is the package identity. */
	Name string `json:"name"`
	/* Version is the package release version, independent of host API version. */
	Version string `json:"version"`
	/* Scope is the effective availability scope selected before validation. */
	Scope Scope `json:"scope"`
	/* Source retains original source/revision identity. */
	Source PackageSource `json:"source"`
	/* Generation identifies the fixed managed content selected for this host. */
	Generation string `json:"generation"`
	/* Status describes enabled/rejected/unavailable execution state. */
	Status PackageStatus `json:"status"`
	/* Failure explains rejection or execution unavailability when present. */
	Failure *Failure `json:"failure,omitempty"`
}

/* EntryKind selects the reviewed skill or worker invocation contract. */
type EntryKind string

const (
	/* EntrySkill executes an existing skill with structured string arguments. */
	EntrySkill EntryKind = "skill"
	/* EntryWorker invokes a declared worker workflow with object arguments. */
	EntryWorker EntryKind = "worker"
)

/* EntryInfo describes an explicitly published package entry, not every resource. */
type EntryInfo struct {
	/* ID is the stable package:entry identity. */
	ID string `json:"id"`
	/* Package is the owning package identity. */
	Package string `json:"package"`
	/* Name is the declared entry name within its package. */
	Name string `json:"name"`
	/* Kind distinguishes skill-backed and worker-backed invocation. */
	Kind EntryKind `json:"kind"`
	/* Description is the available presentation description. */
	Description string `json:"description,omitempty"`
	/* ArgumentsSchema describes the supported JSON argument contract. Skill entries use a string array; worker entries use the declared object schema. */
	ArgumentsSchema json.RawMessage `json:"argumentsSchema"`
}
