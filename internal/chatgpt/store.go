/* Package chatgpt implements local authorization for ChatGPT plan usage. */
package chatgpt

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

const (
	maxStore    = 4 << 20
	storeFormat = "Vulpine-ChatGPT-Store-v1"
	storePrefix = `{"Format":"` + storeFormat + `",`
)

/* Client keeps account credentials private to the current user. */
type Client struct {
	home      string
	transport http.RoundTripper
}

/* New binds a client to an explicit user home. */
func New(home string) *Client { return &Client{home: home} }

/* Account identifies a saved registration without exposing renewable credentials. */
type Account struct {
	ID, Label string
	SignedIn  bool
}

type record struct {
	ID, Subject, Email, Access, Refresh, Scope string
	Expires                                    int64
	Generation                                 uint64
}
type database struct {
	// Keep Format first so a direct copy is identifiable before any secrets.
	Format   string
	Host     string
	Accounts map[string]record
}

/* Accounts lists independent workspace registrations in stable order. */
func (c *Client) Accounts(ctx context.Context) ([]Account, error) {
	d, err := c.read(ctx)
	if err != nil {
		return nil, err
	}
	var result []Account
	for _, a := range d.Accounts {
		result = append(result, a.summary())
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}

/* summary uses the issued identifier to distinguish identical emails. */
func (a record) summary() Account {
	return Account{ID: a.ID, Label: strings.TrimSpace(a.Email + " " + a.ID), SignedIn: a.Access != "" && allowed(a.Scope)}
}

/* read returns a snapshot, creating a stable host identity on first access. */
func (c *Client) read(ctx context.Context) (d database, err error) {
	err = c.transaction(ctx, func(current *database) (bool, error) { d = *current; return false, nil })
	return
}

/* save rejects a stale result after a competing login or sign-out. */
func (c *Client) save(ctx context.Context, a record, generation uint64) error {
	return c.transaction(ctx, func(d *database) (bool, error) {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		prev := d.Accounts[a.ID]
		if prev.Generation != generation || (prev.Subject != "" && prev.Subject != a.Subject) {
			return false, errors.New("ChatGPT account changed, please sign in again")
		}
		a.Generation = generation + 1
		d.Accounts[a.ID] = a
		return true, nil
	})
}

/* privateRoot opens a private child beneath the user home without following links. */
func (c *Client) privateRoot() (*os.Root, error) {
	if !filepath.IsAbs(c.home) {
		return nil, errors.New("ChatGPT requires a user home")
	}
	root, err := os.OpenRoot(c.home)
	if err != nil {
		return nil, err
	}
	for _, name := range []string{".vulpine", "chatgpt"} {
		if err := root.Mkdir(name, 0700); err != nil && !errors.Is(err, os.ErrExist) {
			root.Close()
			return nil, err
		}
		info, err := root.Lstat(name)
		if err != nil || !info.IsDir() || !owned(info) || (name == "chatgpt" && runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0) {
			root.Close()
			return nil, errors.New("unsafe ChatGPT directory, use a private directory with mode 0700")
		}
		next, err := root.OpenRoot(name)
		root.Close()
		if err != nil {
			return nil, err
		}
		actual, err := next.Stat(".")
		if err != nil || !os.SameFile(info, actual) {
			next.Close()
			return nil, errors.New("ChatGPT directory changed")
		}
		root = next
	}
	return root, nil
}

/* openPrivate verifies both the rooted name and the handle actually opened. */
func openPrivate(root *os.Root, name string, create bool) (*os.File, error) {
	if create {
		f, err := root.OpenFile(name, os.O_CREATE|os.O_RDWR|os.O_EXCL, 0600)
		if !errors.Is(err, os.ErrExist) {
			return f, err
		}
	}
	meta, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !meta.Mode().IsRegular() || (runtime.GOOS != "windows" && meta.Mode().Perm()&0077 != 0) {
		return nil, errors.New("unsafe ChatGPT credentials, use a private regular file with mode 0600")
	}
	f, err := root.OpenFile(name, os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	got, err := f.Stat()
	if err != nil || !os.SameFile(meta, got) || !owned(got) || !singleLink(f, got) {
		f.Close()
		return nil, errors.New("ChatGPT credential file changed")
	}
	return f, nil
}

/* transaction holds a separate OS lock across read, rotation and atomic replacement. */
func (c *Client) transaction(ctx context.Context, fn func(*database) (bool, error)) error {
	root, err := c.privateRoot()
	if err != nil {
		return err
	}
	defer root.Close()
	lock, err := openPrivate(root, "accounts.lock", true)
	if err != nil {
		return err
	}
	defer lock.Close()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		ok, err := tryFileLock(lock, false)
		if err != nil {
			return err
		}
		if ok {
			break
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(15 * time.Millisecond):
		}
	}
	const name = "accounts.json"
	d := database{}
	f, err := openPrivate(root, name, false)
	fresh := errors.Is(err, os.ErrNotExist)
	if fresh {
		b := make([]byte, 16)
		rand.Read(b)
		b[6] = b[6]&15 | 64
		b[8] = b[8]&63 | 128
		d.Host = fmt.Sprintf("urn:uuid:%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
		d.Accounts = map[string]record{}
	} else if err != nil {
		return err
	} else {
		data, err := io.ReadAll(io.LimitReader(f, maxStore+1))
		f.Close()
		if err != nil || len(data) > maxStore {
			return errors.New("cannot read ChatGPT account store")
		}
		data, err = protectStore(data, false)
		/* Only use stores with the exact prefix recognized by the output guard.
		   A read-only transaction can leave the original bytes in use indefinitely. */
		if err != nil {
			return errors.New("cannot open the protected ChatGPT account store")
		}
		if !bytes.HasPrefix(data, []byte(storePrefix)) {
			return errors.New("unsupported ChatGPT account store. Move the accounts.json file to a secure location and run vulpine config login")
		}
		if json.Unmarshal(data, &d) != nil || d.Format != storeFormat || d.Accounts == nil || d.Host == "" {
			return errors.New("invalid ChatGPT account store")
		}
		for id, a := range d.Accounts {
			if !validID(id) || !printable(a.Email) || id != a.ID || a.Subject == "" {
				return errors.New("invalid ChatGPT registration")
			}
		}
	}
	changed, err := fn(&d)
	if err != nil || (!fresh && !changed) {
		return err
	}
	d.Format = storeFormat
	data, err := json.Marshal(d)
	if err != nil {
		return err
	}
	data, err = protectStore(data, true)
	if err != nil {
		return err
	}
	if len(data) > maxStore {
		return errors.New("ChatGPT account store exceeds size limit")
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
