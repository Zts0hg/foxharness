package packageinstall

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/Zts0hg/foxharness/internal/packageconfig"
)

/* sourceControlMetadata excludes repository administrative state at any depth. */
func sourceControlMetadata(name string) bool {
	return name == ".git" || name == ".hg" || name == ".svn"
}

/* openRegular checks the actual confined object, including a substituted FIFO. */
func openRegular(root *os.Root, name string) (*os.File, error) {
	before, err := root.Stat(name)
	if err != nil {
		return nil, err
	}
	if !before.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", name)
	}
	f, err := root.OpenFile(name, os.O_RDONLY|nonblockingRead, 0)
	if err != nil {
		return nil, err
	}
	actual, statErr := f.Stat()
	if statErr != nil || !actual.Mode().IsRegular() || !os.SameFile(before, actual) {
		f.Close()
		return nil, fmt.Errorf("opened source %s changed or is not regular", name)
	}
	return f, nil
}

/* copySnapshot copies regular bytes/modes and confined relative symlinks. */
func copySnapshot(ctx context.Context, source, destination *os.Root, excluded ...os.FileInfo) error {
	return fs.WalkDir(source.FS(), ".", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if sourceControlMetadata(entry.Name()) {
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		info, err := source.Lstat(name)
		if err != nil {
			return err
		}
		for _, authority := range excluded {
			if os.SameFile(info, authority) {
				if name == "." {
					return fmt.Errorf("source cannot be the host installation storage")
				}
				return fs.SkipDir
			}
		}
		if name == "." {
			return nil
		}
		switch {
		case info.IsDir():
			return destination.Mkdir(name, 0700)
		case info.Mode().IsRegular():
			return copyRegular(ctx, source, destination, name, info)
		case info.Mode()&os.ModeSymlink != 0:
			target, err := source.Readlink(name)
			if err != nil {
				return err
			}
			if filepath.IsAbs(target) || !filepath.IsLocal(filepath.Join(filepath.Dir(name), target)) {
				return fmt.Errorf("link %s escapes the source root", name)
			}
			if _, err := source.Stat(name); err != nil {
				return fmt.Errorf("resolve rooted link %s: %w", name, err)
			}
			return destination.Symlink(target, name)
		default:
			return fmt.Errorf("source %s is not a regular file, directory or confined link", name)
		}
	})
}

/* copyRegular rejects replacement and content changes observed while copying. */
func copyRegular(ctx context.Context, source, destination *os.Root, name string, expected fs.FileInfo) (result error) {
	input, err := openRegular(source, name)
	if err != nil {
		return err
	}
	defer input.Close()
	opened, err := input.Stat()
	if err != nil {
		return err
	}
	if !os.SameFile(expected, opened) {
		return fmt.Errorf("source %s replaced before copy", name)
	}
	output, err := destination.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, output.Close()) }()
	count, err := copyContext(ctx, output, input)
	if err != nil {
		return err
	}
	after, err := input.Stat()
	if err != nil {
		return err
	}
	named, err := source.Stat(name)
	if err != nil {
		return err
	}
	if !os.SameFile(opened, named) || count != opened.Size() || after.Size() != opened.Size() || !after.ModTime().Equal(opened.ModTime()) {
		return fmt.Errorf("source %s changed during copy", name)
	}
	return errors.Join(output.Chmod(opened.Mode().Perm()), output.Sync())
}

/* copyContext checks cancellation between bounded copy chunks. */
func copyContext(ctx context.Context, destination io.Writer, source io.Reader) (int64, error) {
	buffer := make([]byte, 64<<10)
	var total int64
	for {
		if err := ctx.Err(); err != nil {
			return total, err
		}
		n, readErr := source.Read(buffer)
		if n > 0 {
			written, err := destination.Write(buffer[:n])
			total += int64(written)
			if err != nil {
				return total, err
			}
			if written != n {
				return total, io.ErrShortWrite
			}
		}
		if readErr == io.EOF {
			return total, nil
		}
		if readErr != nil {
			return total, readErr
		}
	}
}

/* ContentDigest delegates immutable content identity to shared validation. */
func ContentDigest(ctx context.Context, root *os.Root) (string, error) {
	return packageconfig.ContentDigest(ctx, root)
}
