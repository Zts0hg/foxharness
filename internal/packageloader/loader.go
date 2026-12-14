package packageloader

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/extension"
	"github.com/Zts0hg/foxharness/internal/extensionproc"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
	"github.com/Zts0hg/foxharness/internal/slash"
)

/* Config supplies host-owned reserved namespaces and invocation callbacks. */
type Config struct {
	/* HostVersion defaults to the current public interface version. */
	HostVersion string
	/* WorkDir is host context passed to workers independently of resource paths. */
	WorkDir string
	/* ReservedCommands includes built-ins and effective legacy names and aliases. */
	ReservedCommands []string
	/* ReservedTools contains existing execution names that cannot be replaced. */
	ReservedTools []string
	/* Callbacks routes bound workflow stages to the originating session. */
	Callbacks extension.HostCallbacks
}

/* Entry retains immutable startup resources for the shared execution adapter. */
type Entry struct {
	/* Info is the published entry description. */
	Info agent.EntryInfo
	/* Options contains manifest defaults, without enlarging caller authority. */
	Options *agent.RunOptions
	/* Instructions is the optional snapshotted instruction text. */
	Instructions string
	/* Skill is the parsed skill for a skill-backed entry. */
	Skill *slash.Command
	/* SkillBytes preserves original frontmatter presence for structured execution. */
	SkillBytes []byte
	/* Schema is the immutable argument validator. */
	Schema *packageconfig.CompiledSchema
	/* Worker is the host-owned process for executable entries. */
	Worker *extensionproc.Worker
}

/* loadedPackage holds one selection until complete validation permits activation. */
type loadedPackage struct {
	info     agent.PackageInfo
	manifest packageconfig.Manifest
	entries  []Entry
	skills   []*slash.Command
	worker   *extensionproc.Worker
	retained bool
}

/* Owner owns resources and processes for one fixed startup selection. */
type Owner struct {
	mu         sync.Mutex
	references int
	closing    bool
	snapshot   *packageconfig.Snapshot
	packages   []*loadedPackage
	closeOnce  sync.Once
	closeErr   error
}

