package project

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

// SubtaskListOptions configure a SubtaskList.
type SubtaskListOptions struct {
	Label string
}

// subtaskDrag is the ID of a subtask being dragged.
type subtaskDrag string

type subtaskData struct {
	ids  []string
	byID map[string]Subtask
	done int
}

// SubtaskList edits and reorders subtasks with completion progress.
func SubtaskList(subs *ui.Signal[[]Subtask], opts SubtaskListOptions) ui.Element {
	projectRequire("SubtaskList", opts.Label, "subs", subs)
	k := core.Tokens()
	d := core.Density()
	label := opts.Label
	if label == "" {
		label = core.Msg("subtask_list.label")
	}
	data := ui.NewMemoFunc(func() subtaskData {
		all := subs.Get()
		out := subtaskData{ids: make([]string, len(all)), byID: make(map[string]Subtask, len(all))}
		for i, t := range all {
			if _, seen := out.byID[t.ID]; seen || t.ID == "" {
				panic(fmt.Sprintf("mujica: SubtaskList subtask %q is empty or repeated", t.ID))
			}
			out.ids[i], out.byID[t.ID] = t.ID, t
			if t.Done {
				out.done++
			}
		}
		return out
	}, nil)
	ui.Effect(func() { data.Get() })
	byID := ui.NewMemoFunc(func() map[string]Subtask { return data.Get().byID }, nil)
	col := ui.Column().Style(s.Gap(d.Unit() * 2)).Role(ui.RoleGroup).Label(label)
	store := func(next []Subtask) {
		subs.Set(next)
		col.SetChanged()
	}
	index := func(id string) int {
		return slices.IndexFunc(subs.Peek(), func(o Subtask) bool { return o.ID == id })
	}
	var list *ui.ListElement[string, string]
	move := func(from, to int, how string) {
		all := subs.Peek()
		if from < 0 || to < 0 || to >= len(all) || from == to {
			return
		}
		step := all[from]
		store(slices.Insert(slices.Delete(slices.Clone(all), from, from+1), to, step))
		list.Reveal(to, 0, d.ControlHeight())
		slog.Debug("mujica: subtask_list move", "id", step.ID, "to", to, "by", how)
	}
	draft := ui.NewSignal("")
	row := func(id string, _ ui.ListRow) {
		item := projectRow(byID, id)
		title := func() string { return item().Title }
		dragged := ui.NewSignal(false)
		line := ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Gap(d.Unit()*2), s.Align(s.Center), s.When(dragged.Get, s.Background(k.Selection))).Role(ui.RoleListItem)
		line.OnDrop[subtaskDrag](func(from subtaskDrag, _ ui.Point) { move(index(string(from)), index(id), "drag") })
		line.OnDragOver(func(_ subtaskDrag, on bool) { dragged.Set(on) })
		line.Children(func() {
			grip := ui.Box().Style(s.Size(s.Length(theme.MinHitSize), s.Length(theme.MinHitSize)), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorGrab)).
				Label(func() string { return fmt.Sprintf(core.Msg("subtask_list.drag"), title()) })
			grip.Drag(subtaskDrag(id))
			grip.Children(func() {
				ui.Icon(icons.Must("grip-vertical")).Style(s.Size(14, 14), s.TextColor(k.TextMuted))
			})
			done := projectMirror(func() bool { return item().Done }, projectSame[bool])
			box := input.Checkbox(done, title, input.CheckboxOptions{})
			box.OnChange(func() {
				if i := index(id); i >= 0 {
					next := slices.Clone(subs.Peek())
					next[i].Done = done.Peek()
					store(next)
				}
			})
			box.OnKey(func(ev ui.KeyEvent) bool {
				if ev.Mods != ui.Alt || ev.Key != ui.KeyUp && ev.Key != ui.KeyDown {
					return false
				}
				by := 1
				if ev.Key == ui.KeyUp {
					by = -1
				}
				i := index(id)
				move(i, i+by, "keys")
				return true
			})
			ui.Spacer()
			core.IconAction(icons.Must("x"), func() string { return fmt.Sprintf(core.Msg("subtask_list.remove"), title()) }, func() {
				if i := index(id); i >= 0 {
					slog.Debug("mujica: subtask_list remove", "id", id)
					store(slices.Delete(slices.Clone(subs.Peek()), i, i+1))
				}
			})
		})
	}
	return col.Children(func() {
		ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
			frac := func() float64 {
				if v := data.Get(); len(v.ids) > 0 {
					return float64(v.done) / float64(len(v.ids))
				}
				return 0
			}
			ui.Box().Style(s.Grow(1)).Children(func() { projectBar(frac, label) })
			projectCaption(func() string {
				v := data.Get()
				return fmt.Sprintf(core.Msg("subtask_list.progress"), v.done, len(v.ids))
			}, k.TextMuted).Style(s.FontFeatures("tnum"))
		})
		list = ui.List(func() []string { return data.Get().ids }, func(id string) string { return id }, row)
		list.Style(s.Height(func() float32 { return min(float32(len(data.Get().ids)), 8) * d.ControlHeight() }))
		placeholder := core.Msg("subtask_list.add")
		input.TextInput(draft, input.TextInputOptions{Placeholder: placeholder, Label: placeholder, OnSubmit: func() {
			if title := strings.TrimSpace(draft.Peek()); title != "" {
				store(append(slices.Clone(subs.Peek()), Subtask{ID: subtaskNewID(subs.Peek()), Title: title}))
				draft.Set("")
				slog.Debug("mujica: subtask_list add")
			}
		}})
	})
}

// subtaskNewID returns an ID no subtask uses.
func subtaskNewID(subs []Subtask) string {
	for n := len(subs) + 1; ; n++ {
		id := fmt.Sprintf("sub-%d", n)
		if !slices.ContainsFunc(subs, func(s Subtask) bool { return s.ID == id }) {
			return id
		}
	}
}
