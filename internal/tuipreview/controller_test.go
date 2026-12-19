package tuipreview

import (
	"strings"
	"testing"

	"github.com/Zts0hg/vulpine/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func press(c *controller, k tea.KeyType) tea.Cmd {
	_, cmd := c.Update(tea.KeyMsg{Type: k})
	return cmd
}

func typeText(c *controller, s string) {
	c.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)})
}

func choose(c *controller, q string) {
	typeText(c, "/")
	typeText(c, q)
	press(c, tea.KeyEnter)
}

func example() *controller {
	c := newController(selection{})
	c.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	return c
}

func TestMenuAndPlayback(t *testing.T) {
	t.Run("S2.1", func(t *testing.T) {
		c := example()
		original := c.View()
		if original == "" || original != c.frame {
			t.Fatal("hidden menu altered the TUI")
		}
		typeText(c, "/")
		if !strings.Contains(c.View(), "120×36") || !strings.Contains(c.View(), "Play") {
			t.Fatal(c.View())
		}
		typeText(c, "no-match")
		press(c, tea.KeyEnter)
		if !strings.Contains(c.View(), "No matches") {
			t.Fatal("empty search selected an item")
		}
		press(c, tea.KeyEsc)
		if c.View() != original {
			t.Fatal("menu left chrome")
		}
		choose(c, "APPROVAL highlight")
		if c.sel.Scene != "approval" || c.sel.Step != "highlight" || c.menu || c.View() != c.frame {
			t.Fatal(c.sel)
		}
		typeText(c, "/")
		press(c, tea.KeyDown)
		press(c, tea.KeyEnter)
		if c.sel.Step != "deny" {
			t.Fatal("selection did not follow cursor")
		}
	})
	t.Run("S2.2", func(t *testing.T) {
		c := example()
		choose(c, "tools success")
		want := c.View()
		press(c, tea.KeyLeft)
		if c.sel.Step != "pending" {
			t.Fatal(c.sel)
		}
		press(c, tea.KeyRight)
		if c.View() != want {
			t.Fatal("step not stable")
		}
		if press(c, tea.KeySpace) == nil {
			t.Fatal("no tick")
		}
		old := tick(c.epoch)
		press(c, tea.KeySpace)
		press(c, tea.KeySpace)
		c.Update(old)
		if c.sel.Step != "success" {
			t.Fatal("stale tick advanced playback")
		}
		for range 5 {
			c.Update(tick(c.epoch))
		}
		if c.playing || c.sel.Step != "failure" {
			t.Fatal("did not stop at end")
		}
		typeText(c, "r")
		if c.sel.Step != "prompt" || !c.playing {
			t.Fatal("restart")
		}
		typeText(c, "/")
		if c.playing {
			t.Fatal("menu must pause")
		}
	})
}

func TestAppearanceAndFeedback(t *testing.T) {
	t.Run("S2.3", func(t *testing.T) {
		c := example()
		if c.sel.Theme != "codex" || c.sel.Status != "default" {
			t.Fatal(c.sel)
		}
		choose(c, "theme amber")
		choose(c, "status compact")
		choose(c, "editor cursor")
		typeText(c, "/")
		c.Update(tea.BlurMsg{})
		c.Update(tea.WindowSizeMsg{Width: 77, Height: 27})
		if !strings.Contains(c.View(), "77×27") {
			t.Fatal(c.View())
		}
		press(c, tea.KeyEsc)
		if c.sel.Theme != "amber" || c.sel.Status != "compact" {
			t.Fatal(c.sel)
		}
		for _, s := range tui.PreviewScenes() {
			if s.ID == "editor" {
				frame, err := s.Render("cursor", tui.PreviewOptions{Width: 77, Height: 27, Theme: "amber", Status: "compact", Blurred: true})
				if err != nil || c.View() != frame {
					t.Fatalf("parity: %v", err)
				}
			}
		}
		c.Update(tea.FocusMsg{})
		if c.opts.Blurred {
			t.Fatal("focus not forwarded")
		}
		if example().sel.Theme != "codex" {
			t.Fatal("leaked theme")
		}
	})
	t.Run("S2.4", func(t *testing.T) {
		c := example()
		choose(c, "sidebar focus")
		prior := c.View()
		c.Update(buildFailure("broken\x1b]0;unsafe\a\n" + strings.Repeat("a", 3000)))
		if c.frame != prior || !strings.Contains(c.View(), "STALE") || strings.Contains(c.View(), "\x1b]") || len(c.stale) > 1024 {
			t.Fatal("unsafe or missing diagnostic")
		}
		typeText(c, "/")
		if !strings.Contains(c.View(), "broken") {
			t.Fatal("build failure missing from menu")
		}
		press(c, tea.KeyEsc)
		c.Update(buildFailure(""))
		if c.View() != prior {
			t.Fatal("failed to clear diagnostic")
		}
		c.Update(tea.WindowSizeMsg{Width: 109, Height: 24})
		if !strings.Contains(ansi.Strip(c.View()), "sidebar/focus") {
			t.Fatal("missing replay feedback")
		}
		c.Update(tea.WindowSizeMsg{Width: 110, Height: 24})
		if c.problem != "" || !strings.Contains(c.View(), "MEMORY") {
			t.Fatal(c.problem)
		}
		typeText(c, "/")
		c.Update(tea.WindowSizeMsg{Width: 8, Height: 2})
		for _, line := range strings.Split(c.View(), "\n") {
			if ansi.StringWidth(line) > 8 {
				t.Fatal("menu overflow")
			}
		}
		if press(c, tea.KeyCtrlC) == nil {
			t.Fatal("cannot quit from menu")
		}
	})
}

