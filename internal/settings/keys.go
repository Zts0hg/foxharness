package settings

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Zts0hg/vulpine/internal/privatefile"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/Zts0hg/vulpine/internal/llmconfig"
)

const keyFormat = privatefile.KeyFormat
const maxKeyFile = 4 << 20

/* storedKey binds credentials to the endpoint approved during setup. */
type storedKey struct{ Protocol, Endpoint, Key string }

/* keyFile retains a recognizable first field for the private file guard. */
type keyFile struct {
	Format string
	Keys   map[string]storedKey
}

/* privateRoot opens a private child beneath the user home without following links. */
func privateRoot(home string) (*os.Root, error) {
	if !filepath.IsAbs(home) {
		return nil, errors.New("API key requires a user home")
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		return nil, err
	}
	for _, name := range []string{".vulpine", "credentials"} {
		if err := root.Mkdir(name, 0700); err != nil && !errors.Is(err, os.ErrExist) {
			root.Close()
			return nil, err
		}
		info, err := root.Lstat(name)
		if err != nil || !info.IsDir() || !owned(info) || (name == "credentials" && runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0) {
			root.Close()
			return nil, errors.New("unsafe API key directory, use a private directory with mode 0700")
		}
		next, err := root.OpenRoot(name)
		root.Close()
		if err != nil {
			return nil, err
		}
		actual, err := next.Stat(".")
		if err != nil || !os.SameFile(info, actual) {
			next.Close()
			return nil, errors.New("API key directory changed")
		}
		root = next
	}
	return root, nil
}

/* keyReader exposes the two filesystem operations used to validate a credential handle. */
type keyReader interface {
	Lstat(string) (os.FileInfo, error)
	OpenFile(string, int, os.FileMode) (*os.File, error)
}

/* ErrKeyRotation means the vault kept changing before a stable handle could be verified. */
var ErrKeyRotation = errors.New("API key credentials are changing, retry after the update completes")

/* openKeyFile validates each new generation separately and never accepts stale metadata. */
func openKeyFile(root keyReader, name string) (*os.File, error) {
	for attempt := 0; attempt < 8; attempt++ {
		meta, err := root.Lstat(name)
		if err != nil {
			return nil, err
		}
		if !meta.Mode().IsRegular() || !owned(meta) || (runtime.GOOS != "windows" && meta.Mode().Perm()&0077 != 0) {
			return nil, errors.New("unsafe API key credentials, use a private regular file with mode 0600")
		}
		f, err := root.OpenFile(name, os.O_RDONLY, 0)
		if err != nil {
			return nil, err
		}
		got, err := f.Stat()
		if err != nil {
			f.Close()
			return nil, err
		}
		if !os.SameFile(meta, got) {
			f.Close()
			continue
		}
		if !owned(got) || (runtime.GOOS != "windows" && got.Mode().Perm()&0077 != 0) || !singleLink(f, got) {
			f.Close()
			if current, e := root.Lstat(name); e == nil && !os.SameFile(current, meta) {
				continue
			}
			return nil, errors.New("unsafe or multiply linked API key credential file")
		}
		return f, nil
	}
	return nil, ErrKeyRotation
}

/* keyTransaction serializes updates under the settings directory lock. */
func keyTransaction(home string, write bool, change func(map[string]storedKey) error) error {
	root, err := privateRoot(home)
	if err != nil {
		return err
	}
	defer root.Close()
	// Writers replace entire vaults atomically. Readers use one verified file
	// handle and never contend for the writer lock during parallel launches.
	if !write {
		return updateKeys(root, false, change)
	}
	lock, err := lockSettings(filepath.Join(home, ".vulpine"))
	if err != nil {
		return errors.New("credentials busy, retry")
	}
	defer lock.Close()
	return updateKeys(root, write, change)
}

