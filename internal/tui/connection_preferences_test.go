package tui

import (
	"context"
	"github.com/Zts0hg/vulpine/internal/permission"
	"github.com/Zts0hg/vulpine/internal/settings"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

/* TestDamagedPreferences checks every preference publication path. */
func TestDamagedPreferences(t *testing.T) {
	m := Model{homeDir: t.TempDir(), providerProtocol: "openai"}
	path := filepath.Join(m.homeDir, ".vulpine", "settings.json")
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		t.Fatal(e)
	}
	for _, save := range []func() error{m.saveThemeSetting, m.saveStatuslineSetting, func() error { _, err := m.savePermissionSettings("ask", false); return err }, func() error { return m.saveEffortSetting("low") }} {
		if e := os.WriteFile(path, []byte("{"), 0600); e != nil {
			t.Fatal(e)
		}
		if e := save(); e == nil {
			t.Error("accepted damaged settings")
		}
		b, e := os.ReadFile(path)
		if e != nil || string(b) != "{" {
			t.Error("settings overwritten", e)
		}
	}
}

/* TestIndependentPreferences drives two terminals sharing preferences without a model. */
func TestIndependentPreferences(t *testing.T) {
	for _, command := range []string{"/theme mono", "/statusline set theme", "/statusline default"} {
		t.Run(command, func(t *testing.T) {
			home := t.TempDir()
			writeTestFile(t, home, ".vulpine/settings.json", `{"tui":{"permission_mode":"full_access","full_access_warning_acknowledged":true}}`)
			open := func() Model {
				runner := newFakeRunner()
				runner.model = ""
				runner.permissionState = permission.NewState(permission.ModeFullAccess, true)
				return NewModel(t.Context(), runner, Config{HomeDir: home, ConnectionHint: "Use /login", Connections: func(context.Context, ConnectionRequest, func(string)) (ConnectionResult, error) {
					t.Fatal("unexpected model action")
					return ConnectionResult{}, nil
				}})
			}
			run := func(m Model, line string) Model {
				t.Helper()
				m, _ = update(t, m, keyRunes(line))
				m, _ = update(t, m, keyEnter())
				return m
			}
			a, b := open(), open()
			b = run(b, "/permissions ask")
			theme := strings.HasPrefix(command, "/theme")
			if theme {
				run(b, "/statusline set queued")
			} else {
				run(b, "/theme mono")
			}
			before, err := settings.LoadStrict(home)
			if err != nil || before.TUI.Permissions.Mode != "ask" {
				t.Fatal("peer did not save Ask", err)
			}
			after := run(a, command)
			cfg, err := settings.LoadStrict(home)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.TUI.Permissions != before.TUI.Permissions || cfg.TUI.Theme != "mono" {
				t.Error("overwrote unrelated preferences", cfg.TUI)
			}
			want := after.statuslineItems
			if theme {
				want = []string{"queued"}
			}
			if strings.Join(cfg.TUI.Statusline, ",") != strings.Join(want, ",") {
				t.Error("wrong statusline", cfg.TUI.Statusline)
			}
		})
	}
}

/* TestPermissionModePreservesPeerAcknowledgment keeps warning consent independent of mode changes. */
func TestPermissionModePreservesPeerAcknowledgment(t *testing.T) {
	for _, remembered := range []bool{true, false} {
		home := t.TempDir()
		runner := newFakeRunner()
		runner.model = ""
		runner.permissionState = permission.NewState(permission.ModeAsk, !remembered)
		a := NewModel(t.Context(), runner, Config{HomeDir: home, ConnectionHint: "Use /login"})
		peer := settings.PermissionSettings{Mode: "ask", FullAccessWarningRemembered: remembered}
		if err := settings.Save(home, &settings.Settings{TUI: settings.TUISettings{Permissions: peer}}); err != nil {
			t.Fatal(err)
		}
		a, _ = update(t, a, keyRunes("/permissions approve"))
		a, _ = update(t, a, keyEnter())
		cfg, err := settings.LoadStrict(home)
		if err != nil || cfg.TUI.Permissions.Mode != "approve" || cfg.TUI.Permissions.FullAccessWarningRemembered != remembered || a.permissionSnapshot.FullAccessRemembered != remembered {
			t.Errorf("mode change lost saved acknowledgment %v: %v", remembered, err)
		}
	}
}
