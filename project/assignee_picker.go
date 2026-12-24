package project

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// AssigneePickerOptions configure an AssigneePicker.
type AssigneePickerOptions struct {
	// Max limits selections; zero allows any number.
	Max   int
	Label string
}

// AssigneePicker searches and selects members, showing their avatars.
func AssigneePicker(ids *ui.Signal[[]string], members []ProjectMember, opts AssigneePickerOptions) ui.Element {
	projectRequire("AssigneePicker", opts.Label, "ids", ids)
	if opts.Max < 0 {
		panic("mujica: AssigneePicker Max must be non-negative")
	}
	byID := make(map[string]ProjectMember, len(members))
	options := make([]input.SelectOption[string], len(members))
	for i, m := range members {
		if _, exists := byID[m.ID]; exists || m.ID == "" {
			panic("mujica: AssigneePicker needs unique non-empty IDs")
		}
		byID[m.ID] = m
		options[i] = input.SelectOption[string]{Value: m.ID, Label: m.Name}
	}
	ui.Effect(func() {
		seen := map[string]bool{}
		for _, id := range ids.Get() {
			if _, ok := byID[id]; !ok {
				panic("mujica: AssigneePicker selection contains an unknown ID")
			}
			if seen[id] {
				panic("mujica: AssigneePicker selection contains duplicate IDs")
			}
			seen[id] = true
		}
	})
	d := core.Density()
	label := opts.Label
	if label == "" {
		label = core.Msg("assignee_picker.label")
	}
	open := ui.NewSignal(false)
	row := ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center))
	report := func() {
		slog.Debug("mujica: assignee_picker change", "count", len(ids.Peek()))
		row.SetChanged()
	}
	edit := func(v []string) {
		if !slices.Equal(v, ids.Peek()) {
			ids.Set(v)
			report()
		}
	}
	return row.Children(func() {
		items := func() []display.AvatarItem {
			chosen := ids.Get()
			out := make([]display.AvatarItem, min(3, len(chosen)))
			for i := range out {
				out[i] = display.AvatarItem{ID: chosen[i], Name: byID[chosen[i]].Name}
			}
			return out
		}
		ui.Show(func() bool { return len(ids.Get()) > 0 }, func() {
			display.AvatarGroup(items, display.AvatarGroupOptions{Max: 3, Size: 28})
		})
		trigger := ui.ButtonBase().Role(ui.RolePopUpButton).Label(label).OnClick(func() { open.Set(!open.Peek()) })
		trigger.OnKey(func(ev ui.KeyEvent) bool {
			chosen := ids.Peek()
			switch {
			case ev.Mods != 0:
				return false
			case ev.Key == ui.KeyDown && !open.Peek():
				open.Set(true)
			case ev.Key == ui.KeyBackspace && len(chosen) > 0:
				edit(slices.Clone(chosen[:len(chosen)-1]))
			default:
				return false
			}
			return true
		})
		input.SelectField(trigger, open.Get, func() {
			tagged := func() []input.SelectOption[string] {
				chosen := ids.Get()
				out := make([]input.SelectOption[string], min(2, len(chosen)))
				for i := range out {
					out[i] = input.SelectOption[string]{Value: chosen[i], Label: byID[chosen[i]].Name}
				}
				return out
			}
			input.MultiSelectTags(ids, tagged, input.MultiSelectOptions{MaxTags: 2,
				Placeholder: core.Msg("assignee_picker.placeholder")}).OnChange(report)
		})
		size := trigger.Size()
		window := ui.Current().Size()
		core.CloseBlocked(trigger, open, nil, func() {
			ui.PopoverBase(trigger, open, func(panel ui.Element) {
				input.SelectPanel(panel, label).Style(
					s.MinWidth(func() float32 { return min(window.Get().Width-8, size.Get().Width) }),
					s.MaxWidth(func() float32 { return max(1, window.Get().Width-8) }),
					s.MaxHeight(func() float32 { return max(1, window.Get().Height-8) }))
				height := func() float32 { return window.Get().Height }
				assigneePopup(ids, options, opts.Max, height, edit)
			}, ui.Placement{Offset: 4})
		})
	})
}

