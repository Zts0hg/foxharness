package packageinstall

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Zts0hg/foxharness/agent"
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

/* acquireGit fetches one requested or previously resolved revision into staging. */
func (a Acquirer) acquireGit(ctx context.Context, source agent.PackageSource, stage *os.Root) (*os.Root, agent.PackageSource, error) {
	if source.URL == "" || strings.HasPrefix(source.URL, "-") || source.RequestedRevision == "" {
		return nil, source, fmt.Errorf("Git URL and fixed revision are required")
	}
	if err := validateGitAddress(source.URL); err != nil {
		return nil, source, err
	}
	if !strings.Contains(source.URL, ":") {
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
	runner := a.Git
	if runner == nil {
		runner = gitCommands{}
	}
	base := []string{"-c", "core.hooksPath=" + filepath.Join(stage.Name(), "empty-hooks"), "-c", "core.fsmonitor=false", "-c", "protocol.ext.allow=never"}
	run := func(args ...string) ([]byte, error) {
		if err := ctx.Err(); err != nil {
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
	root, err := stage.OpenRoot("git")
	return root, source, err
}

/* validateGitAddress rejects embedded secrets and executable remote helpers. */
func validateGitAddress(address string) error {
	if strings.ContainsAny(address, "\x00\r\n") || strings.Contains(address, "::") {
		return fmt.Errorf("unsupported Git address; use a local path or standard Git transport")
	}
	if !strings.Contains(address, "://") {
		return nil
	}
	u, err := url.Parse(address)
	if err != nil {
		return fmt.Errorf("invalid Git address")
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("Git address must not contain query or fragment credentials")
	}
	switch u.Scheme {
	case "https", "http", "git", "file":
		if u.User != nil {
			return fmt.Errorf("Git address must not contain embedded credentials")
		}
	case "ssh":
		if u.User != nil {
			if _, present := u.User.Password(); present {
				return fmt.Errorf("Git address must not contain a password")
			}
		}
	default:
		return fmt.Errorf("unsupported Git transport")
	}
	return nil
}
