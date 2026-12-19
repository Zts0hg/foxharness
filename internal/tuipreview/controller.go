package tuipreview

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/Zts0hg/vulpine/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

/* selection identifies the replay position and temporary appearance. */
type selection struct {
	Scene, Step   string
	Theme, Status string
}

type replace struct{ revision string }
type tick uint64
type buildFailure string

type controller struct {
	replacement           string
	exiting               bool
	detailPage            int
	scenes                []tui.PreviewScene
	sel                   selection
	opts                  tui.PreviewOptions
	frame, problem, stale string
	playing               bool
	epoch                 uint64
	menu                  bool
	query                 []rune
	cursor                int
}

func newController(sel selection) *controller {
	scenes := tui.PreviewScenes()
	if sel == (selection{}) {
		sel = selection{scenes[0].ID, scenes[0].Steps[0].ID, tui.PreviewThemes()[0], tui.PreviewStatuslines()[0]}
	}
	return &controller{sel: sel, scenes: scenes}
}

/* Init waits for the terminal to supply physical dimensions. */
func (c *controller) Init() tea.Cmd { return nil }

/* Update routes real input exclusively to preview controls. */
func (c *controller) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		c.detailPage = 0
		c.opts.Width, c.opts.Height = v.Width, v.Height
		c.refresh()
	case tea.FocusMsg, tea.BlurMsg:
		_, c.opts.Blurred = msg.(tea.BlurMsg)
		c.refresh()
	case replace:
		c.replacement = v.revision
		c.pause()
		return c, tea.Quit
	case buildFailure:
		c.detailPage = 0
		c.stale = diagnostic(string(v))
	case tick:
		if c.playing && uint64(v) == c.epoch {
			c.move(1)
			return c, c.schedule()
		}
	case tea.KeyMsg:
		if v.Type == tea.KeyCtrlC || !c.menu && v.Type == tea.KeyRunes && !v.Alt && !v.Paste && string(v.Runes) == "q" {
			c.exiting = true
			return c, tea.Quit
		}
		if c.menu {
			c.menuKey(v)
			return c, nil
		}
		if v.Paste || v.Alt {
			return c, nil
		}
		/* A single read can contain the menu shortcut and the start of its query. */
		if v.Type == tea.KeyRunes && len(v.Runes) > 1 && strings.ContainsRune("/?m", v.Runes[0]) {
			c.control(string(v.Runes[0]))
			v.Runes = v.Runes[1:]
			c.menuKey(v)
			return c, nil
		}
		return c, c.control(v.String())
	}
	return c, nil
}

func (c *controller) current() (tui.PreviewScene, int) {
	for _, s := range c.scenes {
		if s.ID == c.sel.Scene {
			return s, slices.IndexFunc(s.Steps, func(p tui.PreviewStep) bool { return p.ID == c.sel.Step })
		}
	}
	return tui.PreviewScene{}, -1
}

func (c *controller) refresh() {
	if c.opts.Width < 1 || c.opts.Height < 1 {
		return
	}
	c.opts.Theme, c.opts.Status = c.sel.Theme, c.sel.Status
	scene, _ := c.current()
	if scene.ID == "" {
		c.frame = ""
		c.problem = diagnostic("missing scene " + c.sel.Scene + " · / choose another")
		c.pause()
		return
	}
	frame, err := scene.Render(c.sel.Step, c.opts)
	c.frame, c.problem = frame, ""
	if err != nil {
		c.problem = diagnostic(err.Error())
		c.pause()
	}
}

func (c *controller) pause() { c.epoch++; c.playing = false }

func (c *controller) move(delta int) {
	s, i := c.current()
	if i >= 0 && i+delta >= 0 && i+delta < len(s.Steps) {
		c.sel.Step = s.Steps[i+delta].ID
		c.refresh()
	}
}

func (c *controller) schedule() tea.Cmd {
	s, i := c.current()
	if i < 0 || i == len(s.Steps)-1 || c.problem != "" {
		c.pause()
		return nil
	}
	c.playing = true
	id := tick(c.epoch)
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return id })
}

