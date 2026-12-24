package devtools

import (
	"cmp"
	"fmt"
	"log/slog"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/agent"
	"github.com/ELY-Open-Source/MujicaUI/code"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// WaterfallSpan holds timing; empty Parent marks a root.
type WaterfallSpan struct {
	ID, Parent string
	Name       string
	Service    string
	// Start is the offset from the trace start.
	Start, Duration time.Duration
	Error           bool
}

// TraceWaterfallOptions configure a TraceWaterfall.
type TraceWaterfallOptions struct {
	// Height of the span list; zero means 320.
	Height float32
}

// traceRow is a span in tree order with its depth; the rest is read by id.
type traceRow struct {
	id    string
	depth int
	error bool
}

type traceData struct {
	rows     []traceRow
	spans    map[string]WaterfallSpan
	total    time.Duration
	services map[string]int // palette slot of each service
}

// TraceWaterfall shows timed span hierarchies and selected details; choosing another span fires OnChange.
func TraceWaterfall[V ui.ListValue[WaterfallSpan]](spans V, opts TraceWaterfallOptions) ui.Element {
	if opts.Height < 0 {
		panic("mujica: TraceWaterfall Height is negative")
	}
	read := core.List[WaterfallSpan](spans)
	if read == nil {
		panic("mujica: TraceWaterfall requires non-nil spans")
	}
	h := opts.Height
	if h == 0 {
		h = 320
	}
	all := ui.NewMemoFunc(func() traceData { return traceLayout(read()) }, nil)
	ui.Effect(func() { all.Get() })
	rows := ui.NewMemoFunc(func() []traceRow { return all.Get().rows }, slices.Equal[[]traceRow])
	selected := ui.NewSignal("")
	// The ramp reads channels, so it takes the resolved colors.
	ramp := ui.NewMemoFunc(func() []s.Color { return internal.Palette(core.Resolved()) }, nil)
	k := core.Tokens()
	u := core.Density().Unit()
	panel := code.CodePanel().Label(core.Msg("trace_waterfall.label"))
	choose := func(id string) {
		if selected.Peek() == id {
			return
		}
		selected.Set(id)
		slog.Debug("mujica: trace_waterfall select", "span", id)
		panel.SetChanged()
	}
	// chosen reports the selected span while it is in the trace.
	chosen := func() (WaterfallSpan, bool) {
		sp, ok := all.Get().spans[selected.Get()]
		return sp, ok
	}
	return panel.Children(func() {
		ui.Show(func() bool { return len(rows.Get()) == 0 }, func() {
			code.CodeCaption(core.Msg("trace_waterfall.empty")).Style(s.Padding(u * 4))
		}, func() {
			code.CodeHeader(func() {
				code.CodeCaption(func() string {
					d := all.Get()
					return fmt.Sprintf(core.Msg("trace_waterfall.summary"), len(d.rows), agent.AgentDuration(d.total))
				}).Style(s.Grow(1))
			})
			agent.AgentRows(rows, func(r traceRow) string { return r.id }, func(r traceRow) {
				traceSpanRow(r, all, ramp, selected, choose)
			}).Style(s.Height(h)).FocusGroup(ui.Vertical)
			ui.Show(func() bool { _, ok := chosen(); return ok }, func() {
				ui.Column().Style(s.NoShrink(true), s.Gap(u), s.Padding(u*2, u*3), s.BorderWidth(theme.BorderWidth, 0, 0, 0), s.BorderColor(k.Border)).
					Role(ui.RoleStatus).Children(func() {
					ui.Text(func() string { sp, _ := chosen(); return sp.Name }).Style(s.FontWeight(600))
					code.CodeCaption(func() string {
						sp, _ := chosen()
						return fmt.Sprintf(core.Msg("trace_waterfall.detail"), sp.Service, agent.AgentDuration(sp.Start), agent.AgentDuration(sp.Duration))
					})
				})
			})
		})
	})
}

// traceLayout orders spans depth-first by time.
func traceLayout(spans []WaterfallSpan) traceData {
	d := traceData{spans: make(map[string]WaterfallSpan, len(spans)), services: map[string]int{}}
	kids := map[string][]int{}
	for i, sp := range spans {
		if sp.ID == "" || sp.Name == "" || sp.Start < 0 || sp.Duration < 0 {
			panic(fmt.Sprintf("mujica: TraceWaterfall span %d needs an ID, a Name and non-negative times", i))
		}
		if _, dup := d.spans[sp.ID]; dup {
			panic("mujica: TraceWaterfall span IDs must be unique: " + sp.ID)
		}
		d.spans[sp.ID] = sp
		if _, ok := d.services[sp.Service]; !ok {
			d.services[sp.Service] = len(d.services)
		}
		d.total = max(d.total, sp.Start+sp.Duration)
	}
	for i, sp := range spans {
		if _, ok := d.spans[sp.Parent]; sp.Parent != "" && !ok {
			panic("mujica: TraceWaterfall span " + sp.ID + " has an unknown Parent")
		}
		kids[sp.Parent] = append(kids[sp.Parent], i)
	}
	var walk func(parent string, depth int)
	walk = func(parent string, depth int) {
		list := kids[parent]
		slices.SortStableFunc(list, func(a, b int) int { return cmp.Compare(spans[a].Start, spans[b].Start) })
		for _, i := range list {
			d.rows = append(d.rows, traceRow{spans[i].ID, depth, spans[i].Error})
			walk(spans[i].ID, depth+1)
		}
	}
	walk("", 0)
	if len(d.rows) != len(spans) {
		panic("mujica: TraceWaterfall spans form a cycle")
	}
	return d
}

// traceSpanRow shows span indentation, timing, selection and duration.
func traceSpanRow(r traceRow, all *ui.Memo[traceData], ramp *ui.Memo[[]s.Color], selected *ui.Signal[string], choose func(string)) {
	k := core.Tokens()
	d := core.Density()
	u := d.Unit()
	span := func() WaterfallSpan { return all.Get().spans[r.id] }
	on := func() bool { return selected.Get() == r.id }
	row := ui.ButtonBase().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start), s.Gap(u*2), s.MinHeight(d.ControlHeight()),
		s.Padding(0, u*2), s.Radius(theme.ControlRadius), s.Hover(s.Background(k.SurfaceHover)), s.When(on, s.Background(k.Selection))).
		Label(func() string {
			sp := span()
			return fmt.Sprintf("%s, %s, %s", sp.Name, sp.Service, agent.AgentDuration(sp.Duration))
		}).OnClick(func() { choose(r.id) })
	row.DrawOver(func(p *ui.Painter, box ui.Rect) {
		if selected.Peek() == r.id {
			p.Border(ui.Rect{X: box.X + 2, Y: box.Y + 2, W: box.W - 4, H: box.H - 4}, k.Focus, 1, theme.ControlRadius)
		}
	})
	ui.Effect(func() {
		on()
		row.Repaint()
	})
	row.Children(func() {
		ui.Row().Style(s.Width(220), s.NoShrink(true), s.Gap(u), s.Padding(0, 0, 0, float32(r.depth)*u*4), s.Align(s.Center)).Children(func() {
			if r.error {
				ui.Icon(icons.Must("circle-x")).Style(s.Size(12, 12), s.TextColor(k.Danger)).Label(core.Msg("trace_waterfall.error"))
			}
			ui.Text(func() string { return span().Name }).Style(s.FontSize(core.FontSize(theme.CaptionSize+1)), s.SingleLine(true), s.Shrink(1))
		})
		bar := ui.Box().Style(s.Grow(1), s.Height(14))
		bar.Draw(func(p *ui.Painter, box ui.Rect) {
			data, pal := all.Peek(), ramp.Peek()
			sp := data.spans[r.id]
			col := pal[data.services[sp.Service]%len(pal)]
			if sp.Error {
				col = k.Danger
			}
			total := max(float64(data.total), 1)
			x0 := box.X + box.W*float32(float64(sp.Start)/total)
			w := max(box.W*float32(float64(sp.Duration)/total), 2)
			mark := ui.Rect{X: uptimeSnap(p, x0), Y: box.Y, W: w, H: box.H}
			if sp.Error { // hollow, so errors differ by shape too
				p.Fill(mark, col.Alpha(0.25), 2)
				p.Border(mark, col, 1.5, 2)
				return
			}
			p.Fill(mark, col, 2)
		})
		ui.Effect(func() {
			all.Get()
			ramp.Get()
			bar.Repaint()
		})
		ui.Text(func() string { return agent.AgentDuration(span().Duration) }).Style(s.Width(64), s.TextAlign(s.End),
			s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.FontFeatures("tnum"), s.NoShrink(true))
	})
}
