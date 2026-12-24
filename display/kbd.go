package display

import (
	"runtime"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// kbdCap is one key and its place in the combination.
type kbdCap struct {
	at  int
	key string
}

// Kbd shows keys as caps; "Mod" is Command or Ctrl.
func Kbd[V ui.ListValue[string]](keys V) ui.Element {
	read := core.List[string](keys)
	if read == nil {
		panic("mujica: Kbd needs at least one key")
	}
	mac := runtime.GOOS == "darwin"
	caps := ui.NewMemoFunc(func() []kbdCap {
		all := read()
		if len(all) == 0 {
			panic("mujica: Kbd needs at least one key")
		}
		caps := make([]kbdCap, len(all))
		for i, key := range all {
			if key == "" {
				panic("mujica: Kbd key must not be empty")
			}
			caps[i] = kbdCap{i, key}
		}
		return caps
	}, slices.Equal)
	size, side := core.FontSize(theme.CaptionSize), core.FontSize(20)
	row := ui.Row().Style(s.Gap(2), s.NoShrink(true)).Role(ui.RoleText).Label(func() string {
		var spoken []string
		for _, k := range caps.Get() {
			_, word := KbdKey(k.key, mac)
			spoken = append(spoken, word)
		}
		return strings.Join(spoken, "+")
	})
	return row.Children(func() {
		ui.For(caps, func(k kbdCap) int { return k.at }, func(k kbdCap) {
			if k.at > 0 && !mac {
				ui.Text("+").Style(s.FontSize(size), s.TextColor(s.Palette.TextMuted))
			}
			face, _ := KbdKey(k.key, mac)
			ui.Row().Style(s.Justify(s.Center), s.MinWidth(side), s.MinHeight(side), s.Padding(0, 5), s.Radius(theme.ControlRadius),
				s.Background(s.Palette.Surface), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 1, 2, 1)).Children(func() {
				ui.Text(face).Style(s.Font(theme.MonoFont), s.FontSize(size), s.TextColor(s.Palette.Text), s.SingleLine(true))
			})
		})
	})
}

// kbdNames maps keys to macOS cap, word, other cap.
var kbdNames = map[string]struct{ macCap, macWord, other string }{
	"mod":       {"⌘", "Command", "Ctrl"},
	"ctrl":      {"⌃", "Control", "Ctrl"},
	"alt":       {"⌥", "Option", "Alt"},
	"shift":     {"⇧", "Shift", "Shift"},
	"enter":     {"↩", "Return", "Enter"},
	"esc":       {"esc", "Escape", "Esc"},
	"tab":       {"⇥", "Tab", "Tab"},
	"backspace": {"⌫", "Delete", "Backspace"},
	"delete":    {"⌦", "Forward Delete", "Delete"},
	"up":        {"↑", "Up", "↑"},
	"down":      {"↓", "Down", "↓"},
	"left":      {"←", "Left", "←"},
	"right":     {"→", "Right", "→"},
}

// KbdKey returns how key shows and reads on the platform.
func KbdKey(key string, mac bool) (shown, spoken string) {
	n, ok := kbdNames[strings.ToLower(key)]
	if !ok {
		if len([]rune(key)) == 1 {
			key = strings.ToUpper(key)
		}
		return key, key
	}
	if mac {
		return n.macCap, n.macWord
	}
	word := n.other
	switch strings.ToLower(key) {
	case "up", "down", "left", "right":
		word = n.macWord
	}
	return n.other, word
}
