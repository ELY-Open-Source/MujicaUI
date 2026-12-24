package project

import (
	"fmt"
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// KanbanColumn is one column, holding the tasks in Status.
type KanbanColumn struct {
	Status string
	// WIP limits card count; zero allows any count.
	WIP int
}

// KanbanBoardOptions configure a KanbanBoard.
type KanbanBoardOptions struct {
	// Columns follows.
	Columns  func() []KanbanColumn
	Statuses []WorkflowStatus
	Members  []ProjectMember
	Labels   []TaskLabel
	Label    string
	// OnMove runs after a card moves.
	OnMove func(move KanbanMove)
	// OnOpen runs as the user activates a card.
	OnOpen func(id string)
}

// KanbanMove identifies a moved card and its destination.
type KanbanMove struct {
	ID, From, To string
	Index        int
}

// kanbanDrag is the ID of a card being dragged.
type kanbanDrag string

type kanbanData struct {
	columns []KanbanColumn
	cols    map[string][]string
	byID    map[string]Task
}

// kanban is the state of one KanbanBoard.
type kanban struct {
	tasks *ui.Signal[[]Task]
	opts  KanbanBoardOptions
	root  ui.Element
	data  *ui.Memo[kanbanData]
	byID  *ui.Memo[map[string]Task]
	lists map[string]*ui.ListElement[string, string]
	focus string
	// problem belongs to the column problemAt.
	problem, problemAt *ui.Signal[string]
}

// KanbanBoard supports status columns, WIP limits and card moves.
func KanbanBoard(tasks *ui.Signal[[]Task], opts KanbanBoardOptions) ui.Element {
	projectRequire("KanbanBoard", opts.Label, "tasks", tasks)
	if opts.Columns == nil {
		panic("mujica: KanbanBoard needs Columns")
	}
	d := core.Density()
	label := opts.Label
	if label == "" {
		label = core.Msg("kanban_board.label")
	}
	b := &kanban{tasks: tasks, opts: opts, lists: map[string]*ui.ListElement[string, string]{},
		problem: ui.NewSignal(""), problemAt: ui.NewSignal("")}
	b.data = ui.NewMemoFunc(b.read, nil)
	ui.Effect(func() { b.data.Get() })
	b.byID = ui.NewMemoFunc(func() map[string]Task { return b.data.Get().byID }, nil)
	b.root = ui.Row().Style(s.Gap(d.Unit()*3), s.Align(s.Stretch), s.Grow(1), s.MinHeight(0)).Role(ui.RoleGroup).Label(label)
	return b.root.Children(func() {
		ui.For(func() []string {
			var out []string
			for _, col := range b.data.Get().columns {
				out = append(out, col.Status)
			}
			return out
		}, func(status string) string { return status }, b.column)
	})
}

// read checks the columns and indexes the tasks by column.
func (b *kanban) read() kanbanData {
	columns := b.opts.Columns()
	if len(columns) == 0 {
		panic("mujica: KanbanBoard needs Columns")
	}
	out := kanbanData{columns: slices.Clone(columns), cols: map[string][]string{}, byID: map[string]Task{}}
	for i, col := range columns {
		projectStatus(b.opts.Statuses, col.Status)
		if col.WIP < 0 || slices.ContainsFunc(columns[:i], func(o KanbanColumn) bool { return o.Status == col.Status }) {
			panic(fmt.Sprintf("mujica: KanbanBoard column %q repeats or has a negative WIP", col.Status))
		}
		out.cols[col.Status] = nil
	}
	for _, t := range b.tasks.Get() {
		ids, shown := out.cols[t.Status]
		if !shown {
			projectStatus(b.opts.Statuses, t.Status)
			continue
		}
		out.cols[t.Status] = append(ids, t.ID)
		out.byID[t.ID] = t
	}
	return out
}

// wip is the limit of the column status.
func (d kanbanData) wip(status string) int {
	i := slices.IndexFunc(d.columns, func(c KanbanColumn) bool { return c.Status == status })
	if i < 0 {
		return 0
	}
	return d.columns[i].WIP
}

// move puts card id into column to, ahead of before or at its end.
func (b *kanban) move(id, to, before, how string) {
	data := b.data.Peek()
	rest := slices.Clone(b.tasks.Peek())
	from := slices.IndexFunc(rest, func(t Task) bool { return t.ID == id })
	ids, shown := data.cols[to]
	if from < 0 || !shown || id == before {
		return
	}
	t := rest[from]
	if wip := data.wip(to); wip > 0 && t.Status != to && len(ids) >= wip {
		b.problem.Set(fmt.Sprintf(core.Msg("kanban_board.full"), projectStatus(b.opts.Statuses, to).Name, wip))
		b.problemAt.Set(to)
		slog.Debug("mujica: kanban_board wip refused", "id", id, "to", to)
		return
	}
	dest := slices.DeleteFunc(slices.Clone(ids), func(x string) bool { return x == id })
	rest = slices.Delete(rest, from, from+1)
	pos := func(id string) int { return slices.IndexFunc(rest, func(x Task) bool { return x.ID == id }) }
	index, at := len(dest), len(rest)
	switch {
	case before != "":
		index, at = slices.Index(dest, before), pos(before)
	case len(dest) > 0:
		at = pos(dest[len(dest)-1]) + 1
	}
	move := KanbanMove{ID: id, From: t.Status, To: to, Index: index}
	t.Status = to
	b.focus = id
	b.problem.Set("")
	b.tasks.Set(slices.Insert(rest, at, t))
	if l := b.lists[to]; l != nil && l.Valid() {
		l.Reveal(index, 0, core.Density().ControlHeight())
	}
	slog.Debug("mujica: kanban_board move", "id", id, "from", move.From, "to", to, "index", index, "by", how)
	b.root.SetChanged()
	if b.opts.OnMove != nil {
		b.opts.OnMove(move)
	}
}

// column draws a header, WIP count and virtual cards.
func (b *kanban) column(status string) {
	k := core.Tokens()
	d := core.Density()
	st := projectStatus(b.opts.Statuses, status)
	ids := func() []string { return b.data.Get().cols[status] }
	n := func() int { return len(ids()) }
	wip := func() int { return b.data.Get().wip(status) }
	over := func() bool { return wip() > 0 && n() > wip() }
	full := func() bool { return wip() > 0 && n() >= wip() }
	dragged := ui.NewSignal(false)
	box := ui.Column().Style(s.Width(d.ControlHeight()*7.5), s.NoShrink(true), s.Gap(d.Unit()*2), s.Padding(d.Unit()*2), s.Radius(theme.CardRadius),
		s.Background(k.Background), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.When(dragged, s.BorderColor(k.AccentText))).
		Role(ui.RoleGroup).Label(st.Name)
	box.OnDrop[kanbanDrag](func(id kanbanDrag, _ ui.Point) { b.move(string(id), status, "", "drag") })
	box.OnDragOver(func(_ kanbanDrag, on bool) { dragged.Set(on) })
	box.Children(func() {
		ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center), s.MinHeight(theme.MinHitSize)).Children(func() {
			statusGlyphBox(st.Group)
			ui.Text(st.Name).Style(s.Font(theme.SerifFont), s.TextColor(k.Text), s.Grow(1), s.SingleLine(true))
			ui.Show(over, func() {
				ui.Icon(icons.Must("triangle-alert")).Style(s.Size(14, 14), s.TextColor(k.Danger))
			})
			count := projectCaption(func() string {
				if wip() > 0 {
					return fmt.Sprintf("%d / %d", n(), wip())
				}
				return fmt.Sprint(n())
			}, k.TextMuted).Style(s.FontFeatures("tnum"), s.When(over, s.TextColor(k.Danger)))
			count.Label(func() string {
				if wip() > 0 {
					return fmt.Sprintf(core.Msg("kanban_board.wip"), n(), wip())
				}
				return fmt.Sprint(n())
			})
		})
		ui.Show(over, func() {
			projectCaption(func() string { return fmt.Sprintf(core.Msg("kanban_board.over"), n()-wip()) }, k.Danger).Role(ui.RoleStatus)
		}, func() {
			ui.Show(func() bool { return full() && b.problem.Get() != "" && b.problemAt.Get() == status }, func() {
				projectCaption(b.problem.Get, k.Danger).Role(ui.RoleStatus)
			})
		})
		ui.Show(func() bool { return n() == 0 }, func() {
			projectCaption(core.Msg("kanban_board.empty"), k.TextMuted).Style(s.Padding(d.Unit() * 2))
		})
		list := ui.List(ids, func(id string) string { return id }, func(id string, _ ui.ListRow) { b.card(status, id) })
		list.Style(s.Grow(1), s.MinHeight(d.ControlHeight()*3))
		b.lists[status] = list
	})
}

