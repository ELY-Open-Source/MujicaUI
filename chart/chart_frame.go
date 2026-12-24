package chart

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ChartFrame is what every chart shares.
type ChartFrame struct {
	// Label names the chart for assistive technology; required.
	Label string
	// Height is the plot height in DIPs; 0 means 240.
	Height float32
	// Status follows and shows loading or failure in the plot's place; nil is DataReady.
	Status func() data.DataStatus
	// Error follows and describes a DataFailed status.
	Error func() string
	// Empty follows and replaces the built-in "No data" text.
	Empty func() string
	// OnRetry runs on a click on a failed load's retry.
	OnRetry func()
	// OnPoint runs as the readout moves to another mark; -1 is none.
	OnPoint func(i int)
	// OnToggle runs as a legend key switches a series.
	OnToggle func(name string)
}

// ChartSpec is a chart's marks and drawing, for Chart; r is the chart box in each callback.
type ChartSpec struct {
	// Marks counts what the keys step through; 0 shows the empty state.
	Marks int
	// Legend lists series keys above the plot.
	Legend []ChartLegendItem
	// Hidden, when set, makes legend keys check boxes switching series off.
	Hidden *ui.Signal[map[string]bool]
	// Draw paints the plot; active is the read mark, or -1.
	Draw func(p *ui.Painter, r ui.Rect, active int)
	// Pick returns the mark at (x, y), or -1; required.
	Pick func(r ui.Rect, x, y float32) int
	// Readout describes mark i; it is shown, announced and the tooltip's default.
	Readout func(i int) string
	// Move steps from mark i for an arrow key; nil steps in order.
	Move func(i int, key ui.Key) int
	// Activate runs on Enter, Space or a click on a mark.
	Activate func(i int)
	// Anchor places mark i's tooltip for the keyboard; nil uses the top middle.
	Anchor func(r ui.Rect, i int) (x, y float32)
	// Tooltip writes mark i's tooltip; nil splits Readout at " · ".
	Tooltip func(i int) []ChartTooltipLine
	// Input wires the plot's other input, once as the plot is made; it may use OnPointer and OnShortcut.
	Input func(plot ui.Element)
}

// Chart frames a custom chart; spec runs in bindings and draws, so it reads the chart's signals.
func Chart(frame ChartFrame, spec func() ChartSpec) ui.Element {
	if spec == nil {
		panic("mujica: Chart needs Marks ≥ 0, Draw, Pick and Readout")
	}
	return NewChart(frame).Build(spec)
}

type chartPointer struct {
	x, y float32
	over bool
}

// chart is a chart being built.
type chart struct {
	frame  ChartFrame
	focus  *ui.Signal[int]
	hidden *ui.Signal[map[string]bool]
	memo   map[string]*ChartMemoEntry
	root   ui.Element
}

// NewChart starts a chart; ask it which series are hidden.
func NewChart(frame ChartFrame) *chart {
	if frame.Label == "" || frame.Height < 0 {
		panic("mujica: chart needs a Label and a non-negative Height")
	}
	if frame.Height == 0 {
		frame.Height = 240
	}
	ch := &chart{frame: frame, focus: ui.NewSignal(-1), memo: map[string]*ChartMemoEntry{}}
	ch.hidden = ui.NewSignalFunc(map[string]bool{}, func(a, b map[string]bool) bool { return false })
	ch.root = ui.Column().Style(s.Gap(core.Density().Unit()*2), s.MinWidth(0))
	return ch
}

// Toggles returns the legend's hidden set when series can be switched off.
func (ch *chart) Toggles(on bool) *ui.Signal[map[string]bool] {
	if on {
		return ch.hidden
	}
	return nil
}

// Hidden reports whether the legend switched series name off; the frame follows the set.
func (ch *chart) Hidden(name string) bool { return ch.hidden.Peek()[name] }

// Root is the element Build fills and returns.
func (ch *chart) Root() ui.Element { return ch.root }

