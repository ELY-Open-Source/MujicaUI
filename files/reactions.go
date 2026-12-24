package files

import (
	"fmt"
	"log/slog"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Reaction is an emoji and who reacted with it.
type Reaction struct {
	Emoji string
	Count int
	// Mine marks the user's own reaction.
	Mine bool
	// People names who reacted, for the tooltip.
	People []string
}

// ReactionsOptions configure Reactions.
type ReactionsOptions struct {
	// Choices are the emoji the add picker offers; required.
	Choices []string
}

// Reactions displays counts, toggles and an add picker; onToggle gets a reaction's emoji, onAdd a picked one.
func Reactions[V ui.ListValue[Reaction]](reactions V, onToggle, onAdd func(emoji string), opts ReactionsOptions) ui.Element {
	if len(opts.Choices) == 0 {
		panic("mujica: Reactions needs Choices")
	}
	read := core.List[Reaction](reactions)
	if read == nil {
		panic("mujica: Reactions requires non-nil reactions")
	}
	if onToggle == nil {
		panic("mujica: Reactions requires non-nil onToggle")
	}
	if onAdd == nil {
		panic("mujica: Reactions requires non-nil onAdd")
	}
	shown := ui.NewMemoFunc(func() []Reaction {
		all := read()
		for _, r := range all {
			if r.Count < 1 || r.Emoji == "" {
				panic("mujica: Reaction needs an Emoji and a positive Count")
			}
		}
		core.Unique(all, reactionKey, "mujica: Reactions")
		return all
	}, nil)
	ui.Effect(func() { shown.Get() })
	u := core.Density().Unit()
	open := ui.NewSignal(false)
	root := ui.Row().Style(s.Wrap(true), s.Gap(u*2), s.Align(s.Center)).Role(ui.RoleGroup).Label(core.Msg("reactions.label"))
	return root.Children(func() {
		emojis := func() []string {
			var out []string
			for _, r := range shown.Get() {
				out = append(out, r.Emoji)
			}
			return out
		}
		ui.For(emojis, func(e string) string { return e }, func(e string) {
			var last Reaction
			reactionChip(e, func() Reaction {
				// A chip on its way out keeps what it showed.
				for _, r := range shown.Get() {
					if r.Emoji == e {
						last = r
					}
				}
				return last
			}, func() {
				slog.Debug("mujica: reactions change", "toggled", true, "added", false)
				onToggle(e)
			})
		})
		add := core.IconAction(icons.Must("plus"), core.Msg("reactions.add"), func() { open.Set(!open.Peek()) })
		core.CloseBlocked(add, open, nil, func() {
			overlay.Popover(add, open, overlay.PopoverOptions{Label: core.Msg("reactions.pick")}, func() {
				ui.Box().Style(s.Columns(s.Repeat(min(len(opts.Choices), 6), s.Fr(1))), s.Gap(u)).FocusGroup(ui.Horizontal).Children(func() {
					for _, e := range opts.Choices {
						k := core.Tokens()
						b := ui.ButtonBase().Style(s.Size(36, 36), s.Radius(theme.ControlRadius), s.Hover(s.Background(k.SurfaceHover))).Label(e)
						b.OnClick(func() {
							open.Set(false)
							slog.Debug("mujica: reactions change", "toggled", false, "added", true)
							onAdd(e)
						}).Children(func() { ui.Text(e).Style(s.FontSize(core.FontSize(20))) })
					}
				})
			})
		})
	})
}

func reactionKey(r Reaction) string { return r.Emoji }

// reactionChip frames and marks the current user's reaction.
func reactionChip(emoji string, read func() Reaction, toggle func()) {
	k := core.Tokens()
	u := core.Density().Unit()
	count, mine := core.Msg("reactions.count"), core.Msg("reactions.mine")
	own := func() bool { return read().Mine }
	b := ui.ButtonBase().Style(s.MinHeight(theme.MinHitSize), s.MinWidth(theme.MinHitSize), s.Padding(0, u*2), s.Gap(u),
		s.Radius(theme.MinHitSize/2), s.BorderWidth(theme.BorderWidth), core.ColorFade,
		s.Dynamic(func() s.Attr {
			if own() {
				return s.Of(s.Background(k.Selection), s.BorderColor(k.AccentText), s.Checked(s.Background(k.Selection), s.TextColor(s.Palette.Text)))
			}
			return s.Of(s.Background(k.Surface), s.BorderColor(k.Border), s.Hover(s.Background(k.SurfaceHover)))
		})).
		Role(ui.RoleToggleButton).Selected(own).OnClick(toggle).Label(func() string {
		r := read()
		label := fmt.Sprintf(count, r.Emoji, r.Count)
		if r.Mine {
			label += ", " + mine
		}
		return label
	})
	b.Tooltip(func() string { return strings.Join(read().People, ", ") })
	b.Children(func() {
		ui.Text(emoji)
		ui.Text(func() string { return fmt.Sprint(read().Count) }).Style(s.FontFeatures("tnum"), s.FontWeight(600), s.Dynamic(func() s.Attr {
			if own() {
				return s.TextColor(k.AccentText)
			}
			return s.TextColor(k.TextMuted)
		}))
	})
}
