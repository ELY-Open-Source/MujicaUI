package navigation

import (
	"log/slog"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Command is an action of a CommandPalette; ID is unique in it.
type Command struct {
	ID    string
	Label string
	// Group heads the command in the list; commands keep their order within groups.
	Group string
	// Keywords also match the search.
	Keywords []string
	Icon     *ui.SVG
}

// CommandPaletteOptions configure a CommandPalette.
type CommandPaletteOptions struct {
	// OpenMods and OpenKey open the palette; zero key means Cmd+K (Ctrl+K off macOS).
	OpenMods ui.Modifiers
	OpenKey  ui.Key
	// OnAction runs with the ID of the command the user runs, which closes the palette.
	OnAction func(id string)
	// OnClose runs as the user closes the palette without a command; setting open again keeps it.
	OnClose func()
}

// CommandPalette is a searchable command dialog opened by a shortcut or by setting open.
func CommandPalette[V ui.ListValue[Command]](open *ui.Signal[bool], commands V, opts CommandPaletteOptions) {
	if open == nil {
		panic("mujica: CommandPalette requires non-nil open signal")
	}
	list := followed[Command](commands, "mujica: CommandPalette", "commands", "")
	of := ui.NewMemoFunc(func() map[string]Command {
		seen := map[string]Command{}
		for _, cmd := range list() {
			if cmd.ID == "" || cmd.Label == "" {
				panic("mujica: Command needs an ID and a Label")
			}
			if _, twin := seen[cmd.ID]; twin {
				panic("mujica: duplicate Command ID " + cmd.ID)
			}
			seen[cmd.ID] = cmd
		}
		return seen
	}, nil)
	// Checks the commands while the palette is closed too.
	ui.Effect(func() { of.Get() })
	mods, key := opts.OpenMods, opts.OpenKey
	if key == 0 {
		mods, key = ui.Cmd, ui.KeyK
	}
	ui.Shortcut(mods, key, func() { open.Set(true) })
	run := func(id string) {
		slog.Debug("mujica: command palette run", "id", id)
		open.Set(false)
		if opts.OnAction != nil {
			opts.OnAction(id)
		}
	}
	c, k, d := ui.Current(), core.Tokens(), core.Density()
	u, size := d.Unit(), c.Size()
	shown := commandPaletteShown(open, opts.OnClose)
	core.OverlaySite(shown)
	ui.DialogBase(shown, func(back, panel ui.Element) {
		slog.Debug("mujica: command palette open")
		back.Style(s.Background(s.RGBA(0, 0, 0, 0.4)), s.Justify(s.Start))
		panel.Style(core.OverlayStyle(), s.MarginTop(func() float32 { return size.Get().Height * 0.12 }), s.Width(560),
			s.MaxWidth(func() float32 { return size.Get().Width - 32 }), s.MaxHeight(func() float32 { return size.Get().Height * 0.76 }),
			s.Align(s.Stretch)).Label(core.Msg("command_palette.label")).KeepFocus()
		p := &commandPaletteState{c: c, of: of, query: ui.NewSignal(""), at: ui.NewSignal(""), rows: map[string]ui.Element{}, run: run}
		p.found = ui.NewMemoFunc(func() []Command { return commandPaletteFilter(list(), p.query.Get()) }, nil)
		p.on = ui.NewMemo(func() string {
			found, at := p.found.Get(), p.at.Get()
			if len(found) == 0 {
				return ""
			}
			if slices.ContainsFunc(found, func(cmd Command) bool { return cmd.ID == at }) {
				return at
			}
			return found[0].ID
		})
		ui.Row().Style(s.Gap(u*3), s.Padding(u*3, u*4), s.NoShrink(true)).Children(func() {
			ui.Icon(icons.Must("search")).Style(s.Size(16, 16), s.TextColor(k.TextMuted))
			p.input()
		})
		ui.Box().Style(s.Height(1), s.NoShrink(true), s.Background(k.Ornament)).Role(ui.RoleNone)
		p.list()
		ui.Row().Style(s.Gap(u*4), s.Padding(u*2, u*4), s.NoShrink(true), s.Background(k.Background)).Children(func() {
			for _, hint := range []string{"command_palette.hint_move", "command_palette.hint_run", "command_palette.hint_close"} {
				ui.Text(core.Msg(hint)).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.SingleLine(true))
			}
		})
	})
}

// commandPaletteShown drives the dialog for open, telling a close by the user from the app's own.
func commandPaletteShown(open *ui.Signal[bool], onClose func()) *ui.Signal[bool] {
	shown := ui.NewSignal(open.Peek())
	ui.Watch(open.Get, func(on, _ bool) { shown.Set(on) })
	ui.Watch(shown.Get, func(on, _ bool) {
		if on || !open.Peek() {
			return
		}
		open.Set(false)
		if onClose != nil {
			onClose()
		}
		// The caller refuses by setting open again.
		shown.Set(open.Peek())
	})
	return shown
}

// commandPaletteState is one opening of the palette.
type commandPaletteState struct {
	c  *ui.Context
	of *ui.Memo[map[string]Command]
	// at is the command last moved to, on the one highlighted, "" for none.
	query, at *ui.Signal[string]
	on        *ui.Memo[string]
	found     *ui.Memo[[]Command]
	rows      map[string]ui.Element
	run       func(id string)
}

