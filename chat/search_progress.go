package chat

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// SearchStage describes one caller-owned search step.
type SearchStage struct {
	// ID identifies the step; required, unique.
	ID    string
	Label string
	Done  bool
}

// SearchProgressOptions describe the caller's search.
type SearchProgressOptions struct {
	// Query is the keyword searched; required.
	Query func() string
	// Read and Total count read and discovered sources.
	Read, Total func() int
	Stages      func() []SearchStage
	// Done folds progress into a summary users can reopen.
	Done func() bool
}

// searchState is what a SearchProgress shows.
type searchState struct {
	query       string
	read, total int
	done        bool
}

// SearchProgress displays keywords, read counts and collapsible stages.
func SearchProgress(opts SearchProgressOptions) ui.Element {
	const bounds = "mujica: SearchProgress needs a Query and 0 <= Read <= Total"
	if opts.Query == nil {
		panic(bounds)
	}
	count := func(fn func() int) int {
		if fn == nil {
			return 0
		}
		return fn()
	}
	state := ui.NewMemo(func() searchState {
		st := searchState{opts.Query(), count(opts.Read), count(opts.Total), opts.Done != nil && opts.Done()}
		if st.query == "" || st.read < 0 || st.total < 0 || st.read > st.total {
			panic(bounds)
		}
		return st
	})
	key := func(st SearchStage) string { return st.ID }
	stages := ui.NewMemoFunc(func() []SearchStage {
		if opts.Stages == nil {
			return nil
		}
		list := opts.Stages()
		core.Unique(list, key, "mujica: SearchProgress")
		return list
	}, func(_, _ []SearchStage) bool { return false })
	done := func() bool { return state.Get().done }
	// Finishing folds it once; the user may open it again.
	open := ui.NewSignal(!ui.Untrack(done))
	ui.Watch(done, func(now, _ bool) {
		open.Set(!now)
		if now {
			slog.Debug("mujica: search_progress complete", "read", ui.Untrack(state.Get).read)
		} else {
			slog.Debug("mujica: search_progress restart")
		}
	})
	title := func() string {
		st := state.Get()
		if st.done {
			return fmt.Sprintf(core.Msg("search_progress.done"), st.query, st.read)
		}
		return fmt.Sprintf(core.Msg("search_progress.searching"), st.query)
	}
	k := core.Tokens()
	u := core.Density().Unit()
	small := s.FontSize(core.FontSize(theme.CaptionSize))
	root := ui.Column().Style(s.MinWidth(0))
	return root.Children(func() {
		data.Collapsible(open, data.CollapsibleOptions{Title: title, Trigger: func() {
			ui.Row().Style(s.Gap(u*2), s.Align(s.Center), s.TextColor(k.TextMuted)).Children(func() {
				ui.Show(done, func() {
					ui.Icon(icons.Must("search")).Style(s.Size(14, 14))
				}, func() {
					core.Spinner(core.SpinnerOptions{Size: 14, Label: title})
				})
				ui.Text(title).Style(small, s.SingleLine(true))
			})
		}}, func() {
			ui.Text(func() string {
				st := state.Get()
				return fmt.Sprintf(core.Msg("search_progress.read"), st.read, st.total)
			}).
				Style(small, s.FontFeatures("tnum"), s.TextColor(k.TextMuted))
			ui.Column().Style(s.Gap(u)).Role(ui.RoleList).Children(func() {
				ui.For(stages, key, func(first SearchStage) {
					now := func() SearchStage {
						for _, st := range stages.Get() {
							if st.ID == first.ID {
								return st
							}
						}
						return first
					}
					finished := func() bool { return now().Done }
					ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Role(ui.RoleListItem).Children(func() {
						ui.Show(finished, func() {
							ui.Icon(icons.Must("check")).Style(s.Size(14, 14), s.TextColor(k.Success))
						}, func() {
							ui.Icon(icons.Must("circle")).Style(s.Size(14, 14), s.TextColor(k.TextMuted))
						})
						ui.Text(func() string { return now().Label }).Style(small, s.When(func() bool { return !finished() }, s.TextColor(k.TextMuted)))
					})
				})
			})
		}).OnChange(func() {
			root.SetChanged()
			slog.Debug("mujica: search_progress fold", "open", open.Peek())
		})
	})
}