func (c *controller) control(key string) tea.Cmd {
	switch key {
	case "/", "?", "m":
		c.pause()
		c.menu, c.cursor, c.query = true, 0, nil
		c.detailPage = 0
		for i, row := range c.rows() {
			if row.value == c.sel {
				c.cursor = i
				break
			}
		}
	case "left", "right":
		c.pause()
		if key == "left" {
			c.move(-1)
		} else {
			c.move(1)
		}
	case " ":
		wasPlaying := c.playing
		c.pause()
		if !wasPlaying {
			return c.schedule()
		}
	case "r":
		c.pause()
		s, _ := c.current()
		if len(s.Steps) > 0 {
			c.sel.Step = s.Steps[0].ID
			c.refresh()
			return c.schedule()
		}
	}
	return nil
}

/* View leaves every terminal cell to the product except during navigation or an error. */
func (c *controller) View() string {
	if c.menu {
		return c.menuView()
	}
	notices := c.notices()
	if len(notices) == 0 {
		return c.frame
	}
	lines := strings.Split(c.frame, "\n")
	w, h := max(1, c.opts.Width), max(1, c.opts.Height)
	/* Bubble Tea keeps the bottom h lines of an oversized frame. Place notices
	within that same viewport while leaving healthy frames untouched. */
	if len(lines) > h {
		lines = lines[len(lines)-h:]
	}
	if free := h - len(lines); free >= len(notices) {
		details := c.noticeLines(w)
		if len(details) <= free {
			return strings.Join(append(lines, details...), "\n")
		}
		for _, notice := range notices {
			lines = append(lines, ansi.Truncate(notice, w, "…"))
		}
	} else {
		for i, notice := range notices[:min(h, len(notices))] {
			if i == len(lines) {
				lines = append(lines, "")
			}
			lines[i] = ansi.Truncate(notice, w, "…")
		}
	}
	return strings.Join(lines, "\n")
}

func (c *controller) notices() []string {
	var lines []string
	if c.stale != "" {
		lines = append(lines, "STALE · / details · "+c.stale)
	}
	if c.problem != "" {
		lines = append(lines, "Replay · "+c.problem)
	}
	return lines
}

func (c *controller) noticeLines(width int) []string {
	var lines []string
	for _, notice := range c.notices() {
		lines = append(lines, strings.Split(ansi.Hardwrap(notice, width, true), "\n")...)
	}
	return lines
}

func diagnostic(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, ansi.Strip(s))
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 1024 {
		return strings.ToValidUTF8(s[:509], "") + " … " + strings.ToValidUTF8(s[len(s)-510:], "")
	}
	return s
}

/* menuRow binds a searchable label to a full choice, including unchanged preferences. */
type menuRow struct {
	label string
	value selection
}

func (c *controller) rows() []menuRow {
	terms := strings.Fields(strings.ToLower(string(c.query)))
	var exact, preferred, rows []menuRow
	add := func(label string, v selection) {
		text := strings.ToLower(label)
		for _, term := range terms {
			if !strings.Contains(text, term) {
				return
			}
		}
		switch {
		case len(terms) == 2 && v.Scene == terms[0] && v.Step == terms[1], len(terms) == 1 && v.Scene+"/"+v.Step == terms[0]:
			exact = append(exact, menuRow{label, v})
		case len(terms) > 0 && v.Scene == terms[0]:
			preferred = append(preferred, menuRow{label, v})
		default:
			rows = append(rows, menuRow{label, v})
		}
	}
	for _, s := range c.scenes {
		for i, p := range s.Steps {
			v := c.sel
			v.Scene, v.Step = s.ID, p.ID
			kind := "Still"
			if len(s.Steps) > 1 {
				kind = fmt.Sprintf("Play %d/%d", i+1, len(s.Steps))
			}
			add(fmt.Sprintf("%s  %s/%s · %s · %s", kind, s.ID, p.ID, p.Title, s.Title), v)
		}
	}
	for _, name := range tui.PreviewThemes() {
		v := c.sel
		v.Theme = name
		add("Theme · "+name, v)
	}
	for _, name := range tui.PreviewStatuslines() {
		v := c.sel
		v.Status = name
		add("Status line · "+name, v)
	}
	return append(append(exact, preferred...), rows...)
}

