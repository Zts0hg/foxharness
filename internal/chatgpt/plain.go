//go:build !windows

package chatgpt

/* protectStore relies on the owner-only file and directory permissions on Unix. */
func protectStore(data []byte, _ bool) ([]byte, error) { return data, nil }
