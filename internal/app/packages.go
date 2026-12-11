package app

import "context"

/* PackageCommand contains explicit management intent independent of credentials or transport. */
type PackageCommand struct {
	/* Action selects install, list, update or remove. */
	Action string
	/* Name identifies update/removal; Scope explicitly selects project or user mutation. */
	Name, Scope string
	/* Path selects a local source; URL and Revision select a fixed Git source. */
	Path, URL, Revision string
}

/* PackageState distinguishes installed selection from one host's active generation. */
type PackageState struct {
	/* Name, Version and Scope identify the scope-specific selection. */
	Name, Version, Scope string
	/* SourceKind and source fields retain original source provenance. */
	SourceKind, Path, URL, RequestedRevision, ResolvedRevision string
	/* SelectedGeneration and ActiveGeneration have separate management and host authority. */
	SelectedGeneration, ActiveGeneration string
	/* Status and Reason describe pending, rejected, enabled or unavailable state. */
	Status, Reason string
	/* Shadowed means a project selection currently overrides this user record. */
	Shadowed bool
}

/* PackageResult preserves mutation commit and cleanup outcomes independently. */
type PackageResult struct {
	/* Message explains the action and next-start activation. */
	Message string
	/* Packages contains scope-specific selection or host status rows. */
	Packages []PackageState
	/* Selected and Removed report committed configuration changes. */
	Selected, Removed bool
	/* CleanupPending reports retained owned content without claiming full cleanup. */
	CleanupPending bool
}

/* PackageManager is the application-owned credential-independent management port. */
type PackageManager interface {
	/* ExecutePackage validates and executes one explicit management action. */
	ExecutePackage(context.Context, PackageCommand) (PackageResult, error)
}