func TestShortMenuShowsPhysicalSizeAndSelection(t *testing.T) {
	c := example()
	typeText(c, "/")
	c.Update(tea.WindowSizeMsg{Width: 19, Height: 3})
	typeText(c, "login")
	text := c.View()
	if !strings.Contains(text, "19×3") || !strings.Contains(text, "❯") || !strings.Contains(text, "login") {
		t.Fatalf("S2.3: hidden size, search or choice: %s", text)
	}
	c.Update(buildFailure(strings.Repeat("broken ", 100)))
	if !strings.Contains(c.View(), "❯") {
		t.Fatal("stale diagnostic obscured the only choice")
	}
}

func TestGroupedMenu(t *testing.T) {
	for _, shortcut := range []string{"/", "?", "m"} {
		c := example()
		typeText(c, shortcut+"approval")
		press(c, tea.KeySpace)
		typeText(c, "highlight")
		press(c, tea.KeyEnter)
		if c.sel.Scene != "approval" || c.sel.Step != "highlight" || c.playing || c.menu {
			t.Errorf("%s: %+v", shortcut, c.sel)
		}
	}
	c := example()
	for _, k := range []tea.KeyMsg{{Type: tea.KeyRunes, Runes: []rune("/approval"), Paste: true}, {Type: tea.KeyRunes, Runes: []rune("q"), Paste: true}, {Type: tea.KeyRunes, Runes: []rune("m"), Alt: true}} {
		if _, cmd := c.Update(k); cmd != nil || c.menu {
			t.Fatal("paste or modifier activated shortcut")
		}
	}
}

func TestEveryMenuCheckpoint(t *testing.T) {
	c := example()
	for _, s := range c.scenes {
		for _, step := range s.Steps {
			for _, separator := range []string{" ", "/"} {
				query := s.ID + separator + step.ID
				c.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/" + query)})
				press(c, tea.KeyEnter)
				if c.menu || c.sel.Scene != s.ID || c.sel.Step != step.ID || c.problem != "" {
					t.Errorf("%q reached %s/%s · %s", query, c.sel.Scene, c.sel.Step, c.problem)
				}
			}
		}
	}
}

func TestExitWins(t *testing.T) {
	for _, exit := range []tea.KeyMsg{{Type: tea.KeyCtrlC}, {Type: tea.KeyRunes, Runes: []rune("q")}} {
		for _, order := range [][]tea.Msg{{exit, replace{"ready"}}, {replace{"ready"}, exit}} {
			c := example()
			for _, msg := range order {
				c.Update(msg)
			}
			if c.handoff().Revision != "" {
				t.Errorf("relaunch after %v", order)
			}
		}
	}
}

func TestNoticeSpace(t *testing.T) {
	c := example()
	c.Update(tea.WindowSizeMsg{Width: 22, Height: 6})
	choose(c, "login highlight")
	if c.problem == "" || !strings.Contains(c.frame, "Esc") || !strings.Contains(c.View(), c.frame) {
		t.Errorf("lost short frame %q", c.View())
	}
	typeText(c, "/")
	if v := strings.ReplaceAll(c.View(), "\n", ""); !strings.Contains(v, "login/menu") || !strings.Contains(v, "enlarge terminal") {
		t.Errorf("short menu %q", v)
	}
	c.Update(buildFailure(strings.Repeat("syntax ", 100) + "LAST"))
	var pages strings.Builder
	for i := 0; i < 60; i++ {
		page := c.View()
		if len(strings.Split(page, "\n")) > 6 {
			t.Fatal("overflow")
		}
		pages.WriteString(strings.ReplaceAll(page, "\n", ""))
		press(c, tea.KeyPgDown)
	}
	if !strings.Contains(pages.String(), "LAST") || !strings.Contains(pages.String(), "login/menu") {
		t.Error("missing diagnostic details")
	}
	typeText(c, "tools failure")
	press(c, tea.KeyEnter)
	if c.menu || c.sel.Scene != "tools" {
		t.Fatal("could not choose another step")
	}
}

func TestNoticesInTerminalViewport(t *testing.T) {
	for _, id := range []string{"startup empty", "sidebar focus", "queue overflow"} {
		for _, height := range []int{6, 8, 34} {
			c := example()
			choose(c, id)
			c.Update(tea.WindowSizeMsg{Width: 80, Height: height})
			visible := func(text string) {
				t.Helper()
				lines := strings.Split(c.View(), "\n")
				frame := strings.Join(lines[max(0, len(lines)-height):], "\n")
				if !strings.Contains(frame, text) {
					t.Errorf("%s at %d rows: %s invisible in last %d of %d lines", id, height, text, height, len(lines))
				}
			}
			if id == "sidebar focus" {
				visible("Replay")
			}
			c.Update(buildFailure("invalid source"))
			visible("STALE")
			if id == "sidebar focus" {
				visible("Replay")
			}
			c.Update(buildFailure(""))
			if c.problem == "" && c.View() != c.frame {
				t.Error("healthy view changed")
			}
		}
	}
}
