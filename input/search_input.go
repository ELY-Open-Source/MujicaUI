package input

import (
	"cmp"
	"fmt"
	"log/slog"
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// SearchInputOptions configure a SearchInput.
type SearchInputOptions struct {
	// Placeholder is empty for the built-in "Search" or "Find".
	Placeholder string
	// Label names the field; empty uses the placeholder.
	Label string
	// Find turns on find-bar mode: match count, previous and next.
	Find bool
	// Matches follows and is how many matches the caller found for the query.
	Matches func() int
	// Current is the chosen match index; Find mode requires it and keeps it inside Matches.
	Current *ui.Signal[int]
	// OnMove runs after the user went to another match, which OnChange does not hear.
	OnMove func()
	// OnSubmit runs on Enter, which goes to the next match in Find mode instead.
	OnSubmit func()
}

// SearchInput is a search field with clear, or a find bar with match navigation; in is the text field inside root.
func SearchInput(query *ui.Signal[string], opts SearchInputOptions) (root, in ui.Element) {
	if query == nil {
		panic("mujica: SearchInput needs a query")
	}
	if opts.Find && opts.Current == nil {
		panic("mujica: SearchInput Find mode needs Current")
	}
	matches := ui.NewMemo(func() int {
		n := optional(opts.Matches)()
		if n < 0 {
			panic("mujica: SearchInput Matches is negative")
		}
		return n
	})
	place := core.Msg("search_input.search")
	if opts.Find {
		place = core.Msg("search_input.find")
	}
	place = cmp.Or(opts.Placeholder, place)
	return textInputFrame(textInputLook{}, func(root, frame ui.Element) ui.Element {
		step, submit := searchInputStep(frame, matches, opts), opts.OnSubmit
		if opts.Find {
			submit = func() { step(1) }
		}
		ui.Icon(icons.Must("search")).Style(iconSize(16), s.TextColor(core.Tokens().TextMuted))
		ed := ui.TextInputBase(query).Placeholder(place).OnSubmit(submit).OnChange(func() { root.SetChanged() })
		ed.Label(cmp.Or(opts.Label, place)).Style(textInputRoom(10))
		textInputClear(frame, ed.Element, func() bool { return query.Get() != "" }, func() {
			query.Set("")
			slog.Debug("mujica: search_input clear")
			root.SetChanged()
		})
		if opts.Find {
			ed.OnKey(func(ev ui.KeyEvent) bool {
				if ev.Key != ui.KeyEnter || ev.Mods != ui.Shift {
					return false
				}
				step(-1)
				return true
			})
			searchInputFindControls(query, matches, opts.Current, step)
		}
		return ed.Element
	})
}

// searchInputStep keeps Current inside the matches and returns what moves it, by the shortcuts too.
func searchInputStep(frame ui.Element, matches *ui.Memo[int], opts SearchInputOptions) func(d int) {
	// Read without Find too, so that a bad count panics.
	ui.Watch(func() [2]int {
		if !opts.Find {
			return [2]int{matches.Get()}
		}
		return [2]int{matches.Get(), opts.Current.Get()}
	}, func(now, _ [2]int) {
		if fit := max(0, min(now[1], now[0]-1)); fit != now[1] {
			opts.Current.Set(fit)
		}
	})
	if !opts.Find {
		return nil
	}
	disabled := core.Disabled(frame)
	step := func(d int) {
		n := matches.Peek()
		if n == 0 || disabled() {
			return
		}
		opts.Current.Set((opts.Current.Peek() + d + n) % n)
		slog.Debug("mujica: search_input move", "current", opts.Current.Peek())
		if opts.OnMove != nil {
			opts.OnMove()
		}
	}
	mods, key := ui.Modifiers(0), ui.KeyF3
	if runtime.GOOS == "darwin" {
		mods, key = ui.Cmd, ui.KeyG
	}
	ui.Shortcut(mods, key, func() { step(1) })
	ui.Shortcut(ui.Shift|mods, key, func() { step(-1) })
	return step
}

// searchInputFindControls shows the match count with previous and next buttons.
func searchInputFindControls(query *ui.Signal[string], matches *ui.Memo[int], current *ui.Signal[int], step func(int)) {
	k, none, count := core.Tokens(), core.Msg("search_input.none"), core.Msg("search_input.count")
	ui.Text(func() string {
		switch n := matches.Get(); {
		case query.Get() == "":
			return ""
		case n > 0:
			return fmt.Sprintf(count, max(0, min(current.Get(), n-1))+1, n)
		}
		return none
	}).Style(s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)), s.FontFeatures("tnum"), s.SingleLine(true), s.NoShrink(true)).
		Role(ui.RoleStatus)
	ui.Box().Style(s.Width(theme.BorderWidth), s.Height(16), s.Background(k.Border), s.NoShrink(true))
	for _, b := range []struct {
		icon, name string
		by         int
	}{{"chevron-up", "search_input.previous", -1}, {"chevron-down", "search_input.next", 1}} {
		IconButton(icons.Must(b.icon), core.Msg(b.name), func() { step(b.by) }, IconButtonOptions{Variant: func() ButtonVariant { return Ghost }}).
			Disabled(func() bool { return matches.Get() == 0 }).
			Style(s.Size(s.Length(theme.MinHitSize), s.Length(theme.MinHitSize)), s.MinHeight(theme.MinHitSize))
	}
}
