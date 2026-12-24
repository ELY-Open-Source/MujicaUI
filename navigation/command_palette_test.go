package navigation

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/icons"
)

func commandPaletteSample() []Command {
	return []Command{
		{ID: "new", Label: "New document", Group: "File", Icon: icons.Must("file")},
		{ID: "open", Label: "Open recent", Group: "File", Icon: icons.Must("folder")},
		{ID: "theme", Label: "Toggle dark mode", Group: "View", Keywords: []string{"theme", "night"}, Icon: icons.Must("moon")},
		{ID: "zoom", Label: "Zoom in", Group: "View", Icon: icons.Must("zoom-in")},
		{ID: "save", Label: "Save all", Group: "File"},
	}
}

type paletteApp struct {
	open   *ui.Signal[bool]
	ran    []string
	closed int
}

func (a *paletteApp) view() {
	ui.Column().Style(s.Size(s.Fill, s.Fill)).Children(func() {
		ui.Text("Editor")
		CommandPalette(a.open, commandPaletteSample(), CommandPaletteOptions{
			OnAction: func(id string) { a.ran = append(a.ran, id) },
			OnClose:  func() { a.closed++ },
		})
	})
}

func TestCommandPaletteFilter(t *testing.T) {
	ids := func(cs []Command) (out []string) {
		for _, c := range cs {
			out = append(out, c.ID)
		}
		return
	}
	// Groups keep first-appearance order: File's Save joins its group.
	for query, want := range map[string][]string{
		"": {"new", "open", "save", "theme", "zoom"}, "NIGHT": {"theme"}, "file save": {"save"},
	} {
		if got := ids(commandPaletteFilter(commandPaletteSample(), query)); !slices.Equal(got, want) {
			t.Errorf("search %q: %q, want %q", query, got, want)
		}
	}
}

func TestCommandPaletteShortcutSearchRun(t *testing.T) {
	a := &paletteApp{open: ui.NewSignal(false)}
	tt := open(t, 800, 600, a.view)
	tt.Key(ui.Cmd, ui.KeyK)
	if !a.open.Peek() || !tt.HasText("Zoom in") {
		t.Fatalf("Cmd+K did not open: %q", tt.Texts())
	}
	tt.Type("zo")
	if tt.HasText("New document") || !tt.HasText("Zoom in") {
		t.Fatalf("search did not filter: %q", tt.Texts())
	}
	keys(tt, ui.KeyEnter)
	if a.open.Peek() || !slices.Equal(a.ran, []string{"zoom"}) || a.closed != 0 {
		t.Fatalf("Enter: open %v ran %q closed %d", a.open.Peek(), a.ran, a.closed)
	}
	tt.Key(ui.Cmd, ui.KeyK)
	if !tt.HasText("New document") {
		t.Fatal("query not reset on reopen")
	}
	// The last Up wraps to the last command.
	keys(tt, ui.KeyDown, ui.KeyDown, ui.KeyUp, ui.KeyUp, ui.KeyUp, ui.KeyEnter)
	if !slices.Equal(a.ran, []string{"zoom", "zoom"}) {
		t.Fatalf("arrows ran %q", a.ran)
	}
}

func TestCommandPaletteAnnouncesHighlight(t *testing.T) {
	a := &paletteApp{open: ui.NewSignal(true)}
	tt := open(t, 800, 600, a.view)
	keys(tt, ui.KeyDown, ui.KeyDown)
	got := tt.Announcements()
	if len(got) < 2 || got[len(got)-2] != "Open recent" || got[len(got)-1] != "Save all" {
		t.Fatalf("announcements %q", got)
	}
}

func TestCommandPaletteFilterRevealsHighlight(t *testing.T) {
	var cmds []Command
	for i := range 30 {
		cmds = append(cmds, Command{ID: fmt.Sprint(i), Label: fmt.Sprintf("Command %02d", i), Keywords: []string{"royal"}})
	}
	tt := open(t, 800, 600, func() { CommandPalette(ui.NewSignal(true), cmds, CommandPaletteOptions{}) })
	keys(tt, ui.KeyUp) // wraps to the last, scrolling to the bottom
	tt.Frame()
	if r := visible(t, tt, "Command 00"); r.H > 0 {
		t.Fatalf("list did not scroll to the end: first row at %+v", r)
	}
	tt.Type("royal")
	tt.Frame()
	if r := visible(t, tt, "Command 00"); r.H == 0 {
		t.Fatal("highlighted first match is off screen after filtering")
	}
}

func TestCommandPaletteEmptyClickEscape(t *testing.T) {
	a := &paletteApp{open: ui.NewSignal(true)}
	tt := open(t, 800, 600, a.view)
	tt.Type("qqq")
	if !tt.HasText("No matching commands") {
		t.Fatalf("no empty state: %q", tt.Texts())
	}
	keys(tt, ui.KeyEnter)
	if !a.open.Peek() || len(a.ran) != 0 {
		t.Fatal("Enter with no results ran something")
	}
	keys(tt, ui.KeyEscape)
	if a.open.Peek() || a.closed != 1 {
		t.Fatalf("Escape: open %v, OnClose ran %d times", a.open.Peek(), a.closed)
	}
	a.open.Set(true)
	tt.Frame()
	must(t, tt.Click("Open recent"))
	if a.open.Peek() || !slices.Equal(a.ran, []string{"open"}) || a.closed != 1 {
		t.Fatalf("click: open %v ran %q closed %d", a.open.Peek(), a.ran, a.closed)
	}
	a.open.Set(true)
	tt.Frame()
	a.open.Set(false)
	tt.Frame()
	if tt.HasText("Open recent") || a.closed != 1 {
		t.Fatalf("closed by the app: shown %v, OnClose ran %d times", tt.HasText("Open recent"), a.closed)
	}
}

