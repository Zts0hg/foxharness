package packageloader

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sort"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/extension"
	"github.com/Zts0hg/foxharness/internal/extensionproc"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
)

/* CandidateProbe verifies executable registrations without granting core work. */
type CandidateProbe struct {
	/* HostVersion defaults to agent.APIVersion. */
	HostVersion string
	config      Config
	existing    []*loadedPackage
}

/*
NewCandidateProbe captures known registrations before the manager locks a scope.
No worker starts here. Startup repeats this check against its own live options.
*/
func NewCandidateProbe(ctx context.Context, stores *packageconfig.Stores, config Config) (CandidateProbe, error) {
	probe := CandidateProbe{HostVersion: config.HostVersion, config: config}
	snapshot, err := stores.SnapshotLeased(ctx)
	if err != nil {
		return probe, err
	}
	for _, selection := range snapshot.Selections {
		if selection.Err != nil || selection.Root == nil {
			continue
		}
		item := &loadedPackage{info: agent.PackageInfo{Name: selection.Record.Name, Scope: selection.Scope, Status: agent.PackageEnabled}}
		if err := prepare(ctx, item, selection, config); err == nil {
			probe.existing = append(probe.existing, item)
		}
	}
	return probe, errors.Join(snapshot.Close(), ctx.Err())
}

/* ValidateSelection applies startup static validation without executing package code or claiming activation. */
func ValidateSelection(ctx context.Context, selection packageconfig.Selection, hostVersion string) error {
	if selection.Err != nil {
		return selection.Err
	}
	if selection.Root == nil {
		return fmt.Errorf("selected generation is unavailable")
	}
	item := &loadedPackage{info: agent.PackageInfo{Name: selection.Record.Name}}
	return prepare(ctx, item, selection, Config{HostVersion: hostVersion})
}

/* Probe starts and closes a restricted candidate before selection can change. */
func (p CandidateProbe) Probe(ctx context.Context, root *os.Root, manifest packageconfig.Manifest) error {
	if err := manifest.Validate(p.HostVersion); err != nil {
		return err
	}
	if err := packageconfig.ValidateResources(root, manifest); err != nil {
		return err
	}
	candidate := &loadedPackage{info: agent.PackageInfo{Name: manifest.Name, Status: agent.PackageEnabled}, manifest: manifest}
	if err := candidate.loadResources(root); err != nil {
		return err
	}
	packages := []*loadedPackage{candidate}
	for _, other := range p.existing {
		if other.info.Name != manifest.Name {
			packages = append(packages, other)
		}
	}
	if err := registrationConflicts(packages, p.config)[candidate]; err != nil {
		return err
	}
	if manifest.Worker == nil {
		return nil
	}
	digest, err := packageconfig.ContentDigest(ctx, root)
	if err != nil {
		return err
	}
	config, err := workerConfig(root, manifest, digest, Config{HostVersion: p.HostVersion}, true)
	if err != nil {
		return err
	}
	worker, err := extensionproc.Start(ctx, config, extension.HostCallbacks{})
	if err != nil {
		return err
	}
	return errors.Join(ctx.Err(), worker.Close())
}

/* workerConfig derives the exact registration expected from manifest declarations. */
func workerConfig(root *os.Root, manifest packageconfig.Manifest, generation string, config Config, probe bool) (extensionproc.Config, error) {
	descriptor := extension.Descriptor{Package: manifest.Name, Entries: []extension.Identity{}, Tools: []extension.Identity{}}
	for _, entry := range manifest.Entries {
		if entry.Kind == "worker" {
			digest, err := extension.SchemaDigest(entry.ArgumentsSchema)
			if err != nil {
				return extensionproc.Config{}, err
			}
			descriptor.Entries = append(descriptor.Entries, extension.Identity{Name: entry.Name, SchemaDigest: digest})
		}
	}
	for _, tool := range manifest.Tools {
		digest, err := extension.SchemaDigest(tool.InputSchema)
		if err != nil {
			return extensionproc.Config{}, err
		}
		descriptor.Tools = append(descriptor.Tools, extension.Identity{Name: tool.Name, SchemaDigest: digest})
	}
	sort.Slice(descriptor.Entries, func(i, j int) bool { return descriptor.Entries[i].Name < descriptor.Entries[j].Name })
	sort.Slice(descriptor.Tools, func(i, j int) bool { return descriptor.Tools[i].Name < descriptor.Tools[j].Name })
	version := config.HostVersion
	if version == "" {
		version = agent.APIVersion
	}
	return extensionproc.Config{Root: root, Command: append([]string(nil), manifest.Worker.Command...), Initialization: extension.Initialization{WireVersion: extension.WireVersion, HostAPI: version, Package: manifest.Name, Generation: generation, WorkDir: config.WorkDir, Probe: probe, Expected: descriptor}}, nil
}
