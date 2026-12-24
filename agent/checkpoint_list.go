package agent

import (
	"fmt"
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Checkpoint is a saved point to roll back to.
type Checkpoint struct {
	ID    string
	Label string
	Note  string
}

// CheckpointListOptions configure a CheckpointList.
type CheckpointListOptions struct {
	// MaxHeight caps the scrolling list; zero means 360.
	MaxHeight float32
}

// CheckpointList marks the current point and confirms rollbacks.
func CheckpointList[V ui.ListValue[Checkpoint]](current *ui.Signal[string], points V, opts CheckpointListOptions) ui.Element {
	if current == nil {
		panic("mujica: CheckpointList needs current")
	}
	read := core.List[Checkpoint](points)
	if read == nil {
		panic("mujica: CheckpointList requires non-nil points")
	}
	if opts.MaxHeight < 0 {
		panic("mujica: CheckpointList MaxHeight is negative")
	}
	maxH := opts.MaxHeight
	if maxH == 0 {
		maxH = 360
	}
	checked := ui.NewMemoFunc(func() []Checkpoint {
		v := read()
		seen := map[string]bool{}
		for i, p := range v {
			if p.ID == "" || p.Label == "" || seen[p.ID] {
				panic(fmt.Sprintf("mujica: CheckpointList point %d needs a unique ID and a Label", i))
			}
			seen[p.ID] = true
		}
		return v
	}, nil)
	ids, at := agentByID(checked.Get, func(p Checkpoint) string { return p.ID })
	k := core.Tokens()
	asking, target := ui.NewSignal(false), ui.NewSignal("")
	format := core.Msg("checkpoint_list.confirm")
	warning, rollback := core.Msg("checkpoint_list.warning"), core.Msg("checkpoint_list.rollback")
	root := ui.Column().Style(s.NoShrink(true)).Label(core.Msg("checkpoint_list.label"))
	title := func() string {
		label := target.Get()
		for _, p := range checked.Get() {
			if p.ID == label {
				return fmt.Sprintf(format, p.Label)
			}
		}
		return fmt.Sprintf(format, label)
	}
	return root.Children(func() {
		ui.Show(func() bool { return len(checked.Get()) == 0 }, func() {
			AgentCaption(core.Msg("checkpoint_list.empty"))
		}, func() {
			AgentRows(ids, agentSame, func(id string) {
				checkpointRow(at(id), func() bool { return current.Get() == id }, func() {
					target.Set(id)
					asking.Set(true)
				})
			}).Style(s.Shrink(1), s.MaxHeight(maxH), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border),
				s.Radius(theme.CardRadius)).Dividers(s.Rule{Width: theme.BorderWidth, Color: k.Border})
		})
		// A disabled list closes its confirmation.
		core.CloseBlocked(root, asking, nil, func() {
			overlay.AlertDialog(asking, overlay.AlertDialogOptions{Title: title, Description: func() string { return warning },
				ConfirmLabel: func() string { return rollback }, OnAction: func(string) {
					to := target.Peek()
					if current.Peek() != to && slices.Contains(ui.Untrack(ids), to) {
						current.Set(to)
						slog.Debug("mujica: checkpoint_list rollback", "to", to)
						root.SetChanged()
					}
				}})
		})
	})
}

// checkpointRow shows one checkpoint; ask requests a rollback.
func checkpointRow(point func() Checkpoint, current func() bool, ask func()) {
	k := core.Tokens()
	d := core.Density()
	u := d.Unit()
	label := func() string { return point().Label }
	row := ui.Row().Style(s.Gap(u*3), s.Align(s.Center), s.MinHeight(d.ControlHeight()+u*2), s.Padding(u*2, u*3),
		s.When(current, s.Background(k.Selection))).Label(label)
	row.Children(func() {
		mark := ui.Box().Style(s.Size(14, 14), s.NoShrink(true))
		mark.Draw(func(pt *ui.Painter, r ui.Rect) {
			cx, cy := agentSnap(pt, r.X+r.W/2), agentSnap(pt, r.Y+r.H/2)
			if ui.Untrack(current) {
				pt.FillPath(internal.Diamond(cx, cy, 12), k.AccentText)
				return
			}
			pt.StrokePath(internal.Diamond(cx, cy, 10), 1.5, k.ControlBorder)
		})
		ui.Effect(func() {
			current()
			mark.Repaint()
		})
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(u/2)).Children(func() {
			ui.Text(label).Style(s.FontWeight(600), s.SingleLine(true))
			ui.Show(func() bool { return point().Note != "" }, func() {
				AgentCaption(func() string { return point().Note })
			})
		})
		ui.Show(current, func() {
			AgentCaption(core.Msg("checkpoint_list.current"))
		}, func() {
			AgentToggle(core.Msg("checkpoint_list.rollback"), "refresh-cw", ask)
		})
	})
}
