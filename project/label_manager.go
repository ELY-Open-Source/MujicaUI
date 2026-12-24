package project

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// LabelManagerOptions configure a LabelManager.
type LabelManagerOptions struct {
	Label string
}

// labelManager is the state of one LabelManager.
type labelManager struct {
	labels               *ui.Signal[[]TaskLabel]
	selected             *ui.Signal[[]string]
	root                 ui.Element
	editing, name, draft *ui.Signal[string]
	problem              *ui.Signal[string]
}

type labelData struct {
	ids  []string
	byID map[string]TaskLabel
}

// LabelManager edits labels and stores chosen IDs in selected.
func LabelManager(labels *ui.Signal[[]TaskLabel], selected *ui.Signal[[]string], opts LabelManagerOptions) ui.Element {
	projectRequire("LabelManager", opts.Label, "labels", labels)
	projectRequire("LabelManager", opts.Label, "selected", selected)
	k := core.Tokens()
	d := core.Density()
	label := opts.Label
	if label == "" {
		label = core.Msg("label_manager.label")
	}
	data := ui.NewMemoFunc(func() labelData {
		all := labels.Get()
		out := labelData{ids: make([]string, len(all)), byID: make(map[string]TaskLabel, len(all))}
		for i, l := range all {
			datetime.EventTone(k, l.Color)
			if _, known := out.byID[l.ID]; known || l.ID == "" {
				panic("mujica: LabelManager needs unique non-empty IDs")
			}
			out.ids[i], out.byID[l.ID] = l.ID, l
		}
		return out
	}, nil)
	byID := ui.NewMemoFunc(func() map[string]TaskLabel { return data.Get().byID }, nil)
	chosen := ui.NewMemoFunc(func() map[string]bool {
		out := map[string]bool{}
		for _, id := range selected.Get() {
			if _, ok := byID.Get()[id]; !ok {
				panic("mujica: LabelManager selection contains an unknown ID")
			}
			out[id] = true
		}
		return out
	}, nil)
	ui.Effect(func() { chosen.Get() })
	m := &labelManager{labels: labels, selected: selected, editing: ui.NewSignal(""), name: ui.NewSignal(""),
		draft: ui.NewSignal(""), problem: ui.NewSignal("")}
	m.root = ui.Column().Style(s.Gap(d.Unit() * 2)).Role(ui.RoleGroup).Label(label)
	return m.root.Children(func() {
		list := ui.List(func() []string { return data.Get().ids }, func(id string) string { return id }, func(id string, _ ui.ListRow) {
			m.row(id, projectRow(byID, id), func() bool { return chosen.Get()[id] })
		})
		list.Style(s.Height(func() float32 { return min(float32(len(data.Get().ids)), 8) * d.ControlHeight() }))
		ui.Show(func() bool { return len(data.Get().ids) == 0 }, func() {
			ui.Text(core.Msg("label_manager.empty")).Style(s.TextColor(k.TextMuted))
		})
		placeholder := core.Msg("label_manager.new")
		// The rename field shows the problem while a label is being edited.
		input.TextInput(m.draft, input.TextInputOptions{Placeholder: placeholder, Label: placeholder, OnSubmit: m.create,
			Error: m.problem.Get})
	})
}

func (m *labelManager) index(id string) int {
	return slices.IndexFunc(m.labels.Peek(), func(l TaskLabel) bool { return l.ID == id })
}

func (m *labelManager) taken(name, except string) bool {
	return slices.ContainsFunc(m.labels.Peek(), func(l TaskLabel) bool { return l.ID != except && strings.EqualFold(l.Name, name) })
}

// change edits one label and reports it.
func (m *labelManager) change(id string, edit func(*TaskLabel)) {
	if i := m.index(id); i >= 0 {
		next := slices.Clone(m.labels.Peek())
		edit(&next[i])
		m.labels.Set(next)
		m.root.SetChanged()
	}
}

func (m *labelManager) create() {
	name := strings.TrimSpace(m.draft.Peek())
	switch {
	case name == "":
	case m.taken(name, ""):
		m.problem.Set(fmt.Sprintf(core.Msg("label_manager.taken"), name))
	default:
		all := m.labels.Peek()
		l := TaskLabel{ID: labelNewID(all), Name: name, Color: datetime.EventColor(len(all) % 6)}
		m.labels.Set(append(slices.Clone(all), l))
		m.draft.Set("")
		m.problem.Set("")
		m.root.SetChanged()
		slog.Debug("mujica: label_manager create", "id", l.ID)
	}
}

func (m *labelManager) remove(id string) {
	i := m.index(id)
	if i < 0 {
		return
	}
	slog.Debug("mujica: label_manager delete", "id", id)
	// The selection goes first: it may not name a label that is gone.
	m.selected.Set(slices.DeleteFunc(slices.Clone(m.selected.Peek()), func(x string) bool { return x == id }))
	m.labels.Set(slices.Delete(slices.Clone(m.labels.Peek()), i, i+1))
	m.root.SetChanged()
}

