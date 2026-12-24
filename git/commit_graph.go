package git

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CommitGraphOptions configure a CommitGraph.
type CommitGraphOptions struct {
	// TimeFormat lays out commit times; empty means "2006-01-02 15:04".
	TimeFormat string
	// MaxLanes caps the graph width in lanes; zero means 8.
	MaxLanes int
	// Status and Error follow and show the load state.
	Status func() data.DataStatus
	Error  func() string
	// OnSubmit runs on Enter or a double click on a commit.
	OnSubmit func(Commit)
}

// commitGraphLink joins lane from to lane to within a row.
type commitGraphLink struct{ from, to, color int }

type commitGraphRow struct {
	node, color int
	merge       bool
	// top links enter from above; bottom links leave the node.
	top, bottom []commitGraphLink
}

type commitGraphLane struct {
	hash  string
	color int
}

// commitGraphPlan is the lane layout of a history.
type commitGraphPlan struct {
	rows map[string]commitGraphRow
	// lanes is the widest the graph gets.
	lanes int
}

// CommitGraph shows commits with branch lanes; give it a height.
func CommitGraph[V ui.ListValue[Commit]](selected *ui.Signal[string], commits V, opts CommitGraphOptions) ui.Element {
	maxLanes := opts.MaxLanes
	if maxLanes == 0 {
		maxLanes = 8
	}
	if maxLanes < 0 {
		panic("mujica: CommitGraph MaxLanes is negative")
	}
	gitListCheck("CommitGraph", selected, commits, "commits")
	read := core.List[Commit](commits)
	plan := ui.NewMemoFunc(func() commitGraphPlan {
		all := read()
		rows, lanes := commitGraphLayout(all)
		p := commitGraphPlan{map[string]commitGraphRow{}, lanes}
		for i, cm := range all {
			p.rows[cm.Hash] = rows[i]
		}
		slog.Debug("mujica: commit graph layout", "commits", len(all), "lanes", lanes)
		return p
	}, nil)
	layout := gitTimeLayout(opts.TimeFormat)
	k := core.Tokens()
	lane := core.Density().Unit() * 4
	width := func() s.Length { return s.Length(float32(min(max(plan.Get().lanes, 1), maxLanes)) * lane) }
	h := core.Density().ControlHeight()
	empty := core.Msg("commit_list.empty")
	e := data.List(selected, commits, data.ListOptions[Commit, string]{
		Key:    gitCommitHash,
		Label:  func(cm Commit) string { return cm.Subject },
		Status: opts.Status, Error: opts.Error, Empty: func() string { return empty },
		OnSubmit: func(cm Commit) {
			slog.Debug("mujica: commit graph choose", "hash", cm.Hash, "open", true)
			if opts.OnSubmit != nil {
				opts.OnSubmit(cm)
			}
		},
	}, func(cm Commit) {
		graph := ui.Box().Style(s.Width(width), s.Height(s.Length(h)), s.NoShrink(true), s.Overflow(s.Clip)).Role(ui.RoleNone).
			Draw(func(p *ui.Painter, r ui.Rect) {
				if row, ok := plan.Peek().rows[cm.Hash]; ok {
					commitGraphDraw(p, k, r, row, lane)
				}
			})
		ui.Effect(func() {
			plan.Get()
			graph.Repaint()
		})
		commitListRow(cm, layout)
	})
	return e.OnChange(func() { slog.Debug("mujica: commit graph choose", "hash", selected.Peek(), "open", false) })
}

// commitGraphLayout gives each commit a lane and parent links.
func commitGraphLayout(commits []Commit) ([]commitGraphRow, int) {
	rows := make([]commitGraphRow, len(commits))
	var lanes []commitGraphLane
	colors, widest := 0, 0
	free := func() int {
		for j, l := range lanes {
			if l.hash == "" {
				return j
			}
		}
		lanes = append(lanes, commitGraphLane{})
		return len(lanes) - 1
	}
	for i, cm := range commits {
		h := gitCommitHash(cm)
		var row commitGraphRow
		row.node = -1
		for j, l := range lanes {
			if l.hash == h && row.node < 0 {
				row.node = j
			}
		}
		for j, l := range lanes {
			switch {
			case l.hash == "":
			case l.hash == h:
				row.top = append(row.top, commitGraphLink{j, row.node, l.color})
			default:
				row.top = append(row.top, commitGraphLink{j, j, l.color})
			}
		}
		if row.node < 0 {
			row.node = free()
			lanes[row.node] = commitGraphLane{h, colors % 6}
			colors++
		}
		row.color = lanes[row.node].color
		for j := range lanes {
			if lanes[j].hash == h {
				lanes[j].hash = ""
			}
		}
		row.merge = len(cm.Parents) > 1
		for pi, p := range cm.Parents {
			if pi == 0 {
				lanes[row.node] = commitGraphLane{p, row.color}
				row.bottom = append(row.bottom, commitGraphLink{row.node, row.node, row.color})
				continue
			}
			to := -1
			for j, l := range lanes {
				if l.hash == p {
					to = j
					break
				}
			}
			if to < 0 {
				to = free()
				lanes[to] = commitGraphLane{p, colors % 6}
				colors++
			}
			row.bottom = append(row.bottom, commitGraphLink{row.node, to, lanes[to].color})
		}
		for len(lanes) > 0 && lanes[len(lanes)-1].hash == "" {
			lanes = lanes[:len(lanes)-1]
		}
		widest = max(widest, len(lanes), row.node+1)
		rows[i] = row
	}
	return rows, widest
}

// commitGraphColors are the lane colors; place also tells lanes apart.
func commitGraphColors(k theme.Tokens) [6]s.Color {
	return [6]s.Color{k.AccentText, k.Info, k.Success, k.Warning, k.Danger, k.TextMuted}
}

func commitGraphDraw(p *ui.Painter, k theme.Tokens, r ui.Rect, row commitGraphRow, lane float32) {
	cols := commitGraphColors(k)
	x := func(j int) float32 { return r.X + lane/2 + float32(j)*lane }
	top, mid, bot := r.Y, r.Y+r.H/2, r.Y+r.H
	seg := func(l commitGraphLink, y0, y1 float32) {
		var path ui.Path
		xa, xb := x(l.from), x(l.to)
		path.MoveTo(xa, y0)
		if xa == xb {
			path.LineTo(xb, y1)
		} else {
			m := (y0 + y1) / 2
			path.CubeTo(xa, m, xb, m, xb, y1)
		}
		p.StrokePath(&path, 2, cols[l.color])
	}
	for _, l := range row.top {
		if l.from == l.to && l.to != row.node {
			seg(l, top, bot)
			continue
		}
		seg(l, top, mid)
	}
	for _, l := range row.bottom {
		seg(l, mid, bot)
	}
	cx, col := x(row.node), cols[row.color]
	if row.merge {
		p.FillPath(internal.Diamond(cx, mid, 11), k.Surface)
		p.StrokePath(internal.Diamond(cx, mid, 9), 2, col)
		return
	}
	var dot ui.Path
	dot.Circle(cx, mid, 5.5)
	p.FillPath(&dot, k.Surface)
	var ring ui.Path
	ring.Circle(cx, mid, 4)
	p.FillPath(&ring, col)
}
