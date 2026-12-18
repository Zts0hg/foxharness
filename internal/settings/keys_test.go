package settings

import (
	"github.com/Zts0hg/vulpine/internal/llmconfig"
	"github.com/Zts0hg/vulpine/internal/privatefile"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

/* rotatingKeyRoot swaps the file at a precise point in the read. */
type rotatingKeyRoot struct {
	*os.Root
	before  bool
	swapped bool
}

/* OpenFile forces one atomic replacement on the chosen side of open. */
func (r *rotatingKeyRoot) OpenFile(name string, flag int, perm os.FileMode) (*os.File, error) {
	if r.swapped {
		return r.Root.OpenFile(name, flag, perm)
	}
	r.swapped = true
	if r.before {
		if e := r.Rename("next", name); e != nil {
			return nil, e
		}
	}
	f, e := r.Root.OpenFile(name, flag, perm)
	if e == nil && !r.before {
		if e = r.Rename("next", name); e != nil {
			f.Close()
			return nil, e
		}
	}
	return f, e
}

/* TestVaultRotation keeps a valid credential readable across atomic file replacement. */
func TestVaultRotation(t *testing.T) {
	for _, before := range []bool{true, false} {
		h := t.TempDir()
		root, e := os.OpenRoot(h)
		if e != nil {
			t.Fatal(e)
		}
		defer root.Close()
		for _, name := range []string{"keys.json", "next"} {
			if e := os.WriteFile(filepath.Join(h, name), []byte("shared"), 0600); e != nil {
				t.Fatal(e)
			}
		}
		f, e := openKeyFile(&rotatingKeyRoot{Root: root, before: before}, "keys.json")
		if e != nil {
			t.Error("unrelated rotation lost valid key", before, e)
			continue
		}
		f.Close()
	}
}

/* TestBrokenSettingsLink preserves an existing directory entry with a missing target. */
func TestBrokenSettingsLink(t *testing.T) {
	home := t.TempDir()
	cfg, e := LoadStrict(home)
	if e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(home, ".vulpine", "settings.json")
	if e = os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		t.Fatal(e)
	}
	if e = os.Symlink("missing", path); e != nil {
		t.Skip(e)
	}
	if _, e = LoadStrict(home); e == nil {
		t.Error("dangling link read as absent")
	}
	if e = Save(home, cfg); e == nil {
		t.Error("dangling link overwritten")
	}
	if v, e := os.Readlink(path); e != nil || v != "missing" {
		t.Error("link changed")
	}
}

/* TestStrictText protects stored text and known nested values from lossy JSON decoding. */
func TestStrictText(t *testing.T) {
	h := t.TempDir()
	dir := filepath.Join(h, ".vulpine")
	if e := os.MkdirAll(filepath.Join(dir, "credentials"), 0700); e != nil {
		t.Fatal(e)
	}
	file := filepath.Join(dir, "settings.json")
	for _, raw := range []string{
		`{"tui":{"theme":"a` + string([]byte{255}) + `b"}}`,
		`{"tui":{"theme":"\ud800"}}`,
		`{"tui":{"permissions":{"mode":null}}}`,
		`{"tui":{"permissions":{"full_access_warning_remembered":null}}}`,
		`{"llm":{"effort":{"openai":null}}}`,
		`{"llm":{"providers":{"demo":{"model":null}}}}`,
	} {
		if e := os.WriteFile(file, []byte(raw), 0600); e != nil {
			t.Fatal(e)
		}
		if _, e := LoadStrict(h); e == nil {
			t.Error("accepted invalid settings", raw)
		}
	}
	valid := `{"future":{"data":null},"tui":{"theme":"中文\ud83e\udd8a","statusline":"model git","permissions":{"mode":"default"}},"llm":{"providers":{"demo":{}}}}`
	if e := os.WriteFile(file, []byte(valid), 0600); e != nil {
		t.Fatal(e)
	}
	if s, e := LoadStrict(h); e != nil || s.TUI.Theme != "中文\U0001f98a" {
		t.Fatal("lost valid text or unknown fields", e)
	}
	path := filepath.Join(dir, "credentials", "keys.json")
	raw := privatefile.KeyHeader + `"Keys":{"a":{"Protocol":"openai","Endpoint":"https://localhost","Key":"` + string([]byte{255}) + `"}}}`
	b, e := protectKeys([]byte(raw), true)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(path, b, 0600); e != nil {
		t.Fatal(e)
	}
	if e = RemoveKey(h, "a"); e == nil {
		t.Error("rewrote damaged credential file")
	}
	if after, e := os.ReadFile(path); e != nil || string(after) != string(b) {
		t.Error("credential bytes changed")
	}
}

