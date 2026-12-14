package packageinstall

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
)

/* Manager serializes explicit-scope source preparation, publication and selection. */
type Manager struct {
	/* Stores owns the user/project scope authorities for management. */
	Stores *packageconfig.Stores
	/* Acquirer validates sources and requires the injected worker probe. */
	Acquirer Acquirer
	/* PrepareProbe binds host registration checks to the selections locked for this mutation. */
	PrepareProbe func([]packageconfig.Selection) (CandidateProbe, error)
	publish      func(*packageconfig.Transaction, *packageconfig.Stage, packageconfig.Record) (*os.Root, bool, error)
}

/* Change reports selection independently from optional managed-content cleanup. */
type Change struct {
	/* Record identifies the installed, updated or removed selection. */
	Record packageconfig.Record
	/* Scope is the explicitly selected availability scope. */
	Scope agent.Scope
	/* Selected means the new record crossed its atomic commit point. */
	Selected bool
	/* Removed means the selection removal crossed its atomic commit point. */
	Removed bool
	/* CleanupPending means an old generation or owned staging remains. */
	CleanupPending bool
}

/* Install rejects an existing same-scope package and selects a valid candidate. */
func (m *Manager) Install(ctx context.Context, scope agent.Scope, source agent.PackageSource) (Change, error) {
	return m.change(ctx, scope, "", "", source)
}

/* Update resnapshots local sources or reuses the saved Git commit by default. */
func (m *Manager) Update(ctx context.Context, scope agent.Scope, name, revision string) (Change, error) {
	if name == "" {
		return Change{}, fmt.Errorf("package name is required")
	}
	return m.change(ctx, scope, name, revision, agent.PackageSource{})
}

/* change keeps acquisition and atomic selection under one scope transaction. */
func (m *Manager) change(ctx context.Context, scope agent.Scope, name, revision string, source agent.PackageSource) (result Change, resultErr error) {
	result.Scope = scope
	if m.Stores == nil {
		return result, fmt.Errorf("package stores are required")
	}
	var previous packageconfig.Record
	acquirer := m.Acquirer
	var prepare func([]packageconfig.Selection) error
	if m.PrepareProbe != nil {
		prepare = func(selections []packageconfig.Selection) error {
			var err error
			acquirer.Probe, err = m.PrepareProbe(selections)
			return err
		}
	}
	committed, err := m.Stores.UpdateWithSelections(ctx, scope, prepare, func(tx *packageconfig.Transaction) (operationErr error) {
		if name != "" {
			var ok bool
			var err error
			previous, ok, err = tx.Record(name)
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("package %q is not installed in %s scope", name, scope)
			}
			source = previous.Source
			if revision != "" {
				if source.Kind != agent.SourceGit {
					return fmt.Errorf("a new revision applies only to a Git source")
				}
				source.RequestedRevision = revision
				source.ResolvedRevision = ""
			}
		}
		stage, err := tx.NewStage()
		if err != nil {
			return err
		}
		defer func() {
			var processErr interface{ CleanupIncomplete() bool }
			if errors.As(operationErr, &processErr) && processErr.CleanupIncomplete() {
				stage.Retain = true
				result.CleanupPending = true
			}
			if err := stage.Close(); err != nil {
				result.CleanupPending = true
				operationErr = errors.Join(operationErr, fmt.Errorf("owned staging cleanup: %w", err))
			}
		}()
		acquirer.excludedDirectories = append(append([]os.FileInfo(nil), acquirer.excludedDirectories...), stage.StorageIdentity)
		if source.Kind == agent.SourceLocal {
			peer, err := m.Stores.PeerStorageIdentity(scope)
			if err != nil {
				return err
			}
			if peer != nil {
				acquirer.excludedDirectories = append(acquirer.excludedDirectories, peer)
			}
		}
		/* Reject ineligible identities under the scope lock before running any candidate code. */
		acquirer.checkIdentity = func(candidate string) error {
			if name != "" {
				if candidate != name {
					return fmt.Errorf("candidate identity %q differs from installed package %q", candidate, name)
				}
				return nil
			}
			_, exists, err := tx.Record(candidate)
			if errors.Is(err, packageconfig.ErrUnverifiedProject) {
				return nil
			}
			if err != nil {
				return err
			}
			if exists {
				return fmt.Errorf("package %q is already installed in this scope; use update", candidate)
			}
			return nil
		}
		candidate, err := acquirer.Acquire(ctx, source, stage.Root)
		if err != nil {
			return err
		}
		result.Record = candidate.Record
		if err := candidate.Close(); err != nil {
			return err
		}
		publish := m.publish
		if publish == nil {
			publish = (*packageconfig.Transaction).Publish
		}
		root, _, err := publish(tx, stage, candidate.Record)
		if err != nil {
			return err
		}
		digest, digestErr := ContentDigest(ctx, root)
		closeErr := root.Close()
		if err := errors.Join(digestErr, closeErr); err != nil {
			return err
		}
		if digest != candidate.Record.Generation {
			return fmt.Errorf("published generation does not match validated candidate content")
		}
		return tx.Select(candidate.Record)
	})
	result.Selected = committed
	if committed && previous.Name != "" && previous.Generation != result.Record.Generation {
		busy, cleanupErr := m.Cleanup(ctx, scope, previous)
		result.CleanupPending = result.CleanupPending || busy || cleanupErr != nil
		if cleanupErr != nil {
			err = errors.Join(err, fmt.Errorf("selection committed; previous generation cleanup: %w", cleanupErr))
		}
	}
	return result, err
}

/* Remove commits selection removal before attempting unleased managed cleanup. */
func (m *Manager) Remove(ctx context.Context, scope agent.Scope, name string) (Change, error) {
	result := Change{Scope: scope}
	if m.Stores == nil {
		return result, fmt.Errorf("package stores are required")
	}
	verified := false
	committed, err := m.Stores.Update(ctx, scope, func(tx *packageconfig.Transaction) error {
		record, ok, err := tx.Record(name)
		verified = err == nil
		if err != nil && !errors.Is(err, packageconfig.ErrUnverifiedProject) {
			return err
		}
		if !ok {
			return fmt.Errorf("package %q is not installed in %s scope", name, scope)
		}
		result.Record = record
		return tx.Remove(name)
	})
	result.Removed = committed
	if committed && verified {
		busy, cleanupErr := m.Cleanup(ctx, scope, result.Record)
		result.CleanupPending = busy || cleanupErr != nil
		if cleanupErr != nil {
			err = errors.Join(err, fmt.Errorf("selection removed; managed generation cleanup: %w", cleanupErr))
		}
	}
	return result, err
}

/* Cleanup removes only a managed generation with no selection or active lease. */
func (m *Manager) Cleanup(ctx context.Context, scope agent.Scope, record packageconfig.Record) (bool, error) {
	if m.Stores == nil {
		return false, fmt.Errorf("package stores are required")
	}
	busy := false
	_, err := m.Stores.Update(ctx, scope, func(tx *packageconfig.Transaction) error {
		var err error
		busy, err = tx.RemoveGeneration(record.Name, record.Generation)
		return err
	})
	return busy, err
}
