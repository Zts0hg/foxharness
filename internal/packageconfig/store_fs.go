package packageconfig

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

/* ResolveProjectRoot selects the nearest Git marker or the selected workdir. */
func ResolveProjectRoot(workDir, explicitRoot string) (string, error) {
	selected := workDir
	if explicitRoot != "" {
		selected = explicitRoot
	}
	if selected == "" {
		return "", fmt.Errorf("working directory is required")
	}
	abs, err := filepath.Abs(selected)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("selected root is not a directory")
	}
	if explicitRoot != "" {
		return abs, nil
	}
	for dir := abs; ; dir = filepath.Dir(dir) {
		_, err := os.Lstat(filepath.Join(dir, ".git"))
		if err == nil {
			return dir, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		/* Resolve a directory link before stepping to its parent. This keeps
		the caller's path spelling when the marker is reached first. */
		info, err := os.Lstat(dir)
		if err != nil {
			return "", err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			dir, err = filepath.EvalSymlinks(dir)
			if err != nil {
				return "", err
			}
		}
		if filepath.Dir(dir) == dir {
			break
		}
	}
	return abs, nil
}

/*
OpenChildRoot keeps a usable path for subprocesses as well as a confined
directory handle. Go 1.25.0 gives nested roots only the relative child name.
Accept a reopened path only when it refers to the same directory that the
parent handle resolved.
*/
func OpenChildRoot(parent *os.Root, name string) (*os.Root, error) {
	child, err := parent.OpenRoot(name)
	if err != nil || filepath.IsAbs(child.Name()) {
		return child, err
	}
	defer child.Close()
	opened, err := child.Stat(".")
	if err != nil {
		return nil, err
	}
	path, err := filepath.Abs(filepath.Join(parent.Name(), name))
	if err != nil {
		return nil, err
	}
	named, err := os.OpenRoot(path)
	if err != nil {
		return nil, err
	}
	actual, err := named.Stat(".")
	if err != nil || !os.SameFile(opened, actual) {
		named.Close()
		return nil, errors.Join(err, fmt.Errorf("directory changed while resolving %s", name))
	}
	return named, nil
}

/* openDirectory checks the directory object reached through an opened root. */
func openDirectory(root *os.Root, name string, create bool) (*os.Root, error) {
	createdConfig := false
	if create {
		err := root.Mkdir(name, 0700)
		if err != nil && !errors.Is(err, os.ErrExist) {
			return nil, err
		}
		createdConfig = err == nil && name == ".foxharness"
	}
	before, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !before.IsDir() || before.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("%s must be an owned directory, not a link", name)
	}
	child, err := OpenChildRoot(root, name)
	if err != nil {
		return nil, err
	}
	actual, err := child.Stat(".")
	if err != nil || !os.SameFile(before, actual) {
		child.Close()
		return nil, fmt.Errorf("directory changed while opening %s", name)
	}
	/* A package-created store must not shadow an ancestor's standalone commands.
	Existing configuration directories keep their original discovery boundary. */
	if createdConfig {
		marker, err := child.OpenFile(".package-created", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err == nil {
			err = marker.Close()
		}
		if err != nil {
			return nil, errors.Join(err, child.Close())
		}
	}
	return child, nil
}

/* openStoreFile validates the opened regular object and its still-rooted name. */
func openStoreFile(root *os.Root, name string, flags int) (*os.File, error) {
	if info, err := root.Lstat(name); err == nil {
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("%s must be a regular file", name)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	/* Concurrent nonexclusive O_CREATE through openat can return ENOENT on
	macOS (golang/go#81246). Exclusive creation distinguishes the winner from
	an existing file, which is opened without creation. Neither branch retries
	a missing/replaced authority or bypasses the opened-object checks. */
	openFlags := flags | resourceReadFlags
	sharedCreate := flags&os.O_CREATE != 0 && flags&os.O_EXCL == 0
	if sharedCreate {
		openFlags |= os.O_EXCL
	}
	f, err := root.OpenFile(name, openFlags, 0600)
	if sharedCreate && errors.Is(err, os.ErrExist) {
		f, err = root.OpenFile(name, (flags&^os.O_CREATE)|resourceReadFlags, 0600)
	}
	if err != nil {
		return nil, err
	}
	if err := verifyStoreFile(root, name, f); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

/* verifyStoreFile detects link/replacement changes before authority is used. */
func verifyStoreFile(root *os.Root, name string, f *os.File) error {
	named, err := root.Lstat(name)
	if err != nil {
		return err
	}
	actual, err := f.Stat()
	if err != nil {
		return err
	}
	if !named.Mode().IsRegular() || !actual.Mode().IsRegular() || !os.SameFile(named, actual) {
		return fmt.Errorf("%s is not the rooted regular object opened", name)
	}
	return nil
}

/* readRecords reads bounded metadata using the actual opened object. */
func readRecords(root *os.Root) (recordDocument, error) {
	f, err := openStoreFile(root, "packages.json", os.O_RDONLY)
	if errors.Is(err, os.ErrNotExist) {
		return decodeRecordDocument(nil)
	}
	if err != nil {
		return recordDocument{}, err
	}
	raw, readErr := io.ReadAll(io.LimitReader(f, MaxRecordBytes+1))
	closeErr := f.Close()
	if err := errors.Join(readErr, closeErr); err != nil {
		return recordDocument{}, err
	}
	return decodeRecordDocument(raw)
}

/* writeRecords commits by rename; post-commit sync errors retain committed=true. */
func writeRecords(root *os.Root, doc recordDocument) (bool, error) {
	return writeRecordsUsing(root, doc, defaultRecordWriteOperations())
}

/* recordWriteOperations isolates the filesystem failure points of one commit. */
type recordWriteOperations struct {
	create func(*os.Root, string) (*os.File, error)
	rename func(*os.Root, string, string) error
	sync   func(*os.Root) error
}

/* defaultRecordWriteOperations uses confined exclusive creation and rename. */
func defaultRecordWriteOperations() recordWriteOperations {
	return recordWriteOperations{
		create: func(root *os.Root, name string) (*os.File, error) {
			return openStoreFile(root, name, os.O_CREATE|os.O_EXCL|os.O_WRONLY)
		},
		rename: func(root *os.Root, from, to string) error { return root.Rename(from, to) },
		sync:   syncSelection,
	}
}

/* writeRecordsUsing preserves the commit point across injected filesystem errors. */
func writeRecordsUsing(root *os.Root, doc recordDocument, ops recordWriteOperations) (bool, error) {
	packages, err := jsonEncode(doc.packages)
	if err != nil {
		return false, err
	}
	doc.fields["packages"] = packages
	raw, err := jsonEncode(doc.fields)
	if err != nil {
		return false, err
	}
	if len(raw) > MaxRecordBytes {
		return false, fmt.Errorf("selection document exceeds %d bytes", MaxRecordBytes)
	}
	name := ".packages-" + rand.Text() + ".tmp"
	f, err := ops.create(root, name)
	if err != nil {
		return false, err
	}
	defer root.Remove(name)
	_, writeErr := f.Write(raw)
	syncErr := f.Sync()
	verifyErr := verifyStoreFile(root, name, f)
	closeErr := f.Close()
	if err := errors.Join(writeErr, syncErr, verifyErr, closeErr); err != nil {
		return false, err
	}
	if info, err := root.Lstat("packages.json"); err == nil && !info.Mode().IsRegular() {
		return false, fmt.Errorf("selection destination is not regular")
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	if err := ops.rename(root, name, "packages.json"); err != nil {
		return false, err
	}
	return true, ops.sync(root)
}
