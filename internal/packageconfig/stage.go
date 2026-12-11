package packageconfig

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

/* Stage owns temporary installation content created under a locked scope. */
type Stage struct {
	/* Root is the opened private staging directory. */
	Root *os.Root
	/* StorageIdentity identifies the host storage excluded from source snapshots. */
	StorageIdentity os.FileInfo
	/* Retain prevents deletion when process cleanup has unresolved ownership. */
	Retain    bool
	parent    *os.Root
	name      string
	owner     *Transaction
	closeOnce sync.Once
	closeErr  error
}

/* NewStage creates an exclusive owned directory while its scope is locked. */
func (t *Transaction) NewStage() (*Stage, error) {
	if err := t.ctx.Err(); err != nil {
		return nil, err
	}
	identity, err := t.root.Stat(".")
	if err != nil {
		return nil, err
	}
	parent, err := openDirectory(t.root, "package-staging", true)
	if err != nil {
		return nil, err
	}
	name := rand.Text()
	if err := parent.Mkdir(name, 0700); err != nil {
		parent.Close()
		return nil, err
	}
	root, err := openDirectory(parent, name, false)
	if err != nil {
		parent.Close()
		return nil, err
	}
	return &Stage{Root: root, StorageIdentity: identity, parent: parent, name: name, owner: t}, nil
}

/* verify confirms that the staging name still denotes its opened authority. */
func (s *Stage) verify() error {
	named, err := s.parent.Lstat(s.name)
	if err != nil {
		return err
	}
	actual, err := s.Root.Stat(".")
	if err != nil {
		return err
	}
	if !named.IsDir() || !os.SameFile(named, actual) {
		return fmt.Errorf("staging directory identity changed")
	}
	return nil
}

/* Close removes only owned staging after verifying its unchanged directory. */
func (s *Stage) Close() error {
	s.closeOnce.Do(func() {
		if !s.Retain {
			s.closeErr = s.verify()
		}
		s.closeErr = errors.Join(s.closeErr, s.Root.Close())
		if !s.Retain && s.closeErr == nil {
			s.closeErr = s.parent.RemoveAll(s.name)
		}
		s.closeErr = errors.Join(s.closeErr, s.parent.Close())
	})
	return s.closeErr
}

/*
Publish atomically moves validated content into a generation without selection.
An existing generation is returned unchanged; the caller must verify its content
digest before reuse. The returned handle belongs to the caller.
*/
func (t *Transaction) Publish(stage *Stage, record Record) (*os.Root, bool, error) {
	if err := t.ctx.Err(); err != nil {
		return nil, false, err
	}
	if stage == nil || stage.owner != t {
		return nil, false, fmt.Errorf("staging belongs to another transaction")
	}
	if err := record.Validate(); err != nil {
		return nil, false, err
	}
	if err := stage.verify(); err != nil {
		return nil, false, err
	}
	content, err := openDirectory(stage.Root, "content", false)
	if err != nil {
		return nil, false, err
	}
	if err := content.Close(); err != nil {
		return nil, false, err
	}
	cache, err := openDirectory(t.root, "package-cache", true)
	if err != nil {
		return nil, false, err
	}
	defer cache.Close()
	owner, err := openDirectory(cache, record.Name, true)
	if err != nil {
		return nil, false, err
	}
	defer owner.Close()
	if _, err := owner.Lstat(record.Generation); err == nil {
		root, err := openDirectory(owner, record.Generation, false)
		return root, true, err
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, false, err
	}
	from := filepath.Join("package-staging", stage.name, "content")
	to := filepath.Join("package-cache", record.Name, record.Generation)
	if err := t.root.Rename(from, to); err != nil {
		return nil, false, err
	}
	if err := syncDirectory(owner); err != nil {
		return nil, false, err
	}
	root, err := openDirectory(owner, record.Generation, false)
	return root, false, err
}
