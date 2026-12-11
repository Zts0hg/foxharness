//go:build !unix

package packageconfig

import (
	"errors"
	"os"
)

/* syncDirectory relies on already-flushed content where directory sync is unavailable. */
func syncDirectory(root *os.Root) error { return nil }

/* syncSelection flushes the renamed file where directory sync is unavailable. */
func syncSelection(root *os.Root) error {
	f, err := openStoreFile(root, "packages.json", os.O_RDWR)
	if err != nil {
		return err
	}
	return errors.Join(f.Sync(), f.Close())
}
