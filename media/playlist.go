package media

import (
	"fmt"
	"log/slog"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// PlaylistItem is one track; ID must be unique and stable.
type PlaylistItem struct {
	ID, Title, Subtitle string
	Duration            time.Duration
}

// PlaylistOptions configure a Playlist.
type PlaylistOptions struct {
	// Current follows the playing item's ID; empty is none.
	Current func() string
	// Height caps the list; zero means 320.
	Height float32
	// OnPlay runs for the item chosen by Enter or double click.
	OnPlay func(id string)
	// OnRemove runs after the user takes an item out of items.
	OnRemove func(id string)
	// OnMove runs after the user reorders items.
	OnMove func()
}

// Playlist lists items, building only rows in view.
func Playlist(items *ui.Signal[[]PlaylistItem], opts PlaylistOptions) ui.Element {
	if opts.Height < 0 {
		panic("mujica: Playlist Height must not be negative")
	}
	h := opts.Height
	if h == 0 {
		h = 320
	}
	need(items, "mujica: Playlist requires non-nil value signal")
	id := func(it PlaylistItem) string { return it.ID }
	all := checked(items.Get, func(list []PlaylistItem) {
		seen := make(map[string]bool, len(list))
		for _, it := range list {
			if it.ID == "" || seen[it.ID] {
				panic("mujica: Playlist item IDs must be unique and non-empty: " + it.ID)
			}
			seen[it.ID] = true
		}
	})
	ui.Untrack(all.Get)
	k, d := core.Tokens(), core.Density()
	current := opt(opts.Current)
	chosen := ui.NewSignal("")
	root := ui.Column().Style(s.Height(h))
	remove := func(key string) {
		i := indexOf(items.Peek(), key, id)
		if i < 0 {
			return
		}
		items.Set(slices.Delete(slices.Clone(items.Peek()), i, i+1))
		slog.Debug("mujica: playlist remove", "id", key)
		root.SetChanged()
		if opts.OnRemove != nil {
			opts.OnRemove(key)
		}
	}
	move := func(rows []int, to int) {
		next := playlistMove(items.Peek(), rows, to)
		if slices.Equal(next, items.Peek()) {
			return
		}
		items.Set(next)
		slog.Debug("mujica: playlist move")
		root.SetChanged()
		if opts.OnMove != nil {
			opts.OnMove()
		}
	}
	empty, removeText, playing := core.Msg("playlist.empty"), core.Msg("playlist.remove"), core.Msg("playlist.playing")
	return root.Children(func() {
		ui.Show(func() bool { return len(all.Get()) == 0 }, func() {
			data.DataPlaceholder(nil, nil, nil, empty, nil)
		}, func() {
			list := ui.List(all, id, func(first PlaylistItem, r ui.ListRow) {
				item := func() PlaylistItem {
					if i := indexOf(all.Get(), first.ID, id); i >= 0 {
						return all.Get()[i]
					}
					return first
				}
				ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*3), s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
					ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
						playlistRow(k, item, r.Index, func() bool { return current() == first.ID }, playing)
						core.IconAction(icons.Must("x"), func() string { return removeText + " " + item().Title }, func() { remove(first.ID) })
					})
					ui.Show(r.Selected, func() {
						ui.Icon(icons.Must("check")).Style(s.Size(16, 16), s.NoShrink(true), s.TextColor(k.AccentText))
					})
				})
			}).Select(chosen).RowLabel(func(it PlaylistItem) string { return it.Title }).SelectionColor(k.Selection).Reorder(move)
			list.OnActivate(func(it PlaylistItem) {
				slog.Debug("mujica: playlist play", "id", it.ID)
				if opts.OnPlay != nil {
					opts.OnPlay(it.ID)
				}
			})
			list.Style(s.Grow(1), s.MinHeight(0), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border),
				s.Radius(theme.ControlRadius), s.Padding(d.Unit()))
			list.OnKey(func(ev ui.KeyEvent) bool {
				i := indexOf(items.Peek(), chosen.Peek(), id)
				if i < 0 {
					return false
				}
				switch {
				case ev.Mods == 0 && (ev.Key == ui.KeyDelete || ev.Key == ui.KeyBackspace):
					remove(chosen.Peek())
				case ev.Mods == ui.Alt && ev.Key == ui.KeyUp && i > 0:
					move([]int{i}, i-1)
				case ev.Mods == ui.Alt && ev.Key == ui.KeyDown && i < len(items.Peek())-1:
					move([]int{i}, i+2)
				default:
					return false
				}
				return true
			})
		})
	})
}

// playlistRow shows a track's mark, title, subtitle and length.
func playlistRow(k theme.Tokens, it func() PlaylistItem, index func() int, playing func() bool, playingText string) {
	caption := s.FontSize(core.FontSize(theme.CaptionSize))
	ui.Icon(icons.Must("grip-vertical")).Style(s.Size(14, 14), s.TextColor(k.TextMuted), s.NoShrink(true))
	ui.Box().Style(s.Width(20), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
		ui.Show(playing, func() {
			ui.Icon(core.MediaPlay).Style(s.Size(14, 14), s.TextColor(k.AccentText)).Label(playingText)
		}, func() {
			ui.Text(func() string { return fmt.Sprintf("%d", index()+1) }).Style(caption, s.TextColor(k.TextMuted), s.FontFeatures("tnum"))
		})
	})
	ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
		ui.Text(func() string { return it().Title }).Style(s.SingleLine(true), s.When(playing, s.TextColor(k.AccentText), s.FontWeight(600)))
		ui.Show(func() bool { return it().Subtitle != "" }, func() {
			ui.Text(func() string { return it().Subtitle }).Style(caption, s.TextColor(k.TextMuted), s.SingleLine(true))
		})
	})
	ui.Show(func() bool { return it().Duration > 0 }, func() {
		ui.Text(func() string { return core.MediaClock(it().Duration) }).Style(caption, s.TextColor(k.TextMuted), s.FontFeatures("tnum"))
	})
}

// playlistMove puts rows before index to; len means the end.
func playlistMove(items []PlaylistItem, rows []int, to int) []PlaylistItem {
	moved := make([]PlaylistItem, 0, len(rows))
	rest := make([]PlaylistItem, 0, len(items))
	at := to
	for i, it := range items {
		if slices.Contains(rows, i) {
			moved = append(moved, it)
			if i < to {
				at--
			}
			continue
		}
		rest = append(rest, it)
	}
	return slices.Concat(rest[:at], moved, rest[at:])
}
