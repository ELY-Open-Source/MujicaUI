package account

import (
	"fmt"
	"log/slog"
	"runtime"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Shortcut combines modifiers and a key; zero means unassigned.
type Shortcut struct {
	Mods ui.Modifiers
	Key  ui.Key
}

// IsZero reports an empty shortcut.
func (sc Shortcut) IsZero() bool { return sc == Shortcut{} }

// keys returns platform-ordered key names.
func (sc Shortcut) keys() []string {
	var out []string
	mac := runtime.GOOS == "darwin"
	add := func(m ui.Modifiers, name string) {
		if sc.Mods&m != 0 {
			out = append(out, name)
		}
	}
	if mac {
		add(ui.Ctrl, "ctrl")
		add(ui.Alt, "alt")
		add(ui.Shift, "shift")
		add(ui.Super, "mod")
	} else {
		add(ui.Ctrl, "ctrl")
		add(ui.Super, "Win")
		add(ui.Alt, "alt")
		add(ui.Shift, "shift")
	}
	return append(out, shortcutKeyName(sc.Key))
}

// String spells s as keys joined by "+", as "ctrl+shift+K".
func (sc Shortcut) String() string {
	if sc.IsZero() {
		return ""
	}
	return strings.Join(sc.keys(), "+")
}

// shortcutKeyName is the Kbd name of key.
func shortcutKeyName(k ui.Key) string {
	switch {
	case k >= ui.KeyA && k <= ui.KeyZ:
		return string(rune('A' + k - ui.KeyA))
	case k >= ui.Key0 && k <= ui.Key9:
		return string(rune('0' + k - ui.Key0))
	case k >= ui.KeyF1 && k <= ui.KeyF12:
		return fmt.Sprintf("F%d", k-ui.KeyF1+1)
	}
	if n, ok := shortcutNames[k]; ok {
		return n
	}
	panic(fmt.Sprintf("mujica: Shortcut key %d has no name", k))
}

var shortcutNames = map[ui.Key]string{
	ui.KeyEnter: "enter", ui.KeyEscape: "esc", ui.KeyBackspace: "backspace", ui.KeyTab: "tab", ui.KeySpace: "Space",
	ui.KeyDelete: "delete", ui.KeyHome: "Home", ui.KeyEnd: "End", ui.KeyPageUp: "PgUp", ui.KeyPageDown: "PgDn",
	ui.KeyLeft: "left", ui.KeyRight: "right", ui.KeyUp: "up", ui.KeyDown: "down", ui.KeyMinus: "-", ui.KeyEqual: "=",
	ui.KeyComma: ",", ui.KeyPeriod: ".", ui.KeySlash: "/", ui.KeySemicolon: ";", ui.KeyQuote: "'",
	ui.KeyBracketLeft: "[", ui.KeyBracketRight: "]", ui.KeyBackslash: "\\", ui.KeyBackquote: "`",
	ui.KeyInsert: "Insert", ui.KeyContextMenu: "Menu", ui.KeyBack: "Back", ui.KeyForward: "Forward",
}

// shortcutKbd displays keycaps or a muted unassigned mark.
func shortcutKbd(value func() Shortcut) {
	ui.Show(func() bool { return value().IsZero() }, func() {
		ui.Text("—").Style(s.TextColor(core.Tokens().TextMuted))
	}, func() {
		display.Kbd(func() []string {
			if v := value(); !v.IsZero() {
				return v.keys()
			}
			return nil
		})
	})
}

// ShortcutBinding names an action that already owns a shortcut.
type ShortcutBinding struct {
	ID       string
	Action   string
	Shortcut Shortcut
}

// ShortcutRecorderOptions configure a ShortcutRecorder.
type ShortcutRecorderOptions struct {
	// Taken follows: occupied shortcuts; conflicts preserve the previous value.
	Taken func() []ShortcutBinding
	// Label names the recorder, as the action it sets.
	Label string
}

type shortcutRecorderState struct {
	recording, needMod ui.Signal[bool]
	conflict           ui.Signal[string]
}

// ShortcutRecorder records key combinations; Escape cancels.
func ShortcutRecorder(value *ui.Signal[Shortcut], opts ShortcutRecorderOptions) ui.Element {
	if opts.Label == "" {
		panic("mujica: ShortcutRecorder needs a Label")
	}
	if value == nil {
		panic(fmt.Sprintf("mujica: %s %q requires non-nil %s", "ShortcutRecorder", opts.Label, "value signal"))
	}
	k, d := core.Tokens(), core.Density()
	st := &shortcutRecorderState{}
	root := ui.Column().Style(s.Gap(d.Unit()), s.Align(s.Start))
	conflict := core.Msg("shortcut_recorder.conflict")
	record := func(sc Shortcut) {
		st.recording.Set(false)
		st.conflict.Set("")
		if sc == value.Peek() {
			return
		}
		if opts.Taken != nil {
			for _, t := range opts.Taken() {
				if t.Shortcut == sc {
					st.conflict.Set(fmt.Sprintf(conflict, sc.String(), t.Action))
				}
			}
		}
		if st.conflict.Peek() != "" {
			return
		}
		value.Set(sc)
		root.SetChanged()
		slog.Debug("mujica: shortcut_recorder set", "shortcut", sc.String())
	}
	return root.Children(func() {
		b := ui.ButtonBase().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.MinHeight(d.ControlHeight()),
			s.MinWidth(160), s.Padding(0, d.Unit()*3), s.Gap(d.Unit()*2), s.Radius(theme.ControlRadius), s.Background(k.Surface),
			s.BorderWidth(theme.BorderWidth), s.BorderColor(s.Palette.Border), s.Hover(s.Background(k.SurfaceHover)),
			s.When(st.recording.Get, s.Background(k.Selection), s.BorderColor(k.AccentText)))
		b.OnClick(func() {
			st.conflict.Set("")
			st.needMod.Set(false)
			st.recording.Set(true)
			slog.Debug("mujica: shortcut_recorder recording")
		})
		b.OnFocus(func(on bool) {
			if !on {
				st.recording.Set(false)
			}
		})
		b.OnKey(func(ev ui.KeyEvent) bool {
			return st.recording.Peek() && shortcutRecorderKey(st, ev, record)
		})
		shortcutRecorderLook(b, st, value, opts.Label)
		shortcutRecorderNote(st)
	})
}

