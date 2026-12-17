package packageconfig

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"path"
)

/* ManifestFile names the root declaration shared by installation and loading. */
const ManifestFile = "vulpine-package.json"

/* ReadResource returns bounded regular-file bytes from an opened generation. */
func ReadResource(root *os.Root, name string, maximum int64) ([]byte, error) {
	if maximum < 0 {
		return nil, fmt.Errorf("resource byte limit must be nonnegative")
	}
	file, err := openContentFile(root, name)
	if err != nil {
		return nil, err
	}
	raw, readErr := io.ReadAll(io.LimitReader(file, maximum+1))
	err = errors.Join(readErr, file.Close())
	if int64(len(raw)) > maximum {
		return nil, fmt.Errorf("resource %s exceeds %d bytes", name, maximum)
	}
	return raw, err
}

/* openContentFile checks the actual confined object, including a substituted FIFO. */
func openContentFile(root *os.Root, name string) (*os.File, error) {
	before, err := root.Stat(name)
	if err != nil {
		return nil, err
	}
	if !before.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", name)
	}
	f, err := root.OpenFile(name, os.O_RDONLY|resourceReadFlags, 0)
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

/* copyContentContext checks cancellation between bounded copy chunks. */
func copyContentContext(ctx context.Context, destination io.Writer, source io.Reader) (int64, error) {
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

/* hashFileContent hashes one regular file and verifies its expected size. */
func hashFileContent(ctx context.Context, destination io.Writer, source io.Reader, name string, size int64) error {
	count, err := copyContentContext(ctx, destination, source)
	if err != nil {
		return err
	}
	if count != size {
		return fmt.Errorf("content %s changed while hashing", name)
	}
	return nil
}

/* digestValue frames each metadata field to avoid ambiguous concatenation. */
func digestValue(h hash.Hash, value string) {
	binary.Write(h, binary.BigEndian, uint64(len(value)))
	io.WriteString(h, value)
}

/* ContentDigest identifies sorted paths, file bytes/modes and relative links. */
func ContentDigest(ctx context.Context, root *os.Root) (string, error) {
	h := sha256.New()
	err := fs.WalkDir(root.FS(), ".", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if name == "." {
			return nil
		}
		info, err := root.Lstat(name)
		if err != nil {
			return err
		}
		digestValue(h, path.Clean(name))
		switch {
		case info.IsDir():
			digestValue(h, "directory")
		case info.Mode().IsRegular():
			digestValue(h, "file")
			binary.Write(h, binary.BigEndian, uint32(info.Mode().Perm()))
			binary.Write(h, binary.BigEndian, uint64(info.Size()))
			f, err := openContentFile(root, name)
			if err != nil {
				return err
			}
			hashErr := hashFileContent(ctx, h, f, name, info.Size())
			return errors.Join(hashErr, f.Close())
		case info.Mode()&os.ModeSymlink != 0:
			target, err := root.Readlink(name)
			if err != nil {
				return err
			}
			if _, err := root.Stat(name); err != nil {
				return err
			}
			digestValue(h, "link")
			digestValue(h, target)
		default:
			return fmt.Errorf("content %s is not a supported resource", name)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

/* ReadManifest reads bounded rooted bytes and validates compatibility/resources. */
func ReadManifest(root *os.Root, hostVersion string) (Manifest, error) {
	var manifest Manifest
	f, err := openContentFile(root, ManifestFile)
	if err != nil {
		return manifest, err
	}
	raw, readErr := io.ReadAll(io.LimitReader(f, MaxManifestBytes+1))
	if err := errors.Join(readErr, f.Close()); err != nil {
		return manifest, err
	}
	manifest, err = ParseManifest(raw)
	if err != nil {
		return manifest, err
	}
	if err := manifest.Validate(hostVersion); err != nil {
		return manifest, err
	}
	return manifest, ValidateResources(root, manifest)
}
