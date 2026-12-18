/* Package privatefile keeps Vulpine account material out of built-in tools and prompts. */
package privatefile

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

/* ErrPrivate is safe to show to both users and models. */
var ErrPrivate = errors.New("Vulpine account credentials are private")

/* reserved recognizes the entire private tree, including replacement files. */
func reserved(path string) bool {
	p := "/" + strings.ToLower(filepath.ToSlash(filepath.Clean(path))) + "/"
	return strings.Contains(p, "/.vulpine/chatgpt/") || strings.Contains(p, "/.vulpine/credentials/")
}

/* Protected checks direct paths, linked ancestors, and aliases of the current user's store. */
func Protected(path string) bool { return ProtectedAt(path, "") }

/* ProtectedAt also checks the host-selected home, which may be unrelated to the working directory or to the process account's default home. */
func ProtectedAt(path, selectedHome string) bool {
	abs, err := filepath.Abs(path)
	if err != nil || reserved(abs) {
		return true
	}
	// A write may target a file that has not yet been created.
	for parent := abs; ; parent = filepath.Dir(parent) {
		resolved, err := filepath.EvalSymlinks(parent)
		if err == nil {
			if reserved(resolved) {
				return true
			}
			break
		}
		// A dangling link can still create a protected file when opened for writing.
		if info, e := os.Lstat(parent); e == nil && info.Mode()&os.ModeSymlink != 0 {
			return true
		}
		if filepath.Dir(parent) == parent {
			break
		}
	}
	info, err := os.Stat(abs)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	return protectedIdentity(abs, info, selectedHome)
}

/* ProtectedHandle checks the identity observed on a rooted, opened log before reading. */
func ProtectedHandle(path string, info os.FileInfo) bool {
	abs, err := filepath.Abs(path)
	return err != nil || reserved(abs) || protectedIdentity(abs, info, "")
}

/* protectedIdentity matches the opened object even if its original alias has changed. */
func protectedIdentity(abs string, info os.FileInfo, selectedHome string) bool {
	home, _ := os.UserHomeDir()
	if sameStore(info, home) || (selectedHome != home && sameStore(info, selectedHome)) {
		return true
	}
	// Embedded hosts can select a home different from the process's HOME.
	for dir := filepath.Dir(abs); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		if dir != home && sameStore(info, dir) {
			return true
		}
	}
	return false
}

/* sameStore checks hard links without opening any credential contents. */
func sameStore(info os.FileInfo, home string) bool {
	if home == "" {
		return false
	}
	store, err := os.Stat(filepath.Join(home, ".vulpine", "chatgpt", "accounts.json"))
	if err == nil && os.SameFile(info, store) {
		return true
	}
	store, err = os.Stat(filepath.Join(home, ".vulpine", "credentials", "keys.json"))
	return err == nil && os.SameFile(info, store)
}

/* ReadFile rejects both private names and copied account data before prompt assembly. */
func ReadFile(path string) ([]byte, error) {
	if Protected(path) {
		// A dangling link is unsafe for creation, but optional readers need
		// the original missing-file error. Never open a protected target.
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return nil, err
		}
		return nil, ErrPrivate
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if ContainsStore(string(data)) {
		return nil, ErrPrivate
	}
	return data, nil
}
