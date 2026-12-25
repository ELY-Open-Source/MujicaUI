package feedback

import (
	"cmp"
	"fmt"
	"log/slog"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TraceAttr is a key and value recorded on a span.
type TraceAttr struct{ Key, Value string }

// TraceSpan records one call with trace-relative time offsets.
type TraceSpan struct {
	ID     string
	Parent string
	Name   string
	Start  time.Duration
	End    time.Duration
	Failed bool
	Attrs  []TraceAttr
}

type traceIndex struct {
	byID  map[string]TraceSpan
	kids  map[string][]string
	roots []string
	end   time.Duration
}

// TraceViewerOptions configure a TraceViewer.
type TraceViewerOptions struct {
	// Status and Error follow, as a TreeTable's.
	Status func() data.DataStatus
	Error  func() string
	// OnRetry runs on a click on a failed load's retry.
	OnRetry func()
	// Version follows and changes when spans are edited in place.
	Version func() int
	// Open holds the spans that show their children; nil is the viewer's own. New roots open.
	Open *ui.Set[string]
	// Sort orders siblings; nil is the viewer's own.
	Sort *ui.Signal[ui.SortOrder]
	// OnSubmit runs on Enter or a double click on an item.
	OnSubmit func(item string)
	// OnSort runs as a header click or menu choice changes Sort.
	OnSort func(order ui.SortOrder)
}

// TraceViewer shows a span tree with time bars and attributes; selected is the chosen span.
func TraceViewer[V ui.ListValue[TraceSpan]](selected *ui.Signal[string], spans V, opts TraceViewerOptions) ui.Element {
	if selected == nil {
		panic("mujica: TraceViewer requires non-nil selected")
	}
	if core.IsNil(spans) {
		panic("mujica: TraceViewer requires non-nil spans")
	}
	read, version := core.List[TraceSpan](spans), option(opts.Version)
	index := ui.NewMemoFunc(func() *traceIndex {
		version()
		all := read()
		ix := traceBuild(all)
		slog.Debug("mujica: trace viewer index", "spans", len(all), "roots", len(ix.roots))
		return &ix
	}, nil)
	open := opts.Open
	if open == nil {
		open = ui.NewSet[string]()
	}
	known := map[string]bool{}
	ui.WatchFunc(index.Get, func(ix, _ *traceIndex) {
		for _, id := range ix.roots {
			if !known[id] {
				open.Add(id)
			}
		}
		clear(known)
		for id := range ix.byID {
			known[id] = true
		}
	}, nil)
	k := core.Tokens()
	u := core.Density().Unit()
	span := func(id string) TraceSpan { return index.Get().byID[id] }
	failed := core.Msg("trace_viewer.failed")
	durationWord := core.Msg("trace_viewer.duration")
	cols := []data.TreeColumn[string]{
		{ID: "name", Title: core.Msg("trace_viewer.span"), Compare: func(a, b string) int { return cmp.Compare(span(a).Name, span(b).Name) },
			Cell: func(id string) {
				ui.Show(func() bool { return span(id).Failed }, func() {
					ui.Icon(icons.Must("circle-x")).Style(s.Size(14, 14), s.TextColor(k.Danger), s.Shrink(0), s.Margin(0, u, 0, 0))
				})
				t := ui.Text(func() string { return span(id).Name }).Style(s.SingleLine(true), s.TextColor(func() s.Color {
					if span(id).Failed {
						return k.Danger
					}
					return k.Text
				}))
				t.Label(func() string {
					sp := span(id)
					if sp.Failed {
						return sp.Name + ", " + failed
					}
					return sp.Name
				})
			}},
		{ID: "duration", Title: durationWord, Width: 96, Align: s.End,
			Compare: func(a, b string) int { return cmp.Compare(span(a).End-span(a).Start, span(b).End-span(b).Start) },
			Cell: func(id string) {
				ui.Text(func() string { return traceDuration(span(id).End - span(id).Start) }).Style(s.FontFeatures("tnum"), s.TextColor(k.TextMuted))
			}},
		{ID: "timeline", Title: core.Msg("trace_viewer.timeline"), Width: 260, Compare: func(a, b string) int { return cmp.Compare(span(a).Start, span(b).Start) },
			Cell: func(id string) {
				bar := ui.Box().Style(s.Height(12), s.Grow(1)).Role(ui.RoleNone)
				bar.Draw(func(p *ui.Painter, r ui.Rect) {
					ix := ui.Untrack(index.Get)
					sp := ix.byID[id]
					p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H/2, W: r.W, H: 1}, k.Border, 0)
					if ix.end <= 0 {
						return
					}
					col := k.AccentText
					if sp.Failed {
						col = k.Danger
					}
					x0 := r.X + r.W*float32(float64(sp.Start)/float64(ix.end))
					w := max(2, r.W*float32(float64(sp.End-sp.Start)/float64(ix.end)))
					b := ui.Rect{X: snap(p, x0), Y: r.Y, W: snap(p, w), H: r.H}
					if sp.Failed {
						// Failed spans are hollow, not told apart by color alone.
						p.Fill(b, k.Surface, 2)
						p.Border(b, col, 1.5, 2)
						return
					}
					p.Fill(b, col, 2)
				})
				ui.Effect(func() {
					index.Get()
					bar.Repaint()
				})
			}},
	}
	empty := core.Msg("trace_viewer.empty")
	col := ui.Column().Style(s.Align(s.Stretch), s.Gap(u*2))
	c := ui.Current()
	return col.Children(func() {
		tree := data.TreeTable(selected, data.TreeTableOptions[string]{Columns: cols,
			Roots:    func() []string { return index.Get().roots },
			Children: func(id string) []string { return index.Get().kids[id] },
			Label:    func(id string) string { return span(id).Name },
			Open:     open, Sort: opts.Sort, Status: opts.Status, Error: opts.Error, OnRetry: opts.OnRetry, Empty: func() string { return empty },
			OnSubmit: opts.OnSubmit, OnSort: opts.OnSort})
		tree.Style(s.Grow(1))
		tree.OnChange(func() { col.SetChanged() })
		ui.Show(func() bool {
			_, ok := index.Get().byID[selected.Get()]
			return ok
		}, func() {
			ui.DynamicOn(selected.Get, func(id string) {
				height := col.Bounds().H
				if height == 0 {
					height = c.Size().Peek().Height
				}
				traceAttrs(func() TraceSpan { return span(id) }, height)
			})
		})
	})
}

