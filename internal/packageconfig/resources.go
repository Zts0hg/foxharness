package packageconfig

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

/* MaxResourceBytes bounds each skill and instruction file at selection and startup. */
const MaxResourceBytes = 1 << 20

/* WalkSkills visits the same auxiliary skills during installation and startup. */
func WalkSkills(root *os.Root, directories []string, visit func(resource, name string) error) error {
	for _, directory := range directories {
		skills, err := OpenChildRoot(root, directory)
		if err != nil {
			return err
		}
		walkErr := fs.WalkDir(skills.FS(), ".", func(name string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil || !d.IsDir() || name == "." {
				return walkErr
			}
			if strings.HasPrefix(d.Name(), ".") {
				return fs.SkipDir
			}
			/* Stat alone can find a lowercase document on a case-insensitive filesystem. */
			const marker = "SKILL.md"
			entries, err := fs.ReadDir(skills.FS(), name)
			if err != nil {
				return err
			}
			if !slices.ContainsFunc(entries, func(child fs.DirEntry) bool { return child.Name() == marker }) {
				return nil
			}
			resource := path.Join(name, marker)
			info, err := skills.Stat(resource)
			if os.IsNotExist(err) || err == nil && info.IsDir() {
				return nil
			}
			if err != nil {
				return err
			}
			if err := visit(path.Join(directory, resource), strings.ReplaceAll(name, "/", ":")); err != nil {
				return err
			}
			return fs.SkipDir
		})
		if err := errors.Join(walkErr, skills.Close()); err != nil {
			return err
		}
	}
	return nil
}

/* ValidateCandidateResources catches unreadable or oversized prompts before selection. */
func ValidateCandidateResources(root *os.Root, manifest Manifest) error {
	check := func(resource, _ string) error {
		_, err := ReadResource(root, resource, MaxResourceBytes)
		return err
	}
	for _, entry := range manifest.Entries {
		for _, resource := range []string{entry.Path, entry.Instructions} {
			if resource != "" {
				if err := check(resource, entry.Name); err != nil {
					return err
				}
			}
		}
	}
	return WalkSkills(root, manifest.Skills, check)
}

/*
ValidateResources checks declared directories and regular files through root.
It never resolves named interpreters through PATH or executes a worker. Each
opened object's type is checked after opening, independently of its earlier stat.
*/
func ValidateResources(root *os.Root, manifest Manifest) error {
	if root == nil {
		return fmt.Errorf("an opened package root is required")
	}
	if err := manifest.validateStructure(); err != nil {
		return err
	}
	for _, directory := range manifest.Skills {
		if err := inspectResource(root, directory, true); err != nil {
			return fmt.Errorf("skill directory %q: %w", directory, err)
		}
	}
	for _, entry := range manifest.Entries {
		if entry.Kind == "skill" {
			if err := inspectResource(root, entry.Path, false); err != nil {
				return fmt.Errorf("entry %q skill: %w", entry.Name, err)
			}
		}
		if entry.Instructions != "" {
			if err := inspectResource(root, entry.Instructions, false); err != nil {
				return fmt.Errorf("entry %q instructions: %w", entry.Name, err)
			}
		}
	}
	if manifest.Worker != nil && executableResource(manifest.Worker.Command[0]) {
		if err := inspectResource(root, manifest.Worker.Command[0], false); err != nil {
			return fmt.Errorf("worker executable: %w", err)
		}
	}
	return nil
}

/*
executableResource distinguishes declared paths from names resolved by the host.
*/
func executableResource(command string) bool {
	return strings.ContainsAny(command, "/\\") || filepath.IsAbs(command)
}

/*
inspectResource rejects known nonregular objects before opening and rechecks the
opened object, using nonblocking opens on Unix to avoid substituted FIFOs.
*/
func inspectResource(root *os.Root, resource string, directory bool) error {
	name, err := cleanResourcePath(resource)
	if err != nil {
		return err
	}
	name = filepath.FromSlash(name)
	before, err := root.Stat(name)
	if err != nil {
		return fmt.Errorf("inspect resource: %w", err)
	}
	if err := checkResourceType(before, directory); err != nil {
		return err
	}
	file, err := root.OpenFile(name, resourceReadFlags, 0)
	if err != nil {
		return fmt.Errorf("open resource: %w", err)
	}
	actual, statErr := file.Stat()
	closeErr := file.Close()
	if statErr != nil {
		return fmt.Errorf("inspect opened resource: %w", statErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close inspected resource: %w", closeErr)
	}
	return checkResourceType(actual, directory)
}

/*
checkResourceType enforces the declared directory or regular-file resource kind.
*/
func checkResourceType(info os.FileInfo, directory bool) error {
	if directory && !info.IsDir() {
		return fmt.Errorf("resource is not a directory")
	}
	if !directory && !info.Mode().IsRegular() {
		return fmt.Errorf("resource is not a regular file")
	}
	return nil
}