// input is the search box, which keeps the focus and moves the highlight.
func (p *commandPaletteState) input() {
	held := true
	ui.TextInputBase(p.query).OnSubmit(func() {
		if id := p.on.Peek(); id != "" {
			p.run(id)
		}
	}).OnChange(func() { p.move("") }).
		Label(core.Msg("command_palette.search")).
		// Focus stays in the search box, so the highlighted command is read out.
		Description(func() string {
			if id := p.on.Get(); id != "" {
				return p.of.Get()[id].Label
			}
			return core.Msg("command_palette.empty")
		}).
		Style(s.Grow(1), s.MinWidth(0)).
		OnKey(func(e ui.KeyEvent) bool {
			// A key held since before the palette opened is not meant for it.
			held = held && e.Repeat
			if held {
				return true
			}
			found := p.found.Peek()
			by := map[ui.Key]int{ui.KeyDown: 1, ui.KeyUp: -1}[e.Key]
			if by == 0 || e.Mods != 0 || len(found) == 0 {
				return false
			}
			i := slices.IndexFunc(found, func(cmd Command) bool { return cmd.ID == p.on.Peek() })
			p.move(found[(i+by+len(found))%len(found)].ID)
			return true
		})
}

// move highlights a command, the first one for "", shows it and reads it out.
func (p *commandPaletteState) move(id string) {
	p.at.Set(id)
	// The rows of a new search are made first.
	ui.Flush()
	if id = p.on.Peek(); id != "" {
		p.rows[id].ScrollIntoView(ui.ScrollIntoViewOptions{})
		p.c.Announce(p.of.Peek()[id].Label)
	}
}

// commandPalettePart is a command, or with head the title of a group.
type commandPalettePart struct {
	head bool
	id   string
}

func (p *commandPaletteState) list() {
	u := core.Density().Unit()
	gutter := ui.NewMemo(func() bool {
		return slices.ContainsFunc(p.found.Get(), func(cmd Command) bool { return cmd.Icon != nil })
	})
	ui.ScrollView().Style(s.Padding(u*2), s.Gap(2), s.MaxHeight(360)).Role(ui.RoleList).Children(func() {
		ui.Show(func() bool { return len(p.found.Get()) == 0 }, func() {
			ui.Text(core.Msg("command_palette.empty")).
				Style(s.TextColor(core.Tokens().TextMuted), s.Padding(u*6, u*2), s.TextAlign(s.Center), s.Width(s.Fill))
		})
		ui.For(func() []commandPalettePart {
			var parts []commandPalettePart
			group := ""
			for _, cmd := range p.found.Get() {
				if cmd.Group != group && cmd.Group != "" {
					parts = append(parts, commandPalettePart{true, cmd.Group})
				}
				group = cmd.Group
				parts = append(parts, commandPalettePart{false, cmd.ID})
			}
			return parts
		}, func(it commandPalettePart) commandPalettePart { return it }, func(it commandPalettePart) {
			if it.head {
				navigationHeading(it.id)
				return
			}
			p.row(it.id, gutter)
		})
	})
}

func (p *commandPaletteState) row(id string, gutter *ui.Memo[bool]) {
	k, d := core.Tokens(), core.Density()
	u := d.Unit()
	on, cmd := func() bool { return p.on.Get() == id }, func() Command { return p.of.Get()[id] }
	row := ui.Row().Role(ui.RoleListItem).Label(func() string { return cmd().Label }).Style(s.Gap(u*3), s.MinHeight(d.ControlHeight()), s.Padding(0, u*3),
		s.NoShrink(true), s.Radius(theme.ControlRadius), s.TextColor(k.Text), s.Cursor(s.CursorPointer),
		s.When(on, s.Background(k.Selection), s.FontWeight(s.Semibold)), core.Ease())
	row.OnClick(func() { p.run(id) }).OnPointerMove(func(float32, float32) { p.at.Set(id) })
	p.rows[id] = row
	markChosen(row, on)
	row.Children(func() {
		ui.Show(func() bool { return cmd().Icon != nil }, func() {
			ui.Icon(func() *ui.SVG { return cmd().Icon }).Style(s.Size(16, 16), s.TextColor(k.TextMuted))
		}, func() {
			ui.Show(gutter, func() { ui.Box().Style(s.Size(16, 16)).Role(ui.RoleNone) })
		})
		ui.Text(func() string { return cmd().Label }).Style(s.SingleLine(true))
	})
}

// commandPaletteFilter keeps commands matching every word of query, grouped by first appearance.
func commandPaletteFilter(commands []Command, query string) []Command {
	words := strings.Fields(strings.ToLower(query))
	var groups []string
	byGroup := map[string][]Command{}
	for _, cmd := range commands {
		hay := strings.ToLower(cmd.Label + " " + cmd.Group + " " + strings.Join(cmd.Keywords, " "))
		ok := true
		for _, w := range words {
			if !strings.Contains(hay, w) {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		if _, seen := byGroup[cmd.Group]; !seen {
			groups = append(groups, cmd.Group)
		}
		byGroup[cmd.Group] = append(byGroup[cmd.Group], cmd)
	}
	var out []Command
	for _, g := range groups {
		out = append(out, byGroup[g]...)
	}
	return out
}
