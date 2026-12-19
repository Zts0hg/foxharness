package tuipreview

import (
	"bytes"
	"errors"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"strconv"
	"strings"
)

const modulePath = "github.com/Zts0hg/vulpine"

/*
Go permits explicit imports of packages omitted by ./... discovery.
Queue only the named package, leaving unrelated hidden trees untouched.
The queue can grow when a package in it imports another such package.
*/
type explicitPackages struct {
	dirs []string
	seen map[string]bool
}

func (p *explicitPackages) discover(body []byte) {
	if !bytes.Contains(body, []byte("/_")) && !bytes.Contains(body, []byte("/.")) &&
		!bytes.Contains(body, []byte("/testdata")) && !bytes.Contains(body, []byte("\\")) {
		return
	}
	parsed, _ := parser.ParseFile(token.NewFileSet(), "", body, parser.ImportsOnly|parser.SkipObjectResolution)
	if parsed == nil {
		return
	}
	for _, imp := range parsed.Imports {
		name, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		dir, ok := strings.CutPrefix(name, modulePath+"/")
		if !ok || !fs.ValidPath(dir) || dir == "." || p.seen[dir] {
			continue
		}
		explicit := false
		for _, seg := range strings.Split(dir, "/") {
			if seg == "vendor" || seg == ".git" || seg == ".vulpine" {
				explicit = false
				break
			}
			if seg == "testdata" || strings.HasPrefix(seg, "_") || strings.HasPrefix(seg, ".") {
				explicit = true
			}
		}
		if explicit {
			if p.seen == nil {
				p.seen = map[string]bool{}
			}
			p.seen[dir] = true
			p.dirs = append(p.dirs, dir)
		}
	}
}

func (p *explicitPackages) visit(root *os.Root, file func(string, fs.DirEntry, error) error) error {
	for i := 0; i < len(p.dirs); i++ {
		dir := p.dirs[i]
		ok, err := sameModule(root, dir)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		entries, err := fs.ReadDir(root.FS(), dir)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				if err := file(path.Join(dir, entry.Name()), entry, nil); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

/* Do not descend through directory links, other worktrees or nested modules. */
func sameModule(root *os.Root, dir string) (bool, error) {
	cur := "."
	for _, seg := range strings.Split(dir, "/") {
		cur = path.Join(cur, seg)
		info, err := root.Lstat(cur)
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if !info.IsDir() {
			return false, nil
		}
		for _, marker := range []string{"go.mod", ".git"} {
			if _, err := root.Lstat(path.Join(cur, marker)); err == nil {
				return false, nil
			} else if !errors.Is(err, fs.ErrNotExist) {
				return false, err
			}
		}
	}
	return true, nil
}