// TestCommandPaletteKeepsTyping presses beside the search box, which keeps the keys.
func TestCommandPaletteKeepsTyping(t *testing.T) {
	for _, label := range []string{"File", "Esc close", "Zoom in"} {
		a := &paletteApp{open: ui.NewSignal(true)}
		tt := open(t, 800, 600, a.view)
		tt.Press(center(t, tt, label), 0)
		tt.Release(center(t, tt, "Esc close"))
		tt.Type("dark")
		keys(tt, ui.KeyDown, ui.KeyEnter)
		if !slices.Equal(a.ran, []string{"theme"}) {
			t.Errorf("typing after a press on %q ran %q", label, a.ran)
		}
	}
}

// TestCommandPaletteRefusesClose sets open again as the user closes it.
func TestCommandPaletteRefusesClose(t *testing.T) {
	shown, asked := ui.NewSignal(true), 0
	tt := open(t, 800, 600, func() {
		CommandPalette(shown, commandPaletteSample(), CommandPaletteOptions{OnClose: func() {
			asked++
			shown.Set(true)
		}})
	})
	keys(tt, ui.KeyEscape, ui.KeyEscape)
	if !shown.Peek() || asked != 2 || !tt.HasText("Zoom in") {
		t.Fatalf("refused close: open %v, asked %d times, texts %q", shown.Peek(), asked, tt.Texts())
	}
}

func TestCommandPalettePointerHighlights(t *testing.T) {
	a := &paletteApp{open: ui.NewSignal(true)}
	tt := open(t, 800, 600, a.view)
	hover(t, tt, "Toggle dark mode")
	keys(tt, ui.KeyEnter)
	if !slices.Equal(a.ran, []string{"theme"}) {
		t.Fatalf("Enter under the pointer ran %q", a.ran)
	}
}

func TestCommandPaletteFollowsCommands(t *testing.T) {
	cmds := ui.NewSignalFunc(commandPaletteSample(), nil)
	ran := ""
	tt := open(t, 800, 600, func() {
		CommandPalette(ui.NewSignal(true), cmds, CommandPaletteOptions{OnAction: func(id string) { ran = id }})
	})
	keys(tt, ui.KeyDown)
	// The highlight stays on its command as one before it goes.
	cmds.Set(commandPaletteSample()[1:])
	tt.Frame()
	if tt.HasText("New document") {
		t.Fatalf("a command that went still shows: %q", tt.Texts())
	}
	keys(tt, ui.KeyEnter)
	if ran != "open" {
		t.Fatalf("Enter ran %q, want open", ran)
	}
}

// TestCommandPaletteIgnoresAHeldKey opens it with Enter, whose repeats must not run a command.
func TestCommandPaletteIgnoresAHeldKey(t *testing.T) {
	a := &paletteApp{open: ui.NewSignal(false)}
	tt := open(t, 800, 600, func() {
		ui.Button("Commands").OnClick(func() { a.open.Set(true) })
		a.view()
	})
	keys(tt, ui.KeyTab, ui.KeyEnter)
	tt.KeyRepeat(0, ui.KeyEnter)
	tt.KeyRepeat(0, ui.KeyEnter)
	if !a.open.Peek() || len(a.ran) != 0 {
		t.Fatalf("held Enter: open %v ran %q", a.open.Peek(), a.ran)
	}
	keys(tt, ui.KeyEnter)
	if !slices.Equal(a.ran, []string{"new"}) {
		t.Fatalf("a new Enter ran %q", a.ran)
	}
}

func TestCommandPaletteInvalid(t *testing.T) {
	const unnamed, twin = "mujica: Command needs an ID and a Label", "mujica: duplicate Command ID a"
	twins := []Command{{ID: "a", Label: "A"}, {ID: "a", Label: "B"}}
	// A closed palette checks its commands too.
	for _, shown := range []bool{true, false} {
		viewPanics(t, unnamed, func() { CommandPalette(ui.NewSignal(shown), []Command{{Label: "A"}}, CommandPaletteOptions{}) })
		viewPanics(t, twin, func() { CommandPalette(ui.NewSignal(shown), twins, CommandPaletteOptions{}) })
	}
	viewPanics(t, "mujica: CommandPalette requires non-nil open signal", func() { CommandPalette(nil, twins, CommandPaletteOptions{}) })
	viewPanics(t, "mujica: CommandPalette requires non-nil commands", func() {
		CommandPalette(ui.NewSignal(false), (*ui.Signal[[]Command])(nil), CommandPaletteOptions{})
	})
	cmds := ui.NewSignalFunc(commandPaletteSample(), nil)
	laterPanics(t, twin, cmds, twins, func() { CommandPalette(ui.NewSignal(false), cmds, CommandPaletteOptions{}) })
}

func TestCommandPaletteSnapshot(t *testing.T) {
	snapshot(t, "command_palette", 640, 460, func() {
		CommandPalette(ui.NewSignal(true), commandPaletteSample(), CommandPaletteOptions{})
	})
}
