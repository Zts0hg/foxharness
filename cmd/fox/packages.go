package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/Zts0hg/foxharness/agent"
	"github.com/Zts0hg/foxharness/internal/app"
	"github.com/Zts0hg/foxharness/internal/packagecmd"
	"github.com/Zts0hg/foxharness/internal/packageconfig"
	"github.com/Zts0hg/foxharness/internal/packageinstall"
	"github.com/Zts0hg/foxharness/internal/packageloader"
	"github.com/Zts0hg/foxharness/internal/slash"
	"github.com/Zts0hg/foxharness/internal/tui"
)

/* packageManagement composes real acquisition/probe and selection with application-owned commands. */
type packageManagement struct {
	stores *packageconfig.Stores
	home   string
	work   string
}

/* ExecutePackage never resolves credentials or starts an agent; list performs static checks only. */
func (m packageManagement) ExecutePackage(ctx context.Context, command app.PackageCommand) (result app.PackageResult, resultErr error) {
	if command.Action == "update" {
		defer func() {
			if resultErr != nil {
				resultErr = fmt.Errorf("update package %q in %s scope: %w", command.Name, command.Scope, resultErr)
			}
		}()
	}
	var config packageloader.Config
	if command.Action == "list" || command.Action == "install" || command.Action == "update" {
		registry := slash.NewRegistry(m.work).WithUserHome(m.home)
		if err := registry.Load(); err != nil {
			return result, err
		}
		config.ReservedCommands = tui.BuiltinCommandNames()
		for _, cmd := range registry.All() {
			config.ReservedCommands = append(config.ReservedCommands, cmd.Name)
			config.ReservedCommands = append(config.ReservedCommands, cmd.Aliases...)
		}
	}
	if command.Action == "list" {
		snapshot, err := m.stores.SnapshotAllLeased(ctx)
		if err != nil {
			return result, err
		}
		defer func() { resultErr = errors.Join(resultErr, snapshot.Close()) }()
		result.Message = "Selected package records; valid selections are pending next startup. This process does not report another host's active generation."
		failures := packageloader.ValidateSelections(ctx, snapshot.Selections, config)
		for index, selection := range snapshot.Selections {
			row := packageRecordState(selection.Record, selection.Scope)
			row.Shadowed = selection.Shadowed
			if err := failures[index]; err != nil {
				row.Status = "rejected"
				row.Reason = err.Error()
			}
			result.Packages = append(result.Packages, row)
		}
		return result, ctx.Err()
	}
	manager := packageinstall.Manager{Stores: m.stores}
	if command.Action == "install" || command.Action == "update" {
		manager.PrepareProbe = func(selections []packageconfig.Selection) (packageinstall.CandidateProbe, error) {
			return packageloader.NewCandidateProbe(ctx, selections, agent.Scope(command.Scope), config)
		}
	}
	var change packageinstall.Change
	var err error
	switch command.Action {
	case "install":
		source := agent.PackageSource{Kind: agent.SourceGit, URL: command.URL, RequestedRevision: command.Revision}
		if command.Path != "" {
			path := command.Path
			if !filepath.IsAbs(path) {
				path = filepath.Join(m.work, path)
			}
			source = agent.PackageSource{Kind: agent.SourceLocal, Path: path}
		} else if source.URL != "" && !strings.HasPrefix(source.URL, "-") && packageconfig.IsLocalGitPath(source.URL) && !filepath.IsAbs(source.URL) {
			// Resolve local Git paths like --path. Leave transport URLs and SCP syntax intact.
			source.URL = filepath.Join(m.work, source.URL)
		}
		change, err = manager.Install(ctx, agent.Scope(command.Scope), source)
	case "update":
		change, err = manager.Update(ctx, agent.Scope(command.Scope), command.Name, command.Revision)
	case "remove":
		change, err = manager.Remove(ctx, agent.Scope(command.Scope), command.Name)
	default:
		return result, fmt.Errorf("unknown package action %q", command.Action)
	}
	result.Selected, result.Removed, result.CleanupPending = change.Selected, change.Removed, change.CleanupPending
	if change.Selected || change.Removed {
		result.Message = "Package selection updated; changes apply on next startup. Running hosts retain their active generations."
		row := packageRecordState(change.Record, change.Scope)
		if change.Removed {
			row.Status = "removed"
			row.SelectedGeneration = ""
		}
		result.Packages = []app.PackageState{row}
	} else {
		result.Message = "Package selection was not changed."
	}
	if change.CleanupPending {
		result.Message += " Managed cleanup is pending; original source remains developer-owned."
	}
	return result, err
}

/* packageRecordState maps selection metadata without inventing active process state. */
func packageRecordState(record packageconfig.Record, scope agent.Scope) app.PackageState {
	return app.PackageState{Name: record.Name, Version: record.Version, Scope: string(scope), SourceKind: string(record.Source.Kind), Path: record.Source.Path, URL: record.Source.URL, RequestedRevision: record.Source.RequestedRevision, ResolvedRevision: record.Source.ResolvedRevision, SelectedGeneration: record.Generation, Status: "pending"}
}

/* runPackage parses before opening stores and preserves committed results alongside cleanup errors. */
func runPackage(ctx context.Context, home, work string, args []string, out io.Writer) (resultErr error) {
	if len(args) > 0 && (args[0] == "--workdir" || args[0] == "-workdir") {
		if len(args) < 2 {
			return fmt.Errorf("--workdir requires a directory")
		}
		var err error
		work, err = filepath.Abs(args[1])
		if err != nil {
			return err
		}
		args = args[2:]
	}
	command, err := packagecmd.Parse(args)
	if err != nil {
		return err
	}
	projectRoot, err := packageconfig.ResolveProjectRoot(work, "")
	if err != nil {
		return err
	}
	stores, err := packageconfig.OpenStores(home, projectRoot)
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, stores.Close()) }()
	var manager app.PackageManager = packageManagement{stores: stores, home: home, work: work}
	result, operationErr := manager.ExecutePackage(ctx, command)
	_, writeErr := fmt.Fprintln(out, packagecmd.Format(result))
	return errors.Join(operationErr, writeErr)
}

/* dispatchPackage runs before CLI model and credential resolution. */
func dispatchPackage(args []string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	work, err := os.Getwd()
	if err != nil {
		return err
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	return runPackage(ctx, home, work, args, os.Stdout)
}
