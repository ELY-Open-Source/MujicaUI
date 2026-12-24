package messaging

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// EmojiPickerOptions configure an EmojiPicker.
type EmojiPickerOptions struct {
	// Recent stores up to 24 emoji, newest first.
	Recent *ui.Signal[[]string]
	// Tone stores the selected skin tone, from 0 through 5.
	Tone *ui.Signal[int]
}

// emojiRecentMax is how many recent emoji are kept.
const emojiRecentMax = 24

// EmojiPicker supports categories, search, history and skin tones.
func EmojiPicker(onPick func(emoji string), opts EmojiPickerOptions) ui.Element {
	if onPick == nil {
		panic("mujica: EmojiPicker requires non-nil onPick")
	}
	tone := func() int {
		if opts.Tone == nil {
			return 0
		}
		t := opts.Tone.Get()
		if t < 0 || t >= len(emojiTones) {
			panic("mujica: EmojiPicker Tone outside 0..5")
		}
		return t
	}
	ui.Untrack(tone)
	k := core.Tokens()
	u := core.Density().Unit()
	col := ui.Column().Style(s.Width(8*36+u*4), s.Gap(u*2), s.Padding(u*2), s.Radius(theme.PopupRadius), s.Background(k.Surface),
		s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border)).Role(ui.RoleGroup).Label(core.Msg("emoji_picker.label"))
	recent := func() []string {
		if opts.Recent == nil {
			return nil
		}
		return opts.Recent.Get()
	}
	hasRecent := func() bool { return len(recent()) > 0 }
	tab, query := ui.NewSignal(0), ui.NewSignal("")
	// The shown category stays as Recent comes and goes before it.
	if opts.Recent != nil {
		had := ui.Untrack(hasRecent)
		ui.Watch(hasRecent, func(on, _ bool) {
			switch {
			case on && !had:
				tab.Set(tab.Peek() + 1)
			case had && !on:
				tab.Set(max(0, tab.Peek()-1))
			}
			had = on
		})
	}
	labels := map[string]string{}
	for _, cat := range emojiCategories {
		for _, e := range cat.emojis {
			labels[e.name] = core.Msg("emoji_picker.name_" + strings.ReplaceAll(e.name, " ", "_"))
		}
	}
	label := func(e emoji) string {
		if e.name == e.char {
			return e.char
		}
		return labels[e.name]
	}
	searching := func() bool { return strings.TrimSpace(query.Get()) != "" }
	shown := ui.NewMemoFunc(func() []emoji {
		if q := strings.ToLower(strings.TrimSpace(query.Get())); q != "" {
			var out []emoji
			for _, cat := range emojiCategories {
				for _, e := range cat.emojis {
					if strings.Contains(e.name, q) || strings.Contains(label(e), q) {
						out = append(out, e)
					}
				}
			}
			return out
		}
		at := tab.Get()
		if list := recent(); len(list) > 0 {
			if at == 0 {
				core.Unique(list, func(v string) string { return v }, "mujica: EmojiPicker")
				out := make([]emoji, len(list))
				for i, v := range list {
					out[i] = emoji{char: v, name: v}
				}
				return out
			}
			at--
		}
		return emojiCategories[max(0, min(at, len(emojiCategories)-1))].emojis
	}, slices.Equal[[]emoji])
	pick := func(v string) {
		if opts.Recent != nil {
			old := opts.Recent.Peek()
			rec := slices.DeleteFunc(slices.Clone(old), func(x string) bool { return x == v })
			next := slices.Insert(rec, 0, v)[:min(emojiRecentMax, len(rec)+1)]
			if !slices.Equal(old, next) {
				opts.Recent.Set(next)
				col.SetChanged()
			}
		}
		slog.Debug("mujica: emoji_picker pick", "emoji", v)
		onPick(v)
	}
	return col.Children(func() {
		search := core.Msg("emoji_picker.search")
		input.TextInput(query, input.TextInputOptions{Placeholder: search, Label: search, Clearable: true,
			Leading: func() { ui.Icon(icons.Must("search")).Style(s.Size(14, 14), s.TextColor(k.TextMuted)) }})
		if opts.Tone != nil {
			emojiToneRow(k, opts.Tone, col)
		}
		ui.Show(func() bool { return !searching() }, func() { emojiTabs(k, tab, hasRecent) })
		ui.ScrollView().Style(s.Height(36*5 + u*2)).Children(func() {
			ui.Row().Style(s.Wrap(true)).FocusGroup(ui.Horizontal | ui.Vertical).Role(ui.RoleList).Children(func() {
				none := core.Msg("emoji_picker.none")
				ui.Show(func() bool { return searching() && len(shown.Get()) == 0 }, func() {
					ui.Text(none).Style(s.TextColor(k.TextMuted), s.Padding(u*2))
				})
				ui.For(shown, func(e emoji) string { return e.char }, func(e emoji) {
					emojiCell(k, label(e), func() string { return emojiToned(e, tone()) }, pick)
				})
			})
		})
	})
}