/* updateKeys reads a verified snapshot. Writers hold the settings lock through replacement. */
func updateKeys(root *os.Root, write bool, change func(map[string]storedKey) error) error {
	const name = "keys.json"
	var d keyFile
	f, err := openKeyFile(root, name)
	if err == nil {
		data, err := io.ReadAll(io.LimitReader(f, maxKeyFile+1))
		f.Close()
		if err != nil || len(data) > maxKeyFile {
			return errors.New("cannot read API credentials")
		}
		data, err = protectKeys(data, false)
		if err != nil || !bytes.HasPrefix(data, []byte(privatefile.KeyHeader)) || !credentialFields.valid(data, structFields) || json.Unmarshal(data, &d) != nil || d.Format != keyFormat || d.Keys == nil {
			return errors.New("invalid API credentials file")
		}
		for id, entry := range d.Keys {
			if strings.TrimSpace(id) == "" || strings.TrimSpace(entry.Protocol) == "" || strings.TrimSpace(entry.Endpoint) == "" || strings.TrimSpace(entry.Key) == "" {
				return errors.New("invalid API credential entry")
			}
		}
	} else if errors.Is(err, os.ErrNotExist) {
		d = keyFile{Format: keyFormat, Keys: map[string]storedKey{}}
	} else {
		return err
	}
	if err := change(d.Keys); err != nil || !write {
		return err
	}
	data, err := json.Marshal(d)
	if err != nil {
		return err
	}
	data, err = protectKeys(data, true)
	if err != nil {
		return err
	}
	if len(data) > maxKeyFile {
		return errors.New("API key store exceeds size limit")
	}
	tmp := "pending-" + rand.Text()
	out, err := root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer root.Remove(tmp)
	_, err = out.Write(data)
	if err == nil {
		err = out.Sync()
	}
	closeErr := out.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return root.Rename(tmp, name)
}

/* StoredKeyIDs lists removable references even if profiles have changed or disappeared. */
func StoredKeyIDs(home string) ([]string, error) {
	var ids []string
	err := keyTransaction(home, false, func(keys map[string]storedKey) error {
		for id := range keys {
			ids = append(ids, id)
		}
		return nil
	})
	sort.Strings(ids)
	return ids, err
}

/* SaveLogin publishes a new profile and its optional protected credential with one settings lock. */
func SaveLogin(home string, s *Settings, id string, p llmconfig.Profile, secret string) (string, error) {
	var key *storedKey
	if secret != "" {
		secret = strings.TrimSpace(secret)
		if secret == "" || p.Protocol == "" || p.BaseURL == "" || p.APIKey != "" || p.APIKeyEnv != "" {
			return "", errors.New("invalid stored key profile")
		}
		p.APIKeyRef = rand.Text()
		key = &storedKey{p.Protocol, p.BaseURL, secret}
	}
	if err := SetProvider(s, id, p); err != nil {
		return "", err
	}
	if err := save(home, s, p.APIKeyRef, key); err != nil {
		return "", err
	}
	return p.APIKeyRef, nil
}

/* StoreKey saves an independent credential and returns its opaque reference. */
func StoreKey(home string, profile llmconfig.Profile, secret string) (string, error) {
	secret = strings.TrimSpace(secret)
	if secret == "" || profile.Protocol == "" || profile.BaseURL == "" {
		return "", errors.New("key, protocol and endpoint required")
	}
	id := rand.Text()
	err := keyTransaction(home, true, func(keys map[string]storedKey) error {
		keys[id] = storedKey{profile.Protocol, profile.BaseURL, secret}
		return nil
	})
	if err != nil {
		return "", err
	}
	return id, nil
}

/* ErrMissingKey distinguishes a removed login from a temporarily unreadable file. */
var ErrMissingKey = errors.New("missing API credentials, sign in again")

/* ReadKey rejects stale or redirected references. */
func ReadKey(home, id string, profile llmconfig.Profile) (string, error) {
	var value string
	err := keyTransaction(home, false, func(keys map[string]storedKey) error {
		entry, ok := keys[id]
		if !ok || entry.Key == "" {
			return ErrMissingKey
		}
		protocol := strings.ToLower(strings.TrimSpace(profile.Protocol))
		endpoint := strings.TrimSpace(profile.BaseURL)
		if (protocol != "" && protocol != strings.ToLower(strings.TrimSpace(entry.Protocol))) ||
			(endpoint != "" && endpoint != strings.TrimSpace(entry.Endpoint)) {
			return fmt.Errorf("%w: credential belongs to a different endpoint, sign in again", llmconfig.ErrCredentialConflict)
		}
		if protocol == "" || endpoint == "" {
			return errors.New("both protocol and endpoint are required to use a stored key")
		}
		value = entry.Key
		return nil
	})
	return value, err
}

/* RemoveKey forgets one login without modifying other key sources. */
func RemoveKey(home, id string) error {
	return keyTransaction(home, true, func(keys map[string]storedKey) error {
		if _, ok := keys[id]; !ok {
			return errors.New("API key already removed")
		}
		delete(keys, id)
		return nil
	})
}