/* Load validates whole selections before publishing any executable capability. */
func Load(ctx context.Context, stores *packageconfig.Stores, config Config) (*Owner, error) {
	if stores == nil {
		return nil, fmt.Errorf("package stores are required")
	}
	snapshot, err := stores.StartupSnapshot(ctx)
	if err != nil {
		return nil, err
	}
	packages, failures := prepareSelections(ctx, snapshot.Selections, config)
	owner := &Owner{snapshot: snapshot, packages: packages}
	for index, item := range packages {
		if err := failures[index]; err != nil {
			owner.reject(item, err)
		}
	}
	for index, item := range packages {
		if item.info.Status != agent.PackageEnabled || item.manifest.Worker == nil {
			continue
		}
		workerConfig, err := workerConfig(snapshot.Selections[index].Root, item.manifest, item.info.Generation, config, false)
		if err == nil {
			item.worker, err = extensionproc.Start(ctx, workerConfig, config.Callbacks)
		}
		if err != nil {
			owner.reject(item, err)
			continue
		}
		for i := range item.entries {
			if item.entries[i].Info.Kind == agent.EntryWorker {
				item.entries[i].Worker = item.worker
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, errors.Join(err, owner.Close())
	}
	return owner, nil
}

/*
prepareSelections keeps the snapshot's order for both startup and management.
Each record has its own validation result, but only valid, effective records
participate in registration conflicts. Shadowed user records remain listable.
*/
func prepareSelections(ctx context.Context, selections []packageconfig.Selection, config Config) ([]*loadedPackage, []error) {
	packages := make([]*loadedPackage, len(selections))
	failures := make([]error, len(selections))
	var effective []*loadedPackage
	for index, selection := range selections {
		record := selection.Record
		item := &loadedPackage{info: agent.PackageInfo{Name: record.Name, Version: record.Version, Scope: selection.Scope, Source: record.Source, Generation: record.Generation, Status: agent.PackageEnabled}}
		packages[index] = item
		failures[index] = prepare(ctx, item, selection, config)
		if failures[index] == nil && !selection.Shadowed {
			effective = append(effective, item)
		}
	}
	conflicts := registrationConflicts(effective, config)
	for index, item := range packages {
		if err := conflicts[item]; err != nil {
			failures[index] = err
		}
	}
	return packages, failures
}

/* prepare verifies generation identity and captures all non-executable resources. */
func prepare(ctx context.Context, item *loadedPackage, selection packageconfig.Selection, config Config) error {
	if selection.Err != nil {
		return selection.Err
	}
	if selection.Root == nil {
		return fmt.Errorf("selected generation is unavailable")
	}
	manifest, err := packageconfig.ReadManifest(selection.Root, config.HostVersion)
	if err != nil {
		return err
	}
	if manifest.Name != selection.Record.Name || manifest.Version != selection.Record.Version {
		return fmt.Errorf("manifest identity/version differs from selected record")
	}
	digest, err := packageconfig.ContentDigest(ctx, selection.Root)
	if err != nil {
		return err
	}
	if digest != selection.Record.Generation {
		return fmt.Errorf("managed generation content differs from its selected digest")
	}
	item.manifest = manifest
	return item.loadResources(selection.Root)
}

/* reject retains cleanup failures but releases successfully discharged leases. */
func (o *Owner) reject(item *loadedPackage, cause error) {
	var incomplete interface{ CleanupIncomplete() bool }
	if errors.As(cause, &incomplete) && incomplete.CleanupIncomplete() {
		item.retained = true
	}
	if item.worker != nil {
		if err := item.worker.Close(); err != nil {
			cause = errors.Join(cause, err)
			item.retained = true
		}
	}
	if !item.retained {
		cause = errors.Join(cause, o.snapshot.Release(item.info.Name))
	}
	item.info.Status = agent.PackageRejected
	item.info.Failure = &agent.Failure{Code: agent.CodePackageRejected, Message: fmt.Sprintf("package %q rejected: %v", item.info.Name, cause), Phase: "startup", Cause: cause}
}

/* registrationConflicts identifies all colliding owners during selection and startup. */
func registrationConflicts(packages []*loadedPackage, config Config) map[*loadedPackage]error {
	commands := map[string][]*loadedPackage{}
	tools := map[string][]*loadedPackage{}
	for _, name := range config.ReservedCommands {
		commands[name] = []*loadedPackage{nil}
	}
	for _, name := range config.ReservedTools {
		tools[name] = []*loadedPackage{nil}
	}
	for _, item := range packages {
		if item.info.Status != agent.PackageEnabled {
			continue
		}
		for _, entry := range item.entries {
			commands[entry.Info.ID] = append(commands[entry.Info.ID], item)
		}
		for _, tool := range item.manifest.Tools {
			name := packageconfig.ToolExecutionName(item.info.Name, tool.Name)
			tools[name] = append(tools[name], item)
		}
	}
	for _, item := range packages {
		if item.info.Status != agent.PackageEnabled {
			continue
		}
		for _, skill := range item.skills {
			for _, name := range append([]string{skill.Name}, skill.Aliases...) {
				if owners, exists := commands[name]; exists {
					publicEntry := false
					for _, owner := range owners {
						if owner != nil {
							publicEntry = true
						}
					}
					if !publicEntry {
						continue
					}
					present := false
					for _, owner := range owners {
						if owner == item {
							present = true
						}
					}
					if !present {
						commands[name] = append(owners, item)
					}
				}
			}
		}
	}
	conflicts := map[*loadedPackage]error{}
	for _, namespace := range []map[string][]*loadedPackage{commands, tools} {
		for name, owners := range namespace {
			if len(owners) > 1 {
				for _, item := range owners {
					if item != nil {
						conflicts[item] = fmt.Errorf("capability %q conflicts with another effective capability", name)
					}
				}
			}
		}
	}
	return conflicts
}

/* Catalog returns owned descriptions; worker failure updates diagnostics only. */
func (o *Owner) Catalog() agent.Catalog {
	result := agent.Catalog{Packages: []agent.PackageInfo{}, Entries: []agent.EntryInfo{}, Tools: []agent.ToolDefinition{}}
	for _, scope := range []agent.Scope{agent.ScopeUser, agent.ScopeProject} {
		if o.snapshot != nil && o.snapshot.StoreErrors[scope] != nil {
			err := o.snapshot.StoreErrors[scope]
			result.Packages = append(result.Packages, agent.PackageInfo{
				Name: fmt.Sprintf("[%s packages]", scope), Scope: scope, Status: agent.PackageRejected,
				Failure: &agent.Failure{Code: agent.CodePackageRejected, Message: fmt.Sprintf("%s packages: %v", scope, err), Phase: "startup", Cause: err},
			})
		}
	}
	for _, item := range o.packages {
		info := item.info
		if info.Failure != nil {
			copy := *info.Failure
			info.Failure = &copy
		}
		if info.Status == agent.PackageEnabled && item.worker != nil {
			if err := item.worker.Err(); err != nil {
				info.Status = agent.PackageUnavailable
				info.Failure = &agent.Failure{Code: agent.CodeEntryUnavailable, Message: err.Error(), Phase: "worker"}
			}
		}
		result.Packages = append(result.Packages, info)
		if item.info.Status != agent.PackageEnabled {
			continue
		}
		for _, entry := range item.entries {
			info := entry.Info
			info.ArgumentsSchema = append(json.RawMessage(nil), info.ArgumentsSchema...)
			result.Entries = append(result.Entries, info)
		}
		for _, tool := range item.manifest.Tools {
			result.Tools = append(result.Tools, agent.ToolDefinition{Name: packageconfig.ToolExecutionName(item.info.Name, tool.Name), Description: tool.Description, InputSchema: append(json.RawMessage(nil), tool.InputSchema...)})
		}
	}
	return result
}

/* Entry returns an owned metadata copy while borrowing the host worker. */
func (o *Owner) Entry(id string) (Entry, bool) {
	for _, item := range o.packages {
		if item.info.Status != agent.PackageEnabled {
			continue
		}
		for _, entry := range item.entries {
			if entry.Info.ID == id {
				return cloneEntry(entry), true
			}
		}
	}
	return Entry{}, false
}

/* Close stops workers before releasing their selected generation leases. */
func (o *Owner) Close() error {
	if o == nil {
		return nil
	}
	o.mu.Lock()
	if o.references != 0 {
		o.mu.Unlock()
		return fmt.Errorf("package host has active session capability references")
	}
	o.closing = true
	o.mu.Unlock()
	o.closeOnce.Do(func() {
		for _, item := range o.packages {
			if item.worker != nil {
				if err := item.worker.Close(); err != nil {
					o.closeErr = errors.Join(o.closeErr, err)
					item.retained = true
				}
			}
			if item.retained {
				o.closeErr = errors.Join(o.closeErr, fmt.Errorf("package %q generation retained after incomplete cleanup", item.info.Name))
				continue
			}
			o.closeErr = errors.Join(o.closeErr, o.snapshot.Release(item.info.Name))
		}
	})
	return o.closeErr
}