// shortcutRecorderKey captures keys during recording.
func shortcutRecorderKey(st *shortcutRecorderState, ev ui.KeyEvent, record func(Shortcut)) bool {
	switch {
	case ev.Key == ui.KeyUnknown:
		return false
	case ev.Key == ui.KeyTab && ev.Mods&^ui.Shift == 0:
		return false
	case ev.Key == ui.KeyEscape && ev.Mods == 0:
		st.recording.Set(false)
	case ev.Mods&^ui.Shift == 0 && !(ev.Key >= ui.KeyF1 && ev.Key <= ui.KeyF12):
		st.needMod.Set(true)
	default:
		record(Shortcut{ev.Mods, ev.Key})
	}
	return true
}

// shortcutRecorderLook displays the shortcut or recording prompt.
func shortcutRecorderLook(b ui.Element, st *shortcutRecorderState, value *ui.Signal[Shortcut], name string) {
	k := core.Tokens()
	none := core.Msg("shortcut_recorder.none")
	b.Label(func() string {
		if v := value.Get(); !v.IsZero() {
			return name + ": " + v.String()
		}
		return name + ": " + none
	})
	b.Children(func() {
		ui.Show(st.recording.Get, func() {
			ui.Text(core.Msg("shortcut_recorder.press")).Style(s.TextColor(k.AccentText), s.SingleLine(true))
		}, func() { shortcutKbd(value.Get) })
		ui.Icon(icons.Must("command")).Style(s.Size(14, 14), s.TextColor(k.TextMuted))
	})
}

// shortcutRecorderNote displays conflict and modifier guidance.
func shortcutRecorderNote(st *shortcutRecorderState) {
	needs := core.Msg("shortcut_recorder.needs_modifier")
	text := func() string {
		if st.needMod.Get() && st.recording.Get() {
			return needs
		}
		return st.conflict.Get()
	}
	ui.Show(func() bool { return text() != "" }, func() {
		ui.Row().Style(s.Gap(4), s.Align(s.Center), s.TextColor(core.Tokens().Warning)).Role(ui.RoleStatus).Children(func() {
			ui.Icon(icons.Must("triangle-alert")).Style(s.Size(14, 14))
			ui.Text(text).Style(s.FontSize(core.FontSize(theme.CaptionSize)))
		})
	})
}
