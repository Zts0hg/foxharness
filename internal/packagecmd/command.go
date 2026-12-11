/* Package packagecmd parses scoped package management independently of runtime construction. */
package packagecmd

import (
	"fmt"
	"github.com/Zts0hg/foxharness/internal/app"
	"strings"
)

/* Usage describes local snapshots and fixed Git selection without installation hooks. */
const Usage = "package list | install --scope project|user (--path DIRECTORY | --git URL --revision REVISION) | update NAME --scope project|user [--revision REVISION] | remove NAME --scope project|user"

/* Parse rejects ambiguous flags and requires an explicit scope for every mutation. */
func Parse(args []string) (app.PackageCommand, error) {
	var command app.PackageCommand
	if len(args) == 0 {
		return command, fmt.Errorf("%s", Usage)
	}
	command.Action = args[0]
	args = args[1:]
	switch command.Action {
	case "list":
		if len(args) > 0 {
			return command, fmt.Errorf("package list accepts no arguments")
		}
		return command, nil
	case "update", "remove":
		if len(args) == 0 || strings.HasPrefix(args[0], "-") {
			return command, fmt.Errorf("package name is required")
		}
		command.Name = args[0]
		args = args[1:]
	case "install":
	default:
		return command, fmt.Errorf("%s", Usage)
	}
	seen := map[string]bool{}
	for len(args) > 0 {
		flag, value, inline := strings.Cut(args[0], "=")
		args = args[1:]
		if !strings.HasPrefix(flag, "--") || seen[flag] {
			return command, fmt.Errorf("unexpected or repeated package flag %q", flag)
		}
		seen[flag] = true
		if !inline {
			if len(args) == 0 || strings.HasPrefix(args[0], "--") {
				return command, fmt.Errorf("%s requires a value", flag)
			}
			value = args[0]
			args = args[1:]
		}
		if value == "" {
			return command, fmt.Errorf("%s requires a nonempty value", flag)
		}
		switch flag {
		case "--scope":
			command.Scope = value
		case "--path":
			command.Path = value
		case "--git":
			command.URL = value
		case "--revision":
			command.Revision = value
		default:
			return command, fmt.Errorf("unknown package flag %q", flag)
		}
	}
	if command.Scope != "project" && command.Scope != "user" {
		return command, fmt.Errorf("--scope project|user is required")
	}
	if command.Action == "install" {
		if (command.Path != "") == (command.URL != "") {
			return command, fmt.Errorf("install requires exactly one of --path or --git")
		}
		if command.URL != "" && command.Revision == "" {
			return command, fmt.Errorf("Git installation requires --revision")
		}
		if command.Path != "" && command.Revision != "" {
			return command, fmt.Errorf("--revision applies only to Git sources")
		}
	} else if command.Path != "" || command.URL != "" || command.Action == "remove" && command.Revision != "" {
		return command, fmt.Errorf("source flags apply only to install; --revision applies only to install or update")
	}
	return command, nil
}

/* Format distinguishes committed selection, cleanup, and host activation authority. */
func Format(result app.PackageResult) string {
	var b strings.Builder
	b.WriteString(result.Message)
	if result.Selected || result.Removed || result.CleanupPending {
		fmt.Fprintf(&b, "\nselected=%t removed=%t cleanup_pending=%t", result.Selected, result.Removed, result.CleanupPending)
	}
	for _, item := range result.Packages {
		fmt.Fprintf(&b, "\n%s [%s] version=%s status=%s selected=%s", item.Name, item.Scope, item.Version, item.Status, item.SelectedGeneration)
		if item.ActiveGeneration != "" {
			fmt.Fprintf(&b, " active=%s", item.ActiveGeneration)
		}
		if item.Shadowed {
			b.WriteString(" shadowed")
		}
		if item.SourceKind == "local" {
			fmt.Fprintf(&b, " source=local path=%q", item.Path)
		} else {
			fmt.Fprintf(&b, " source=%s url=%q requested=%q resolved=%s", item.SourceKind, item.URL, item.RequestedRevision, item.ResolvedRevision)
		}
		if item.Reason != "" {
			fmt.Fprintf(&b, " reason=%q", item.Reason)
		}
	}
	return b.String()
}