/* TestDuplicateCredentials rejects two competing maps before reading or replacing a key. */
func TestDuplicateCredentials(t *testing.T) {
	h := t.TempDir()
	dir := filepath.Join(h, ".vulpine", "credentials")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "keys.json")
	data, err := protectKeys([]byte(privatefile.KeyHeader+`"Keys":{"a":{"Protocol":"openai","Endpoint":"https://localhost","Key":"old"}},"Keys":{}}`), true)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadKey(h, "a", llmconfig.Profile{Protocol: "openai", BaseURL: "https://localhost"}); err == nil {
		t.Error("accepted hidden key")
	}
	if err := RemoveKey(h, "a"); err == nil {
		t.Error("rewrote ambiguous credential file")
	}
	if after, err := os.ReadFile(path); err != nil || string(after) != string(data) {
		t.Fatal("changed credentials", err)
	}
}

/* TestSettingsShape checks both parsing and the absence-versus-empty conflict. */
func TestSettingsShape(t *testing.T) {
	h := t.TempDir()
	cfg, e := LoadStrict(h)
	if e != nil {
		t.Fatal(e)
	}
	dir := filepath.Join(h, ".vulpine")
	if e = os.MkdirAll(dir, 0700); e != nil {
		t.Fatal(e)
	}
	file := filepath.Join(dir, "settings.json")
	for _, input := range []string{`{"tui":"corrupt"}`, `{"tui":{"statusline":["model",null]}}`, `{"tui":{"permissions":[]}}`, `{"tui":{"theme":3}}`, `{"tui":{"statusline":{}}}`} {
		if e = os.WriteFile(file, []byte(input), 0600); e != nil {
			t.Fatal(e)
		}
		if _, e = LoadStrict(h); e == nil {
			t.Error("accepted malformed TUI", input)
		}
	}
	if e = os.WriteFile(file, nil, 0600); e != nil {
		t.Fatal(e)
	}
	p := llmconfig.Profile{Protocol: "openai", Model: "x", BaseURL: "https://localhost"}
	if _, e = SaveLogin(h, cfg, "x", p, "fixture"); e == nil {
		t.Error("published over a new empty file")
	}
	if b, e := os.ReadFile(file); e != nil || len(b) != 0 {
		t.Error("empty file was replaced")
	}
}