// Build lays out legend, plot and readout, and returns the root.
func (ch *chart) Build(spec func() ChartSpec) ui.Element {
	k, u := core.Tokens(), core.Density().Unit()
	cur := func() ChartSpec {
		ch.hidden.Get()
		sp := spec()
		if sp.Marks < 0 || sp.Draw == nil || sp.Pick == nil || sp.Readout == nil {
			panic("mujica: Chart needs Marks ≥ 0, Draw, Pick and Readout")
		}
		return sp
	}
	status := func() data.DataStatus {
		if ch.frame.Status == nil {
			return data.DataReady
		}
		return ch.frame.Status()
	}
	empty := ui.NewMemo(func() bool {
		st := status()
		return st == data.DataLoading || st == data.DataFailed || cur().Marks == 0
	})
	return ch.root.Children(func() {
		ui.Watch(empty.Get, func(gone, _ bool) {
			if gone {
				ch.focus.Set(-1)
			}
		})
		ui.Show(func() bool { return len(cur().Legend) > 0 }, func() {
			ui.DynamicOn(func() *ui.Signal[map[string]bool] { return cur().Hidden }, func(hidden *ui.Signal[map[string]bool]) {
				ChartLegend(hidden, func() []ChartLegendItem { return cur().Legend }, ChartLegendOptions{OnToggle: ch.frame.OnToggle})
			})
		})
		ui.Show(empty, func() {
			ChartEmptyState(status, ChartEmptyStateOptions{Height: ch.frame.Height, Error: ch.frame.Error, Empty: ch.frame.Empty, OnRetry: ch.frame.OnRetry})
			ui.Box().Style(s.Height(u * 5))
		}, func() { ch.plot(cur, k.TextMuted, k.Text, u) })
	})
}

