package packageinstall

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
)

/* ManifestFile is the explicit root manifest of a scenario package. */
const ManifestFile = packageconfig.ManifestFile

/* ProbeTimeout bounds candidate worker initialization and registration. */
const ProbeTimeout = 5 * time.Second

/* CandidateProbe validates worker registration without permitting core runs. */
type CandidateProbe interface {
	Probe(context.Context, *os.Root, packageconfig.Manifest) error
}

/* Acquirer prepares one candidate in an empty, caller-owned staging authority. */
type Acquirer struct {
	excludedDirectories []os.FileInfo
	checkIdentity       func(string) error
	/* Probe is required whenever the package declares a worker. */
	Probe CandidateProbe
	/* Git optionally substitutes the supervised Git command boundary. */
	Git GitRunner
	/* HostVersion defaults to the public agent API version. */
	HostVersion string
}

/* Candidate owns an opened validated snapshot, not its staging directory. */
type Candidate struct {
	/* Root owns the content handle; callers close it before staging cleanup. */
	Root *os.Root
	/* Manifest is the validated declaration used by the candidate probe. */
	Manifest packageconfig.Manifest
	/* Record contains source provenance and the immutable generation digest. */
	Record packageconfig.Record
}

/* Close releases the candidate handle without deleting source or staged content. */
func (c *Candidate) Close() error { return c.Root.Close() }

/*
Acquire snapshots sources beneath stage/content and validates them before return.
The caller owns stage cleanup, after process cleanup has completed. A returned
ProcessError with a nonnil Cleanup requires retaining staging for reconciliation.
*/
func (a Acquirer) Acquire(ctx context.Context, source agent.PackageSource, stage *os.Root) (candidate *Candidate, result error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if stage == nil {
		return nil, fmt.Errorf("an owned staging root is required")
	}
	var sourceRoot *os.Root
	var err error
	switch source.Kind {
	case agent.SourceLocal:
		if source.Path == "" || source.URL != "" || source.RequestedRevision != "" || source.ResolvedRevision != "" {
			return nil, fmt.Errorf("local source requires only a directory path")
		}
		source.Path, err = filepath.Abs(source.Path)
		if err == nil {
			sourceRoot, err = os.OpenRoot(source.Path)
		}
	case agent.SourceGit:
		if source.Path != "" {
			return nil, fmt.Errorf("Git source cannot contain a local source path")
		}
		sourceRoot, source, err = a.acquireGit(ctx, source, stage)
	default:
		return nil, fmt.Errorf("unsupported source kind %q", source.Kind)
	}
	if err != nil {
		return nil, fmt.Errorf("acquire source: %w", err)
	}
	defer sourceRoot.Close()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := stage.Mkdir("content", 0700); err != nil {
		return nil, err
	}
	root, err := packageconfig.OpenChildRoot(stage, "content")
	if err != nil {
		return nil, err
	}
	defer func() {
		if result != nil {
			result = errors.Join(result, root.Close())
			candidate = nil
		}
	}()
	if err := copySnapshot(ctx, sourceRoot, root, a.excludedDirectories...); err != nil {
		return nil, err
	}
	manifest, err := ReadManifest(root, a.HostVersion)
	if err != nil {
		return nil, err
	}
	if a.checkIdentity != nil {
		if err := a.checkIdentity(manifest.Name); err != nil {
			return nil, err
		}
	}
	if err := packageconfig.ValidateCandidateResources(root, manifest); err != nil {
		return nil, err
	}
	digest, err := ContentDigest(ctx, root)
	if err != nil {
		return nil, err
	}
	if manifest.Worker != nil || a.Probe != nil {
		if a.Probe == nil {
			return nil, fmt.Errorf("package %q requires a worker initialization probe", manifest.Name)
		}
		probeCtx, cancel := context.WithTimeout(ctx, ProbeTimeout)
		err := a.Probe.Probe(probeCtx, root, manifest)
		err = errors.Join(err, probeCtx.Err())
		cancel()
		if err != nil {
			return nil, fmt.Errorf("package %q candidate probe: %w", manifest.Name, err)
		}
		after, err := ContentDigest(ctx, root)
		if err != nil {
			return nil, err
		}
		if after != digest {
			return nil, fmt.Errorf("package %q modified its content during candidate probing", manifest.Name)
		}
	}
	record := packageconfig.Record{Name: manifest.Name, Version: manifest.Version, Generation: digest, Source: source}
	if err := record.Validate(); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &Candidate{Root: root, Manifest: manifest, Record: record}, nil
}

/* ReadManifest delegates opened-root checks to shared installation/startup validation. */
func ReadManifest(root *os.Root, hostVersion string) (packageconfig.Manifest, error) {
	return packageconfig.ReadManifest(root, hostVersion)
}
