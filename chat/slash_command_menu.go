package chat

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

// SlashCommand is one command of a SlashCommandMenu.
type SlashCommand struct {
	// Name is typed after the slash; required, without spaces.
	Name        string
	Description string
}

// SlashCommandMenu filters commands after a slash trigger. Arrows navigate; Enter or a click chooses and runs onChoose; Tab completes; Escape dismisses.
// composer and in are what PromptComposer returned for value.
func SlashCommandMenu[V ui.ListValue[SlashCommand]](composer, in ui.Element, value *ui.Signal[string], commands V, onChoose func(command SlashCommand)) {
	if !composer.Valid() || !in.Valid() || value == nil {
		panic("mujica: SlashCommandMenu needs composer and value")
	}
	if core.IsNil(commands) {
		panic("mujica: SlashCommandMenu requires non-nil commands")
	}
	if onChoose == nil {
		panic("mujica: SlashCommandMenu requires non-nil onChoose")
	}
	read := core.List[SlashCommand](commands)
	query := func() (string, bool) {
		q, typing := strings.CutPrefix(value.Get(), "/")
		return q, typing && !strings.ContainsAny(q, " \t\n")
	}
	shown := ui.NewMemoFunc(func() []SlashCommand {
		all := read()
		for _, cmd := range all {
			if cmd.Name == "" || strings.ContainsAny(cmd.Name, " \t\n") {
				panic("mujica: SlashCommand Name must be one word")
			}
		}
		text, typing := query()
		var out []SlashCommand
		if !typing {
			return out
		}
		q := strings.ToLower(text)
		for pass := range 2 {
			for _, cmd := range all {
				n := strings.ToLower(cmd.Name)
				if pass == 0 && strings.HasPrefix(n, q) || pass == 1 && !strings.HasPrefix(n, q) && strings.Contains(n, q) {
					out = append(out, cmd)
				}
			}
		}
		return out
	}, slices.Equal[[]SlashCommand])
	slashMenuShow(composer, in, slashMenu{
		query: query,
		rows: func() []slashMenuRow {
			var rows []slashMenuRow
			for _, cmd := range shown.Get() {
				rows = append(rows, slashMenuRow{key: cmd.Name, label: "/" + cmd.Name, detail: cmd.Description})
			}
			return rows
		},
		pick: func(i int, how slashMenuHow) {
			cmd := shown.Peek()[i]
			value.Set("/" + cmd.Name + " ")
			composer.SetChanged()
			slog.Debug("mujica: slash_command_menu pick", "name", cmd.Name, "chosen", how == slashMenuChose)
			if how == slashMenuChose {
				onChoose(cmd)
			}
		},
		name:  "SlashCommandMenu",
		empty: core.Msg("slash_command_menu.empty"),
		label: core.Msg("slash_command_menu.label"),
	})
}

// slashMenuRow represents an item or titled group; key lasts as long as the item.
type slashMenuRow struct {
	key, label, detail, icon, group string
}

// slashMenuLine is a row and whether its group title heads it.
type slashMenuLine struct {
	slashMenuRow
	head bool
}

// slashMenu is what a menu under a composer shows.
type slashMenu struct {
	// query returns what is typed after the trigger, and whether one is typed.
	query func() (string, bool)
	rows  func() []slashMenuRow
	// pick takes the chosen row's index.
	pick               func(i int, how slashMenuHow)
	name, empty, label string
	loading            func() bool
	// busy replaces empty while loading.
	busy string
}

type slashMenuHow int

const (
	slashMenuChose slashMenuHow = iota + 1
	slashMenuCompleted
)

// slashMenuShow keeps a menu under composer while a trigger is typed in its field.
func slashMenuShow(composer, in ui.Element, m slashMenu) {
	rows := ui.NewMemoFunc(func() []slashMenuLine {
		all := m.rows()
		core.Unique(all, func(r slashMenuRow) string { return r.key }, "mujica: "+m.name)
		out := make([]slashMenuLine, len(all))
		for i, r := range all {
			out[i] = slashMenuLine{r, r.group != "" && (i == 0 || r.group != all[i-1].group)}
		}
		return out
	}, slices.Equal[[]slashMenuLine])
	hi := ui.NewSignal(0)
	dismissed := ui.NewSignal(false)
	typed := func() string {
		q, ok := m.query()
		if !ok {
			return ""
		}
		return "/" + q
	}
	ui.Watch(typed, func(_, _ string) {
		hi.Set(0)
		dismissed.Set(false)
	})
	off := core.Disabled(composer)
	open := func() bool {
		_, typing := m.query()
		return typing && !dismissed.Get() && !off() && in.Focused()
	}
	at := func() int { return min(max(hi.Get(), 0), len(rows.Get())-1) }
	pick := func(i int, how slashMenuHow) {
		if i >= 0 && i < len(rows.Peek()) {
			m.pick(i, how)
			in.Focus()
		}
	}
	promptComposerHook(composer, func(ev ui.TextKey) bool {
		if ev.Mods != 0 || !ui.Untrack(open) {
			return false
		}
		n := len(ui.Untrack(rows.Get))
		switch ev.Key {
		case ui.KeyDown, ui.KeyUp:
			if n > 0 {
				d := 1
				if ev.Key == ui.KeyUp {
					d = n - 1
				}
				hi.Set((max(ui.Untrack(at), 0) + d) % n)
			}
		case ui.KeyEnter:
			pick(ui.Untrack(at), slashMenuChose)
		case ui.KeyTab:
			pick(ui.Untrack(at), slashMenuCompleted)
		case ui.KeyEscape:
			dismissed.Set(true)
		default:
			return false
		}
		return true
	})
	ui.Show(open, func() {
		ui.AttachTo(composer, ui.Placement{Offset: core.Density().Unit()}, func(panel ui.Element) {
			slashMenuPanel(composer, panel, m, rows, at, func(i int) { pick(i, slashMenuChose) })
		})
	})
}

