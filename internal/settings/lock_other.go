//go:build !darwin && !dragonfly && !freebsd && !illumos && !linux && !netbsd && !openbsd && !solaris && !windows

package settings

import (
	"os"
	"path/filepath"
)

type reservation string

/* Close releases the exclusive name on platforms without flock. */
func (r reservation) Close() error { return os.Remove(string(r)) }

/* lockSettings serializes publication using exclusive creation. */
func lockSettings(dir string) (reservation, error) {
	path := filepath.Join(dir, ".settings.lock")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if err != nil {
		return "", err
	}
	f.Close()
	return reservation(path), nil
}