// plot builds the focusable plot, its tooltip and its readout.
func (ch *chart) plot(cur func() ChartSpec, muted, ink s.Color, u float32) {
	c := ui.Current()
	ptr := ui.NewSignal(chartPointer{})
	plot := ui.Box().Style(s.Height(ch.frame.Height), s.Width(s.Fill), s.MinWidth(0), s.Radius(theme.ControlRadius)).Focusable().Label(ch.frame.Label).Role(ui.RoleGroup)
	off := chartOff(plot)
	focused := func(sp ChartSpec) int {
		if !plot.Focused() {
			return -1
		}
		return min(ch.focus.Get(), sp.Marks-1)
	}
	// active is the mark read now, and where its tooltip stands in the plot.
	active := func() (int, float32, float32) {
		sp, size, at := cur(), plot.Size().Get(), ptr.Get()
		local := ui.Rect{W: size.Width, H: size.Height}
		i, x, y := -1, at.x, at.y
		if at.over && !off() {
			i = sp.Pick(local, x, y)
		}
		if f := focused(sp); i < 0 && f >= 0 {
			i, x, y = f, local.W/2, 0
			if sp.Anchor != nil {
				x, y = sp.Anchor(local, f)
			}
		}
		return min(i, sp.Marks-1), x, y
	}
	read := func() int {
		i, _, _ := active()
		return i
	}
	move := func(to int) {
		if to == ch.focus.Peek() {
			return
		}
		ch.focus.Set(to)
		if to >= 0 {
			c.Announce(cur().Readout(to))
		}
		slog.Debug("mujica: chart focus", "label", ch.frame.Label, "mark", to)
	}
	activate := func(i int) {
		if sp := cur(); i >= 0 && sp.Activate != nil {
			sp.Activate(i)
		}
	}
	plot.OnHover(func(in bool) {
		if !in {
			ptr.Set(chartPointer{})
		}
	}).OnPointerMove(func(x, y float32) { ptr.Set(chartPointer{x, y, true}) })
	plot.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		sp := cur()
		f := min(ch.focus.Peek(), sp.Marks-1)
		switch ev.Key {
		case ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown:
			switch {
			case f < 0:
				move(0)
			case sp.Move != nil:
				move(sp.Move(f, ev.Key))
			case ev.Key == ui.KeyLeft || ev.Key == ui.KeyUp:
				move(max(f-1, 0))
			default:
				move(min(f+1, sp.Marks-1))
			}
		case ui.KeyHome:
			move(0)
		case ui.KeyEnd:
			move(sp.Marks - 1)
		case ui.KeyEscape:
			if f < 0 {
				return false
			}
			move(-1)
		case ui.KeyEnter, ui.KeySpace:
			activate(f)
		default:
			return false
		}
		return true
	})
	plot.OnClick(func() {
		plot.Focus()
		sp, size, at := cur(), plot.Size().Peek(), ptr.Peek()
		if !at.over {
			return
		}
		if i := sp.Pick(ui.Rect{W: size.Width, H: size.Height}, at.x, at.y); i >= 0 {
			ch.focus.Set(i)
			activate(i)
		}
	})
	// Draw peeks what the effect read last.
	var now ChartSpec
	mark := -1
	plot.Draw(func(p *ui.Painter, r ui.Rect) { now.Draw(p, r, mark) })
	ui.Effect(func() {
		now, mark = cur(), read()
		plot.Repaint()
	})
	if now.Input != nil {
		now.Input(plot)
	}
	if on := ch.frame.OnPoint; on != nil {
		last := -1
		// A plot that goes away reads no mark.
		ui.OnCleanup(func() {
			if last >= 0 {
				on(-1)
			}
		})
		ui.Watch(read, func(i, _ int) {
			if i != last {
				last = i
				on(i)
			}
		})
	}
	ui.Show(func() bool { return read() >= 0 && plot.Size().Get().Width > 0 }, func() {
		at := func() (float32, float32) {
			_, x, y := active()
			b := plot.Bounds()
			return b.X + x, b.Y + y
		}
		ChartTooltip(at, func() []ChartTooltipLine {
			i, sp := read(), cur()
			if i < 0 {
				return nil
			}
			if sp.Tooltip != nil {
				return sp.Tooltip(i)
			}
			return chartTipLines(sp.Readout(i))
		})
	})
	hint := core.Msg("chart.hint")
	ui.Text(func() string {
		if i := read(); i >= 0 {
			return cur().Readout(i)
		}
		return hint
	}).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.SingleLine(true), s.Height(u*5), s.TextColor(func() s.Color {
		if read() >= 0 {
			return ink
		}
		return muted
	})).Role(ui.RoleStatus)
}

// chartOff follows whether el is disabled, by itself or from around it.
func chartOff(el ui.Element) func() bool {
	var probe ui.Element
	el.Children(func() {
		probe = ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Size(0, 0), s.Disabled(s.Width(1))).PassThrough(true)
	})
	return func() bool { return probe.Size().Get().Width > 0 }
}

// ChartText draws str anchored at (x, y) by ax, ay.
func ChartText(p *ui.Painter, str string, x, y, size float32, col s.Color, ax, ay float32) (w, h float32) {
	l := p.ShapeText(str, s.FontSize(size), 0)
	p.Text(l, x-l.Width*ax, y-l.Height*ay, col)
	return l.Width, l.Height
}

// ChartInset is r less room for axis labels.
func ChartInset(r ui.Rect, left, bottom float32) ui.Rect {
	return ui.Rect{X: r.X + left, Y: r.Y + 8, W: max(r.W-left-12, 1), H: max(r.H-bottom-8, 1)}
}

// ChartInk is Text or Surface of the resolved tokens k, whichever reads better on bg.
func ChartInk(k theme.Tokens, bg s.Color) s.Color {
	if theme.Contrast(k.Text, bg) >= theme.Contrast(k.Surface, bg) {
		return k.Text
	}
	return k.Surface
}