// assigneePopup is made anew on each opening, and its query with it; its list is virtualized.
func assigneePopup(ids *ui.Signal[[]string], options []input.SelectOption[string], limit int, height func() float32, edit func([]string)) {
	d, k := core.Density(), core.Tokens()
	query, focus := ui.NewSignal(""), ui.NewSignal("")
	labels := make(map[string]string, len(options))
	for _, o := range options {
		labels[o.Value] = o.Label
	}
	shown := ui.NewMemoFunc(func() []input.SelectOption[string] {
		q := strings.ToLower(strings.TrimSpace(query.Get()))
		return slices.DeleteFunc(slices.Clone(options), func(o input.SelectOption[string]) bool { return !strings.Contains(strings.ToLower(o.Label), q) })
	}, nil)
	rows := ui.NewMemoFunc(func() []string {
		out := make([]string, len(shown.Get()))
		for i, o := range shown.Get() {
			out[i] = o.Value
		}
		return out
	}, nil)
	selected := ui.NewMemoFunc(func() map[string]bool {
		out := map[string]bool{}
		for _, id := range ids.Get() {
			out[id] = true
		}
		return out
	}, nil)
	count := ui.NewMemo(func() int {
		n := 0
		for _, id := range rows.Get() {
			if selected.Get()[id] {
				n++
			}
		}
		return n
	})
	full := func() bool { return limit > 0 && len(ids.Get()) >= limit }
	state := ui.NewMemo(func() internal.CheckState {
		switch n := count.Get(); {
		case n == len(rows.Get()):
			return internal.Checked
		case n > 0:
			return internal.Mixed
		}
		return internal.Unchecked
	})
	allOff := func() bool { return full() && count.Get() == 0 }
	var list *ui.ListElement[string, string]
	var all ui.Element
	// next skips choices disabled by the selection limit.
	next := func(from, direction int) int {
		at, chosen, stop := rows.Peek(), ids.Peek(), limit > 0 && len(ids.Peek()) >= limit
		for i := from + direction; i >= 0 && i < len(at); i += direction {
			if !stop || slices.Contains(chosen, at[i]) {
				return i
			}
		}
		return from
	}
	goTo := func(i int) {
		focus.Set(rows.Peek()[i])
		list.ScrollTo(i, 0)
	}
	row := func(id string, r ui.ListRow) {
		var cb ui.Element
		ui.Row().Style(s.MinHeight(d.ControlHeight())).Children(func() {
			cb = input.MultiSelectCheck(func() internal.CheckState {
				if selected.Get()[id] {
					return internal.Checked
				}
				return internal.Unchecked
			}, labels[id], func(on bool) { edit(input.MultiSelectSet(ids.Peek(), id, on)) }).
				Disabled(func() bool { return full() && !selected.Get()[id] })
		})
		cb.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 {
				return false
			}
			i := r.Index()
			to := i
			switch ev.Key {
			case ui.KeyDown:
				to = next(i, 1)
			case ui.KeyUp:
				to = next(i, -1)
			case ui.KeyHome:
				to = next(-1, 1)
			case ui.KeyEnd:
				to = next(len(rows.Peek()), -1)
			default:
				return false
			}
			if to != i {
				goTo(to)
			}
			return true
		})
		ui.Watch(func() bool { return focus.Get() == id }, func(here, _ bool) {
			if here {
				cb.Focus()
				focus.Set("")
			}
		})
	}
	ui.ScrollView().Style(s.MaxHeight(func() float32 { return max(1, height()-24) })).Children(func() {
		search := input.SelectSearch(query, core.Msg("multi_select.search"))
		search.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Key != ui.KeyDown || ev.Mods != 0 || len(rows.Peek()) == 0 || allOff() {
				return false
			}
			all.Focus()
			return true
		})
		ui.Show(func() bool { return len(rows.Get()) == 0 }, func() { input.SelectNote(core.Msg("multi_select.no_results")) }, func() {
			ui.Row().Style(s.MinHeight(d.ControlHeight())).Children(func() {
				all = input.MultiSelectCheck(state.Get, core.Msg("multi_select.all"), func(on bool) {
					edit(input.MultiSelectAll(ids.Peek(), shown.Peek(), on, limit))
				}).Disabled(allOff)
			})
			all.OnKey(func(ev ui.KeyEvent) bool {
				if ev.Key != ui.KeyDown || ev.Mods != 0 {
					return false
				}
				if to := next(-1, 1); to >= 0 {
					goTo(to)
				}
				return true
			})
			list = ui.List(rows.Get, func(id string) string { return id }, row)
			list.Style(s.Padding(4), s.Height(func() float32 {
				// The 8 is the padding, which would else cut the last row.
				return min(240, 8+min(float32(len(rows.Get()))*d.ControlHeight(), max(d.ControlHeight(), height()-140)))
			}))
			ui.Watch(query.Get, func(_, _ string) { list.ScrollTo(0, s.Start) })
			if limit > 0 {
				ui.Text(func() string { return fmt.Sprintf(core.Msg("multi_select.limit"), len(ids.Get()), limit) }).
					Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
			}
		})
	})
}
