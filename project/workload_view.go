package project

import (
	"fmt"
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Workload is one member's assigned and available hours.
type Workload struct {
	Member   ProjectMember
	Assigned float64
	Capacity float64
}

// WorkloadViewOptions configure a WorkloadView.
type WorkloadViewOptions struct {
	// Unit labels the amounts; empty uses hours.
	Unit  string
	Label string
}

// WorkloadView virtualizes member loads with capacity and overload marks.
func WorkloadView[V ui.ListValue[Workload]](loads V, opts WorkloadViewOptions) ui.Element {
	read := core.List[Workload](loads)
	projectRequire("WorkloadView", opts.Label, "loads", read)
	k := core.Tokens()
	d := core.Density()
	unit := opts.Unit
	if unit == "" {
		unit = core.Msg("workload_view.hours")
	}
	label := opts.Label
	if label == "" {
		label = core.Msg("workload_view.label")
	}
	data := ui.NewMemoFunc(func() workloadData { return workloadSummary(read()) }, nil)
	ui.Effect(func() { data.Get() })
	byID := ui.NewMemoFunc(func() map[string]Workload { return data.Get().byID }, nil)
	root := ui.Column().Style(s.Grow(1), s.MinHeight(0)).Role(ui.RoleList).Label(label)
	num := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	row := func(id string, _ ui.ListRow) {
		item := projectRow(byID, id)
		hot := func() bool { l := item(); return l.Assigned > l.Capacity }
		name := func() string { return item().Member.Name }
		text := func() string { l := item(); return fmt.Sprintf("%s / %s %s", num(l.Assigned), num(l.Capacity), unit) }
		line := ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Gap(d.Unit()*3), s.Align(s.Center), s.PaddingX(d.Unit())).Role(ui.RoleListItem).
			Label(func() string {
				note := ""
				if l := item(); hot() {
					note = fmt.Sprintf(core.Msg("workload_view.over"), num(l.Assigned-l.Capacity), unit)
				}
				return name() + ", " + text() + " " + note
			})
		line.Children(func() {
			display.Avatar(name, display.AvatarOptions{Size: 24})
			ui.Text(name).Style(s.Width(d.ControlHeight()*4), s.NoShrink(true), s.SingleLine(true), s.Ellipsis("…"), s.TextColor(k.Text))
			bar := ui.Box().Style(s.Grow(1), s.Height(10))
			bar.Draw(func(p *ui.Painter, r ui.Rect) {
				workloadBar(p, r, item(), data.Peek().top, k.Border, k.AccentText, k.Danger, k.Text)
			})
			ui.Effect(func() {
				data.Get()
				bar.Repaint()
			})
			ui.Show(hot, func() { ui.Icon(icons.Must("triangle-alert")).Style(s.Size(14, 14), s.TextColor(k.Danger)) })
			projectCaption(text, k.TextMuted).Style(s.Width(d.ControlHeight()*3), s.NoShrink(true), s.FontFeatures("tnum"),
				s.TextAlign(s.End), s.When(hot, s.TextColor(k.Danger)))
		})
	}
	return root.Children(func() {
		ui.Show(func() bool { return data.Get().over > 0 }, func() {
			ui.Row().Style(s.Gap(d.Unit()), s.Align(s.Center), s.TextColor(k.Danger), s.Padding(d.Unit())).Role(ui.RoleStatus).Children(func() {
				ui.Icon(icons.Must("triangle-alert")).Style(s.Size(14, 14))
				ui.Text(func() string { return core.CalendarCount("workload_view.overloaded", data.Get().over) }).
					Style(s.FontSize(core.FontSize(theme.CaptionSize)))
			})
		})
		ui.List(func() []string { return data.Get().ids }, func(id string) string { return id }, row).
			Style(s.Grow(1), s.MinHeight(d.ControlHeight()*3))
	})
}

// workloadBar draws assigned work, overload hatching and capacity marks.
func workloadBar(p *ui.Painter, r ui.Rect, l Workload, top float64, track, fill, hot, tick s.Color) {
	x := func(v float64) float32 { return r.X + r.W*float32(v/top) }
	p.Fill(r, track, 3)
	p.Fill(ui.Rect{X: r.X, Y: r.Y, W: x(min(l.Assigned, l.Capacity)) - r.X, H: r.H}, fill, 3)
	if l.Assigned > l.Capacity {
		p.Fill(ui.Rect{X: x(l.Capacity), Y: r.Y, W: x(l.Assigned) - x(l.Capacity), H: r.H}, hot, 0)
		for sx := x(l.Capacity) + 2; sx < x(l.Assigned); sx += 5 {
			p.Line(sx, r.Y+r.H, sx+3, r.Y, 1, track)
		}
	}
	cx := x(l.Capacity)
	p.Line(cx, r.Y-3, cx, r.Y+r.H+3, 2, tick)
}

type workloadData struct {
	ids  []string
	byID map[string]Workload
	over int
	top  float64
}

func workloadSummary(loads []Workload) workloadData {
	out := workloadData{byID: map[string]Workload{}}
	for _, l := range loads {
		_, seen := out.byID[l.Member.ID]
		if l.Member.ID == "" || seen || l.Assigned < 0 || l.Capacity <= 0 || math.IsNaN(l.Assigned) || math.IsNaN(l.Capacity) || math.IsInf(l.Assigned, 0) || math.IsInf(l.Capacity, 0) {
			panic("mujica: WorkloadView needs unique member IDs and finite non-negative loads with positive capacity")
		}
		out.ids = append(out.ids, l.Member.ID)
		out.byID[l.Member.ID] = l
		out.top = max(out.top, l.Assigned, l.Capacity)
		if l.Assigned > l.Capacity {
			out.over++
		}
	}
	return out
}
