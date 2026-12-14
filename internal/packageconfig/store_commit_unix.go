//go:build unix

package packageconfig

import (
	"errors"
	"os"
)

/* syncSelection persists the directory entry after the selection rename. */
func syncSelection(root *os.Root) error {
	return syncDirectory(root)
}

/* syncDirectory persists an atomic directory-entry publication on Unix. */
func syncDirectory(root *os.Root) error {
	f, err := root.Open(".")
	if err != nil {
		return err
	}
	return errors.Join(f.Sync(), f.Close())
}