/* TestConcurrentVaultReads verifies that a slow reader cannot displace another login. */
func TestConcurrentVaultReads(t *testing.T) {
	h := t.TempDir()
	p := llmconfig.Profile{Protocol: "openai", BaseURL: "https://localhost"}
	id, e := StoreKey(h, p, "key")
	if e != nil {
		t.Fatal(e)
	}
	e = keyTransaction(h, false, func(map[string]storedKey) error {
		if k, e := ReadKey(h, id, p); e != nil || k != "key" {
			t.Error("concurrent read failed", e)
		}
		if ids, e := StoredKeyIDs(h); e != nil || len(ids) != 1 {
			t.Error("concurrent listing failed", e)
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
}

/* TestMalformedVault preserves existing but structurally invalid records. */
func TestMalformedVault(t *testing.T) {
	for _, payload := range []string{privatefile.KeyHeader + `"Keeys":{"x":{}}}`, privatefile.KeyHeader + `"Keys":{"x":{}}}`} {
		h := t.TempDir()
		d := filepath.Join(h, ".vulpine", "credentials")
		if e := os.MkdirAll(d, 0700); e != nil {
			t.Fatal(e)
		}
		data, e := protectKeys([]byte(payload), true)
		if e != nil {
			t.Fatal(e)
		}
		path := filepath.Join(d, "keys.json")
		if e = os.WriteFile(path, data, 0600); e != nil {
			t.Fatal(e)
		}
		if _, e = StoreKey(h, llmconfig.Profile{Protocol: "openai", BaseURL: "https://example.invalid"}, "new"); e == nil {
			t.Error("accepted damaged vault")
		}
		got, e := os.ReadFile(path)
		if e != nil || string(got) != string(data) {
			t.Error("damaged input replaced", e)
		}
	}
}

/* TestTUISettingsAliases checks permission stability across an unrelated login. */
func TestTUISettingsAliases(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".vulpine")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "settings.json")
	for _, raw := range []string{
		`{"tui":{"theme":3},"TUI":{}}`,
		`{"tui":{"permission_mode":"full_access","full_access_warning_acknowledged":true},"TUI":{}}`,
		`{"tui":{"permissions":{"mode":"full_access","MODE":"ask","full_access_warning_remembered":true}}}`,
	} {
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadStrict(home); err == nil {
			t.Errorf("accepted ambiguous settings %s", raw)
		}
	}
	raw := `{"tUi":{"theme":"dark","permission_mode":"ask","future":42}}`
	if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadStrict(home)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = SaveLogin(home, cfg, "local", llmconfig.Profile{Protocol: "openai", Auth: "none", Model: "model"}, ""); err != nil {
		t.Fatal(err)
	}
	stored, err := LoadStrict(home)
	if err != nil {
		t.Fatal(err)
	}
	if stored.TUI.Theme != "dark" || stored.TUI.Permissions.Mode != "ask" || !strings.Contains(string(stored.raw), `"future": 42`) || strings.Contains(string(stored.raw), `"tui":`) {
		t.Error("login lost or split TUI settings")
	}
	stored.TUI.Theme = "light"
	if err = Save(home, stored); err != nil {
		t.Fatal(err)
	}
	if changed, err := LoadStrict(home); err != nil || changed.TUI.Theme != "light" {
		t.Errorf("preference not saved: %v", err)
	}
}

/* TestTUIExtensionRoundTrip covers case-sensitive map keys next to typed legacy permissions. */
func TestTUIExtensionRoundTrip(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".vulpine")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "settings.json")
	for _, name := range []string{"Theme", "STATUSLINE", "Permission_Mode", "FULL_ACCESS_WARNING_ACKNOWLEDGED", "Permissions"} {
		t.Run(name, func(t *testing.T) {
			raw := `{"tui":{"` + name + `":"extension","permissions":{"MODE":"ask","full_access_warning_remembered":true}}}`
			if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
				t.Fatal(err)
			}
			cfg, err := LoadStrict(home)
			if err != nil {
				t.Fatal(err)
			}
			check := func() *Settings {
				t.Helper()
				saved, err := LoadStrict(home)
				if err != nil {
					t.Fatal(err)
				}
				if saved.TUI.Permissions.Mode != "ask" || !saved.TUI.Permissions.FullAccessWarningRemembered || !strings.Contains(string(saved.raw), `"`+name+`": "extension"`) {
					t.Fatal("lost permissions or unrelated extension")
				}
				return saved
			}
			if _, err = SaveLogin(home, cfg, "local", llmconfig.Profile{Protocol: "openai", Auth: "none", Model: "model"}, ""); err != nil {
				t.Fatal(err)
			}
			cfg = check()
			cfg.TUI.Theme = "dark"
			cfg.TUI.Statusline = []string{"project"}
			if err = Save(home, cfg); err != nil {
				t.Fatal(err)
			}
			if saved := check(); saved.TUI.Theme != "dark" || strings.Join(saved.TUI.Statusline, ",") != "project" {
				t.Fatal("lost preferences")
			}
		})
	}
}
