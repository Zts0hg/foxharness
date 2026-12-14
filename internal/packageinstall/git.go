package packageinstall

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
)

/* GitRunner executes exact shell-free Git arguments with owned bounded cleanup. */
type GitRunner interface {
	Run(context.Context, string, ...string) ([]byte, error)
}

/* gitCommands supplies the process-supervised default Git implementation. */
type gitCommands struct{}

/* Run executes Git without exposing command arguments or captured output in errors. */
func (gitCommands) Run(ctx context.Context, dir string, args ...string) ([]byte, error) {
	return runCommand(ctx, dir, "git", args...)
}

var fullCommit = regexp.MustCompile(`^[a-f0-9]{40}([a-f0-9]{24})?$`)

/* verifyGitDirectory checks the path passed to Git against its original staging directory. */
func verifyGitDirectory(path string, original os.FileInfo) error {
	current, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !current.IsDir() || !os.SameFile(original, current) {
		return fmt.Errorf("Git staging directory %q changed", filepath.Base(path))
	}
	return nil
}

/* acquireGit fetches one requested or previously resolved revision into staging. */
func (a Acquirer) acquireGit(ctx context.Context, source agent.PackageSource, stage *os.Root) (*os.Root, agent.PackageSource, error) {
	if source.URL == "" || strings.HasPrefix(source.URL, "-") || source.RequestedRevision == "" {
		return nil, source, fmt.Errorf("Git URL and fixed revision are required")
	}
	if err := packageconfig.ValidateGitAddress(source.URL); err != nil {
		return nil, source, err
	}
	if packageconfig.IsLocalGitPath(source.URL) {
		absolute, err := filepath.Abs(source.URL)
		if err != nil {
			return nil, source, err
		}
		source.URL = absolute
	}
	revision := source.RequestedRevision
	if source.ResolvedRevision != "" {
		if !fullCommit.MatchString(source.ResolvedRevision) {
			return nil, source, fmt.Errorf("saved Git revision is not a full commit")
		}
		revision = source.ResolvedRevision
	}
	if strings.HasPrefix(revision, "-") || strings.ContainsAny(revision, "\x00\r\n") {
		return nil, source, fmt.Errorf("invalid Git revision")
	}
	if err := stage.Mkdir("git", 0700); err != nil {
		return nil, source, err
	}
	if err := stage.Mkdir("empty-hooks", 0700); err != nil {
		return nil, source, err
	}
	dir := filepath.Join(stage.Name(), "git")
	hooks := filepath.Join(stage.Name(), "empty-hooks")
	repository, err := stage.Lstat("git")
	if err != nil {
		return nil, source, err
	}
	hooksDir, err := stage.Lstat("empty-hooks")
	if err != nil {
		return nil, source, err
	}
	runner := a.Git
	if runner == nil {
		runner = gitCommands{}
	}
	base := []string{"-c", "core.hooksPath=" + hooks, "-c", "core.fsmonitor=false", "-c", "protocol.ext.allow=never"}
	run := func(args ...string) ([]byte, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := verifyGitDirectory(dir, repository); err != nil {
			return nil, err
		}
		if err := verifyGitDirectory(hooks, hooksDir); err != nil {
			return nil, err
		}
		return runner.Run(ctx, dir, append(append([]string(nil), base...), args...)...)
	}
	if _, err := run("init", "--quiet", "--template="); err != nil {
		return nil, source, err
	}
	if _, err := run("fetch", "--quiet", "--no-tags", "--depth=1", "--", source.URL, revision); err != nil {
		return nil, source, err
	}
	resolved, err := run("rev-parse", "--verify", "FETCH_HEAD^{commit}")
	if err != nil {
		return nil, source, err
	}
	commit := strings.TrimSpace(string(resolved))
	if !fullCommit.MatchString(commit) {
		return nil, source, fmt.Errorf("Git did not resolve a full commit")
	}
	if source.ResolvedRevision != "" && commit != source.ResolvedRevision {
		return nil, source, fmt.Errorf("Git resolved a different commit than the saved selection")
	}
	if _, err := run("checkout", "--quiet", "--detach", "--no-recurse-submodules", commit, "--"); err != nil {
		return nil, source, err
	}
	source.ResolvedRevision = commit
	root, err := packageconfig.OpenChildRoot(stage, "git")
	if err != nil {
		return nil, source, err
	}
	actual, err := root.Stat(".")
	if err != nil || !os.SameFile(repository, actual) {
		root.Close()
		return nil, source, fmt.Errorf("Git checkout directory identity changed")
	}
	return root, source, nil
}