// row is a label with its check swatch and actions.
func (m *labelManager) row(id string, item func() TaskLabel, on func() bool) {
	k := core.Tokens()
	d := core.Density()
	name := func() string { return item().Name }
	ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
		checked := projectMirror(on, projectSame[bool])
		box := ui.CheckboxBase(checked).Label(name)
		box.Style(s.Size(s.Length(theme.MinHitSize), s.Length(theme.MinHitSize)), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.ControlRadius))
		box.Draw(func(p *ui.Painter, r ui.Rect) {
			labelSwatch(p, r, datetime.EventTone(k, item().Color), checked.Peek(), k)
		})
		ui.Effect(func() {
			item()
			checked.Get()
			box.Repaint()
		})
		box.OnChange(func() {
			next := slices.DeleteFunc(slices.Clone(m.selected.Peek()), func(x string) bool { return x == id })
			if checked.Peek() {
				next = append(next, id)
			}
			m.selected.Set(next)
			m.root.SetChanged()
			slog.Debug("mujica: label_manager select", "id", id, "selected", checked.Peek())
		})
		ui.Show(func() bool { return m.editing.Get() == id }, func() { m.editRow(id, item) }, func() {
			ui.Text(name).Style(s.Grow(1), s.TextColor(k.Text), s.SingleLine(true), s.Ellipsis("…"))
			core.IconAction(icons.Must("palette"), func() string { return fmt.Sprintf(core.Msg("label_manager.edit"), name()) }, func() {
				m.name.Set(item().Name)
				m.problem.Set("")
				m.editing.Set(id)
			})
			core.IconAction(icons.Must("trash-2"), func() string { return fmt.Sprintf(core.Msg("label_manager.delete"), name()) }, func() { m.remove(id) })
		})
	})
}

// editRow renames a label and picks its color.
func (m *labelManager) editRow(id string, item func() TaskLabel) {
	k := core.Tokens()
	d := core.Density()
	done := func() {
		m.problem.Set("")
		m.editing.Set("")
	}
	submit := func() {
		name := strings.TrimSpace(m.name.Peek())
		switch {
		case name == "":
			return
		case m.taken(name, id):
			m.problem.Set(fmt.Sprintf(core.Msg("label_manager.taken"), name))
			return
		case name != item().Name:
			m.change(id, func(l *TaskLabel) { l.Name = name })
			slog.Debug("mujica: label_manager rename", "id", id)
		}
		done()
	}
	ui.Column().Style(s.Grow(1), s.Gap(d.Unit())).Children(func() {
		_, in := input.TextInput(m.name, input.TextInputOptions{Label: core.Msg("label_manager.name"), Error: m.problem.Get, OnSubmit: submit})
		in.AutoFocus().OnKey(func(ev ui.KeyEvent) bool {
			if ev.Key != ui.KeyEscape || ev.Mods != 0 {
				return false
			}
			done()
			return true
		})
		ui.Row().Style(s.Gap(d.Unit())).Role(ui.RoleRadioGroup).Label(core.Msg("label_manager.color")).Children(func() {
			picked := projectMirror(func() datetime.EventColor { return item().Color }, projectSame[datetime.EventColor])
			for i := range 6 {
				col := datetime.EventColor(i)
				b := ui.RadioBase(picked, col).Label(core.Msg(labelColorKeys[i]))
				b.Style(s.Size(s.Length(theme.MinHitSize), s.Length(theme.MinHitSize)), s.Radius(theme.ControlRadius))
				b.Draw(func(p *ui.Painter, r ui.Rect) { labelSwatch(p, r, datetime.EventTone(k, col), picked.Peek() == col, k) })
				ui.Effect(func() {
					picked.Get()
					b.Repaint()
				})
				b.OnChange(func() {
					m.change(id, func(l *TaskLabel) { l.Color = col })
					slog.Debug("mujica: label_manager color", "id", id, "color", col)
				})
			}
		})
	})
}

var labelColorKeys = [...]string{"label_manager.accent", "label_manager.info", "label_manager.success", "label_manager.warning",
	"label_manager.danger", "label_manager.neutral"}

// labelSwatch draws a color dot with a selection check.
func labelSwatch(p *ui.Painter, r ui.Rect, col s.Color, on bool, k theme.Tokens) {
	box := ui.Rect{X: r.X + r.W/2 - 8, Y: r.Y + r.H/2 - 8, W: 16, H: 16}
	p.Fill(box, col, 8)
	if on {
		internal.Mark(p, ui.Rect{X: box.X + 2, Y: box.Y + 2, W: 12, H: 12}, "check", k.Surface)
	}
}

// labelNewID returns an ID no label uses.
func labelNewID(labels []TaskLabel) string {
	for n := len(labels) + 1; ; n++ {
		id := fmt.Sprintf("label-%d", n)
		if !slices.ContainsFunc(labels, func(l TaskLabel) bool { return l.ID == id }) {
			return id
		}
	}
}