// card is a draggable IssueCard that the keys move.
func (b *kanban) card(status, id string) {
	k := core.Tokens()
	d := core.Density()
	cell := ui.Box().Style(s.PaddingY(d.Unit()))
	cell.OnDrop[kanbanDrag](func(from kanbanDrag, _ ui.Point) { b.move(string(from), status, id, "drag") })
	line := ui.NewSignal(false)
	cell.OnDragOver(func(v kanbanDrag, over bool) { line.Set(over) })
	cell.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if line.Peek() {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 2}, k.AccentText, 1)
		}
	})
	ui.Effect(func() {
		line.Get()
		cell.Repaint()
	})
	cell.Children(func() {
		card := IssueCard(projectRow(b.byID, id), IssueCardOptions{Statuses: b.opts.Statuses, Members: b.opts.Members, Labels: b.opts.Labels,
			OnOpen: func() {
				if b.opts.OnOpen != nil {
					b.opts.OnOpen(id)
				}
			}})
		card.Drag(kanbanDrag(id))
		if b.focus == id {
			card.AutoFocus()
			b.focus = ""
		}
		card.OnKey(func(ev ui.KeyEvent) bool { return ev.Mods == ui.Alt && b.key(status, id, ev.Key) })
	})
}

// key moves a card by an arrow and reports whether it took the key.
func (b *kanban) key(status, id string, key ui.Key) bool {
	data := b.data.Peek()
	ci := slices.IndexFunc(data.columns, func(c KanbanColumn) bool { return c.Status == status })
	idx := data.cols[status]
	i := slices.Index(idx, id)
	at := func(ids []string, i int) string {
		if i < 0 || i >= len(ids) {
			return ""
		}
		return ids[i]
	}
	side := func(by int) bool {
		if ci+by < 0 || ci+by >= len(data.columns) {
			return false
		}
		to := data.columns[ci+by].Status
		b.move(id, to, at(data.cols[to], i), "keys")
		return true
	}
	switch {
	case key == ui.KeyUp && i > 0:
		b.move(id, status, at(idx, i-1), "keys")
	case key == ui.KeyDown && i < len(idx)-1:
		b.move(id, status, at(idx, i+2), "keys")
	case key == ui.KeyLeft:
		return side(-1)
	case key == ui.KeyRight:
		return side(1)
	default:
		return false
	}
	return true
}
