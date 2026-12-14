package packageconfig

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/Zts0hg/foxharness/agent"
)

/* ErrUnverifiedProject distinguishes a shared project record from a local installation. */
var ErrUnverifiedProject = errors.New("project package is not installed for this user and project; install it explicitly from a trusted source")

/*
projectReceipts binds local authorization to the opened home and the canonical
project path. A shared project may carry matching records and content but
cannot supply a receipt. Only a successful explicit selection authorizes use.
*/
type projectReceipts struct {
	home    *os.Root
	project string
}

/* receipts returns nil for the user store, which is already private to this home. */
func (s *Stores) receipts(scope agent.Scope) *projectReceipts {
	if scope != agent.ScopeProject {
		return nil
	}
	return &projectReceipts{home: s.user, project: s.projectPath}
}

/* generation opens the local evidence for a single project generation under the scope lock. */
func (p *projectReceipts) generation(name, digest string, create bool) (*os.Root, error) {
	home, err := openDirectory(p.home, ".foxharness", create)
	if err != nil {
		return nil, err
	}
	defer home.Close()
	receipts, err := openDirectory(home, "package-receipts", create)
	if err != nil {
		return nil, err
	}
	defer receipts.Close()
	h := sha256.New()
	for _, part := range []string{p.project, name, digest} {
		digestValue(h, part)
	}
	return openDirectory(receipts, hex.EncodeToString(h.Sum(nil)), create)
}

/* receiptName binds the record, including source and revision, without storing its values in the home. */
func receiptName(record Record) string {
	raw, _ := json.Marshal(record)
	return fmt.Sprintf("%x", sha256.Sum256(raw))
}

/* verify requires the exact locally installed record before trusting any project-provided source or content. */
func (p *projectReceipts) verify(record Record) error {
	if p == nil {
		return nil
	}
	dir, err := p.generation(record.Name, record.Generation, false)
	if err == nil {
		defer dir.Close()
		var info os.FileInfo
		info, err = dir.Lstat(receiptName(record))
		if err == nil && (!info.Mode().IsRegular() || info.Size() != 0) {
			return fmt.Errorf("invalid project package receipt")
		}
	}
	if errors.Is(err, os.ErrNotExist) {
		return ErrUnverifiedProject
	}
	return err
}

/*
commit prepares home receipts before the project selection rename. Other
readers are excluded by the project lock. Failed publication rolls back only
new markers, retaining the last installed record even for same-content updates.
*/
func (t *Transaction) commit() (committed bool, result error) {
	for _, record := range t.pending {
		dir, err := t.receipts.generation(record.Name, record.Generation, true)
		if err != nil {
			return false, err
		}
		defer func() { result = errors.Join(result, dir.Close()) }()
		marker := receiptName(record)
		f, err := openStoreFile(dir, marker, os.O_CREATE|os.O_EXCL|os.O_WRONLY)
		if errors.Is(err, os.ErrExist) {
			if err := t.receipts.verify(record); err != nil {
				return false, err
			}
			continue
		}
		if err != nil {
			return false, err
		}
		defer func() {
			if !committed {
				result = errors.Join(result, dir.Remove(marker))
			}
		}()
		if err := errors.Join(f.Sync(), f.Close(), syncDirectory(dir)); err != nil {
			return false, err
		}
	}
	if err := t.ctx.Err(); err != nil {
		return false, err
	}
	return writeRecords(t.root, t.document)
}

/* generationMarkers finds the current user's evidence for cleanup, even after selection removal. */
func (p *projectReceipts) generationMarkers(name, digest string) (*os.Root, []string, error) {
	dir, err := p.generation(name, digest, false)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	entries, err := directoryEntries(dir)
	if err != nil {
		return nil, nil, errors.Join(err, dir.Close())
	}
	var markers []string
	for _, entry := range entries {
		if !generationPattern.MatchString(entry.Name()) {
			continue
		}
		info, err := dir.Lstat(entry.Name())
		if err != nil {
			return nil, nil, errors.Join(err, dir.Close())
		}
		if info.Mode().IsRegular() && info.Size() == 0 {
			markers = append(markers, entry.Name())
		}
	}
	if len(markers) == 0 {
		return nil, nil, dir.Close()
	}
	return dir, markers, nil
}