// emojiTabs picks a category; Recent leads when there is history.
func emojiTabs(k theme.Tokens, tab *ui.Signal[int], hasRecent func() bool) {
	type tabItem struct{ face, key string }
	ui.Row().Style(s.BorderWidth(0, 0, 1, 0), s.BorderColor(k.Border)).FocusGroup(ui.Horizontal).Role(ui.RoleTabList).Children(func() {
		ui.DynamicOn(hasRecent, func(recent bool) {
			var tabs []tabItem
			if recent {
				tabs = append(tabs, tabItem{"🕘", "emoji_picker.recent"})
			}
			for _, cat := range emojiCategories {
				tabs = append(tabs, tabItem{cat.icon, cat.key})
			}
			for i, t := range tabs {
				on := func() bool { return i == min(tab.Get(), len(tabs)-1) }
				name := core.Msg(t.key)
				b := ui.ButtonBase().OnClick(func() { tab.Set(i) })
				b.Style(s.Size(32, 32), s.Radius(theme.ControlRadius), s.Background(s.Transparent),
					s.When(func() bool { return !on() }, s.Hover(s.Background(k.SurfaceHover))),
					s.When(on, s.BorderWidth(0, 0, 2, 0), s.BorderColor(k.AccentText)),
					s.Checked(s.Background(k.Selection), s.TextColor(k.Text))).
					Role(ui.RoleTab).Label(name).Selected(on).Tooltip(name)
				b.Children(func() { ui.Text(t.face).Style(s.FontSize(core.FontSize(16))) })
			}
		})
	})
}

func emojiToneRow(k theme.Tokens, tone *ui.Signal[int], root ui.Element) {
	title, each := core.Msg("emoji_picker.tone"), core.Msg("emoji_picker.toneN")
	ui.Row().Style(s.Gap(2), s.Align(s.Center)).FocusGroup(ui.Horizontal).Role(ui.RoleRadioGroup).Label(title).Children(func() {
		ui.Text(title).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.Margin(0, 6, 0, 0))
		for i := range emojiTones {
			on := func() bool { return tone.Get() == i }
			b := ui.ButtonBase().OnClick(func() {
				if tone.Peek() == i {
					return
				}
				tone.Set(i)
				slog.Debug("mujica: emoji_picker tone", "tone", i)
				root.SetChanged()
			})
			b.Style(s.Size(theme.MinHitSize), s.Radius(theme.ControlRadius), s.Background(s.Transparent),
				s.When(func() bool { return !on() }, s.Hover(s.Background(k.SurfaceHover))),
				s.When(on, s.BorderWidth(theme.BorderWidth), s.BorderColor(k.AccentText)),
				s.Checked(s.Background(k.Selection), s.TextColor(k.Text))).
				Role(ui.RoleRadio).Label(fmt.Sprintf(each, i)).Selected(on)
			b.Children(func() {
				ui.Text(emojiToned(emoji{char: "👋", toned: true}, i)).Style(s.FontSize(core.FontSize(15)))
			})
		}
	})
}

func emojiCell(k theme.Tokens, name string, face func() string, pick func(string)) {
	b := ui.ButtonBase().OnClick(func() { pick(ui.Untrack(face)) })
	b.Style(s.Size(36, 36), s.Radius(theme.ControlRadius), s.Hover(s.Background(k.SurfaceHover)),
		s.When(b.Focused, s.Background(k.SurfaceHover)), core.ColorFade).Label(name).Tooltip(name)
	b.Children(func() { ui.Text(face).Style(s.FontSize(core.FontSize(20))) })
}