// traceAttr is an attribute and how many equal ones precede it: its key, so twins both show.
type traceAttr struct {
	TraceAttr
	nth int
}

// traceAttrs lists the chosen span's timing and attributes.
func traceAttrs(span func() TraceSpan, height float32) {
	k := core.Tokens()
	u := core.Density().Unit()
	rowH := core.Density().ControlHeight()
	start, duration := core.Msg("trace_viewer.start"), core.Msg("trace_viewer.duration")
	ui.Column().Style(s.Gap(u), s.Padding(u*3, u*4), s.Background(k.Background), s.Radius(theme.CardRadius), s.Shrink(0)).Children(func() {
		ui.Row().Style(s.Gap(u*3), s.Align(s.Center), s.MinHeight(rowH)).Children(func() {
			ui.Text(func() string { return span().Name }).Style(s.Font(theme.SerifFont), s.FontWeight(600), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
			ui.Text(func() string {
				sp := span()
				return start + " " + traceDuration(sp.Start) + " · " + duration + " " + traceDuration(sp.End-sp.Start)
			}).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.SingleLine(true))
		})
		ui.Show(func() bool { return len(span().Attrs) > 0 }, func() {
			box := ui.Column().Style(s.Height(func() s.Length {
				return s.Length(min(float32(len(span().Attrs))*rowH, max(rowH, min(200, height/4))))
			}))
			box.Children(func() {
				rows := ui.NewMemoFunc(func() []traceAttr {
					attrs := span().Attrs
					seen := make(map[TraceAttr]int, len(attrs))
					out := make([]traceAttr, len(attrs))
					for i, a := range attrs {
						out[i] = traceAttr{a, seen[a]}
						seen[a]++
					}
					return out
				}, slices.Equal)
				ui.List(rows.Get, func(a traceAttr) traceAttr { return a }, func(a traceAttr, _ ui.ListRow) {
					ui.Row().Style(s.Gap(u*3), s.MinHeight(rowH)).Children(func() {
						ui.Text(a.Key).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.Width(140), s.Shrink(0))
						ui.Text(a.Value).Style(s.Font(theme.MonoFont), s.FontSize(core.FontSize(theme.CaptionSize)), s.Grow(1), s.MinWidth(0))
					})
				}).Style(s.Grow(1), s.MinHeight(0))
			})
		})
	})
}

// traceBuild indexes spans; unknown parents make roots.
func traceBuild(spans []TraceSpan) traceIndex {
	ix := traceIndex{byID: make(map[string]TraceSpan, len(spans)), kids: map[string][]string{}}
	for _, sp := range spans {
		if sp.ID == "" || sp.End < sp.Start || sp.Start < 0 {
			panic(fmt.Sprintf("mujica: TraceSpan %q needs an ID and 0 <= Start <= End", sp.ID))
		}
		if _, dup := ix.byID[sp.ID]; dup {
			panic("mujica: duplicate TraceSpan ID " + sp.ID)
		}
		ix.byID[sp.ID] = sp
		ix.end = max(ix.end, sp.End)
	}
	for _, sp := range spans {
		if _, ok := ix.byID[sp.Parent]; ok {
			ix.kids[sp.Parent] = append(ix.kids[sp.Parent], sp.ID)
		} else {
			ix.roots = append(ix.roots, sp.ID)
		}
	}
	seen := 0
	var walk func(ids []string)
	walk = func(ids []string) {
		for _, id := range ids {
			seen++
			walk(ix.kids[id])
		}
	}
	walk(ix.roots)
	if seen != len(spans) {
		panic("mujica: TraceSpan parents form a cycle")
	}
	return ix
}

// traceDuration prints microseconds, milliseconds or seconds.
func traceDuration(d time.Duration) string {
	switch {
	case d < time.Millisecond:
		return fmt.Sprintf("%d µs", d.Microseconds())
	case d < time.Second:
		return fmt.Sprintf("%.1f ms", float64(d)/float64(time.Millisecond))
	}
	return fmt.Sprintf("%.2f s", d.Seconds())
}