func (c *controller) menuKey(k tea.KeyMsg) {
	if k.Type == tea.KeyPgUp || k.Type == tea.KeyPgDown {
		h := max(1, c.opts.Height)
		pages := (len(c.noticeLines(max(1, c.opts.Width))) + h - 1) / h
		if k.Type == tea.KeyPgUp {
			c.detailPage = max(0, c.detailPage-1)
		} else {
			c.detailPage = min(pages, c.detailPage+1)
		}
		return
	}
	c.detailPage = 0
	rows := c.rows()
	n := len(rows)
	switch k.Type {
	case tea.KeyEsc:
		c.menu = false
	case tea.KeyEnter:
		if c.cursor < n {
			c.sel = rows[c.cursor].value
			c.menu = false
			c.refresh()
		}
	case tea.KeyUp, tea.KeyDown:
		if n > 0 {
			delta := 1
			if k.Type == tea.KeyUp {
				delta = -1
			}
			c.cursor = (c.cursor + delta + n) % n
		}
	case tea.KeyCtrlU:
		c.query = nil
		c.cursor = 0
	case tea.KeyBackspace, tea.KeyCtrlH:
		if len(c.query) > 0 {
			c.query = c.query[:len(c.query)-1]
		}
		c.cursor = 0
	case tea.KeyRunes, tea.KeySpace:
		runes := k.Runes
		if k.Type == tea.KeySpace {
			runes = []rune{' '}
		}
		for _, r := range runes {
			if unicode.IsPrint(r) && len(c.query) < 128 {
				c.query = append(c.query, r)
			}
		}
		c.cursor = 0
	}
}

func (c *controller) menuView() string {
	w, h := max(1, c.opts.Width), max(1, c.opts.Height)
	rows := c.rows()
	details := c.noticeLines(w)
	if c.detailPage > 0 && len(details) > 0 {
		start := min((c.detailPage-1)*h, (len(details)-1)/h*h)
		return strings.Join(details[start:min(start+h, len(details))], "\n")
	}
	lines := []string{fmt.Sprintf("%d×%d  %s/%s  ·  %s  ·  %s  ·  Vulpine preview", w, h, c.sel.Scene, c.sel.Step, c.sel.Theme, c.sel.Status)}
	if h >= 7 && len(details) == 0 {
		lines = append(lines, "↑↓ choose · enter select · esc close · ctrl+u clear",
			"←→ step · space play/pause · r restart · / menu · q quit")
	}
	if h >= 3 {
		search := fmt.Sprintf("Search (%d) > ", len(rows))
		if w < 30 {
			search = "/ "
		}
		lines = append(lines, search+string(c.query)+"▏")
	}
	if len(details) > 0 {
		available := max(0, h-len(lines)-1)
		if len(details) > available && available > 0 {
			lines = append(lines, details[:available-1]...)
			lines = append(lines, "PgDn · more details")
		} else {
			lines = append(lines, details[:min(len(details), available)]...)
		}
	}
	room := max(1, h-len(lines))
	start := min(max(0, c.cursor-room/2), max(0, len(rows)-room))
	if len(rows) == 0 {
		lines = append(lines, "  No matches")
	}
	for i := start; i < min(len(rows), start+room); i++ {
		prefix := "  "
		if i == c.cursor {
			prefix = "❯ "
		}
		lines = append(lines, prefix+rows[i].label)
	}
	lines = lines[:min(h, len(lines))]
	for i := range lines {
		lines[i] = ansi.Truncate(lines[i], w, "…")
	}
	return strings.Join(lines, "\n")
}