// slashMenuPanel fills the popup with the visible rows.
func slashMenuPanel(composer, panel ui.Element, m slashMenu, rows *ui.Memo[[]slashMenuLine], at func() int, choose func(i int)) {
	k := core.Tokens()
	d := core.Density()
	u := d.Unit()
	window := ui.Current().Size()
	rowH := d.ControlHeight()
	headH := rowH * 0.75
	height := func() float32 {
		h := 2 * u
		group := ""
		for _, r := range rows.Get() {
			if r.group != group {
				h, group = h+headH, r.group
			}
			h += rowH
		}
		if len(rows.Get()) == 0 {
			h += rowH
		}
		return min(h+2*theme.BorderWidth, 280, max(0, window.Get().Height-8))
	}
	width := func() float32 {
		a := composer.LayoutBounds().W
		return min(max(a*0.6, 320), max(a, 200), max(0, window.Get().Width-8))
	}
	panel.Style(core.OverlayStyle(), s.Width(width), s.Height(height)).Role(ui.RoleList).Label(m.label).KeepFocus()
	ui.Show(func() bool { return len(rows.Get()) == 0 }, func() {
		ui.Row().Style(s.MinHeight(rowH), s.Padding(0, u*3), s.Gap(u*2), s.Align(s.Center), s.TextColor(k.TextMuted)).Children(func() {
			if m.loading != nil {
				ui.Show(m.loading, func() { core.Spinner(core.SpinnerOptions{Size: 14}) })
			}
			ui.Text(func() string {
				if m.busy != "" && m.loading != nil && m.loading() {
					return m.busy
				}
				return m.empty
			}).Style(s.SingleLine(true))
		})
	}, func() {
		list := ui.List(rows, func(r slashMenuLine) string { return r.key }, func(r slashMenuLine, _ ui.ListRow) {
			slashMenuItem(r, rows, at, choose, rowH, headH)
		})
		list.Style(s.Grow(1), s.Height(s.Fill), s.Padding(u))
		// A new query reveals the highlight again, also where its index stays.
		type spot struct {
			query string
			i     int
		}
		ui.Watch(func() spot {
			q, _ := m.query()
			return spot{q, at()}
		}, func(now, _ spot) {
			if now.i >= 0 {
				list.ScrollTo(now.i, 0)
			}
		})
	})
}

func slashMenuItem(r slashMenuLine, rows *ui.Memo[[]slashMenuLine], at func() int, choose func(i int), rowH, headH float32) {
	k := core.Tokens()
	u := core.Density().Unit()
	small := core.FontSize(theme.CaptionSize)
	index := func() int {
		return slices.IndexFunc(rows.Get(), func(l slashMenuLine) bool { return l.key == r.key })
	}
	lit := ui.NewMemo(func() bool { return index() == at() })
	ui.Column().Children(func() {
		if r.head {
			ui.Text(r.group).Style(s.Height(headH), s.Padding(u*2, u*3, 0, u*3), s.FontSize(small), s.FontWeight(600), s.TextColor(k.TextMuted)).Role(ui.RoleText)
		}
		row := ui.Row().Role(ui.RoleListItem).Label(r.label).Checked(lit).OnClick(func() { choose(ui.Untrack(index)) })
		row.Style(s.MinHeight(rowH), s.Padding(0, u*3, 0, u*2), s.Gap(u*2), s.Align(s.Center), s.Radius(theme.ControlRadius),
			s.Cursor(s.CursorPointer), s.TextColor(s.Palette.Text), s.Hover(s.Background(k.SurfaceHover)),
			s.When(lit, s.Background(k.Selection), s.Hover(s.Background(k.Selection))))
		row.Draw(func(p *ui.Painter, b ui.Rect) {
			if lit.Peek() {
				p.Fill(ui.Rect{X: b.X, Y: b.Y + 4, W: 2, H: b.H - 8}, k.AccentText, 1)
			}
		})
		ui.Effect(func() {
			lit.Get()
			row.Repaint()
		})
		row.Children(func() {
			if r.icon != "" {
				ui.Icon(icons.Must(r.icon)).Style(s.Size(16, 16), s.NoShrink(true), s.TextColor(k.TextMuted))
			}
			ui.Text(r.label).Style(s.SingleLine(true), s.NoShrink(true), s.FontWeight(600))
			ui.Text(r.detail).Style(s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.TextColor(k.TextMuted), s.FontSize(small))
		})
	})
}
