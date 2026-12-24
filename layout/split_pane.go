package layout

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// SplitPaneSide names a pane of a SplitPane.
type SplitPaneSide int

const (
	SplitPaneNeither SplitPaneSide = iota
	SplitPaneFirst
	SplitPaneSecond
)

// SplitPaneState is the app-held layout of a SplitPane.
type SplitPaneState struct {
	// Size is the first pane's width, or height when vertical, in DIPs; zero starts at half.
	Size float32
	// Collapsed hides the Collapsible pane; Size is kept for when it opens again.
	Collapsed bool
}

// SplitPaneOptions configure a SplitPane.
type SplitPaneOptions struct {
	// Vertical puts the first pane above the second.
	Vertical bool
	// MinFirst and MinSecond bound the panes in DIPs; zero is 10 spacing units.
	MinFirst, MinSecond float32
	// Collapsible names the pane that may collapse.
	Collapsible SplitPaneSide
}

const (
	// splitPaneFloor is the least ui.Split leaves a pane; a pane that may get smaller lies that far past the clipped edge.
	splitPaneFloor float32 = 40
	// splitPaneEnd puts the divider at the end of any room.
	splitPaneEnd float32 = 1 << 20
	// splitPaneFold is where a double click puts the divider, and nothing else.
	splitPaneFold = 2 * splitPaneEnd
	// splitPaneFree is a room without an end, as MeasureWithin takes it.
	splitPaneFree float32 = 1e30
)

// splitPane holds what the parts of a SplitPane share.
type splitPane struct {
	state *ui.Signal[SplitPaneState]
	opts  SplitPaneOptions
	// at is the divider's place in the ui.Split, whose room starts lead before the visible one.
	at   *ui.Signal[float32]
	lead float32
	// shown is the state as the panes were last laid out for.
	shown SplitPaneState
	// fitted is the room the state's size was last bounded to.
	fitted   float32
	unit     float32
	c        *ui.Context
	in, root ui.Element
	a, b     ui.Element
	// least is the width under which the panes do not shrink.
	least *ui.Signal[float32]
	// over says what the pointer is on: in, a and b.
	over [3]bool
	// held is a press that began on the divider.
	held bool
}

// SplitPane lays two panes side by side with a divider the pointer drags and the arrow keys move.
func SplitPane(state *ui.Signal[SplitPaneState], opts SplitPaneOptions, first, second func()) ui.Element {
	if state == nil || first == nil || second == nil {
		panic("mujica: SplitPane needs a state and two panes")
	}
	if !(opts.MinFirst >= 0 && opts.MinSecond >= 0) {
		panic("mujica: SplitPane minimums must not be negative")
	}
	if opts.Collapsible < SplitPaneNeither || opts.Collapsible > SplitPaneSecond {
		panic("mujica: invalid SplitPane Collapsible")
	}
	u := core.Density().Unit()
	if opts.MinFirst == 0 {
		opts.MinFirst = 10 * u
	}
	if opts.MinSecond == 0 {
		opts.MinSecond = 10 * u
	}
	p := &splitPane{state: state, opts: opts, unit: u, c: ui.Current(), least: ui.NewSignal(float32(0))}
	if opts.Collapsible == SplitPaneFirst || opts.MinFirst < splitPaneFloor {
		p.lead = splitPaneFloor
	}
	p.at = ui.NewSignal(p.place(sized(state.Peek())))
	box := ui.Row
	if opts.Vertical {
		box = ui.Column
	}
	p.root = box().Style(s.Align(s.Stretch))
	return p.root.Children(func() {
		// Sizes come from this inner box: the caller's border and padding stay outside it.
		p.in = ui.Box().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip)).Children(func() {
			ui.Box().Style(s.Grow(1), s.MinHeight(0)).Measure(p.measure).Children(func() { p.build(first, second) })
			// Measure tells no least width, so a box without height does.
			ui.Box().Style(s.Width(p.least))
		})
		size := p.in.Size()
		type now struct {
			state SplitPaneState
			size  ui.Size
		}
		ui.Watch(func() now { return now{p.checked(), size.Get()} }, func(v, _ now) {
			st := v.state
			p.shown = st
			p.least.Set(p.width(0))
			if total := p.along(v.size.Width, v.size.Height); total > 0 {
				st.Size = p.fit(st.Size, total)
				p.shown, p.fitted = st, total
			}
			p.at.Set(p.place(st))
			state.Set(st)
		})
		p.mark()
	})
}

// sized returns st, whose size is none when it is NaN.
func sized(st SplitPaneState) SplitPaneState {
	if st.Size != st.Size {
		st.Size = 0
	}
	return st
}

// checked returns the state, which may only be collapsed where a pane may.
func (p *splitPane) checked() SplitPaneState {
	st := sized(p.state.Get())
	if st.Collapsed && p.opts.Collapsible == SplitPaneNeither {
		panic("mujica: SplitPane collapsed without a Collapsible pane")
	}
	return st
}

func (p *splitPane) along(w, h float32) float32 {
	if p.opts.Vertical {
		return h
	}
	return w
}

func (p *splitPane) total() float32 {
	r := p.in.LayoutBounds()
	return p.along(r.W, r.H)
}

func (p *splitPane) most(total float32) float32 {
	return max(p.opts.MinFirst, total-theme.BorderWidth-p.opts.MinSecond)
}

// fit bounds a size to the panes' minimums; none yet is half.
func (p *splitPane) fit(v, total float32) float32 {
	if !(v > 0) {
		v = (total - theme.BorderWidth) / 2
	}
	return max(p.opts.MinFirst, min(v, p.most(total)))
}

// place is where st puts the divider.
func (p *splitPane) place(st SplitPaneState) float32 {
	switch {
	case !st.Collapsed:
		return p.lead + st.Size
	case p.opts.Collapsible == SplitPaneFirst:
		return p.lead
	}
	return splitPaneEnd
}

// ask is what the first pane asks along the split: its size, or without one what its content does.
func (p *splitPane) ask(content float32) float32 {
	if !p.shown.Collapsed && p.shown.Size > 0 {
		return p.shown.Size
	}
	return content - p.lead
}

// width is how wide the panes get for their content in room DIPs.
func (p *splitPane) width(room float32) float32 {
	a, _ := p.a.MeasureWithin(room, splitPaneFree)
	b, _ := p.b.MeasureWithin(room, splitPaneFree)
	if p.opts.Vertical {
		return max(a, b)
	}
	return p.ask(a) + theme.BorderWidth + b - splitPaneFloor
}

// measure sizes the room by the panes as they show; ui.Split counts them as it last laid them out.
func (p *splitPane) measure(room, _ float32) (w, h float32) {
	w = p.width(splitPaneFree)
	if least := p.width(0); least != p.least.Peek() {
		// The content changed; nothing may change a style while MyGo measures.
		p.c.Post(func() { p.least.Set(least) })
	}
	if room >= splitPaneFree {
		room = w
	}
	if p.opts.Vertical {
		_, a := p.a.MeasureWithin(room, splitPaneFree)
		_, b := p.b.MeasureWithin(room, splitPaneFree)
		return w, p.ask(a) + theme.BorderWidth + b - splitPaneFloor
	}
	first := p.fit(p.shown.Size, room)
	if p.shown.Collapsed {
		first = min(p.place(p.shown)-p.lead, room-theme.BorderWidth)
	}
	_, a := p.a.MeasureWithin(first+p.lead, splitPaneFree)
	_, b := p.b.MeasureWithin(room-theme.BorderWidth-first+splitPaneFloor, splitPaneFree)
	return w, max(a, b)
}

// build lays the panes out in a ui.Split.
func (p *splitPane) build(first, second func()) {
	pane := func(e *ui.Element, side SplitPaneSide, build func()) func() {
		return func() {
			*e = ui.Box().Style(s.Height(s.Fill)).Children(func() {
				ui.Show(func() bool { return !p.state.Get().Collapsed || p.opts.Collapsible != side }, build)
			})
		}
	}
	split := ui.Split
	if p.opts.Vertical {
		split = ui.SplitVertical
	}
	sp := split(p.at, pane(&p.a, SplitPaneFirst, first), pane(&p.b, SplitPaneSecond, second)).Handle(1.5 * p.unit)
	if p.opts.Vertical {
		sp.Style(s.Margin(-p.lead, 0, -splitPaneFloor, 0))
		p.a.Style(s.PaddingTop(p.lead))
		p.b.Style(s.PaddingBottom(splitPaneFloor))
	} else {
		sp.Style(s.MarginStart(-p.lead), s.MarginEnd(-splitPaneFloor))
		p.a.Style(s.PaddingStart(p.lead))
		p.b.Style(s.PaddingEnd(splitPaneFloor))
	}
	sp.Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0))
	// A new room is known only here before it is painted; the state follows it in the next frame.
	sp.LimitsFunc(func(room float32) ui.SplitLimits {
		total := room - p.lead - splitPaneFloor
		st := p.state.Peek()
		if off := total - p.fitted; st.Collapsed || -0.5 < off && off < 0.5 {
			return ui.SplitLimits{}
		}
		at := p.lead + p.fit(st.Size, total)
		return ui.SplitLimits{FirstMin: at, FirstMax: at}
	})
	if p.opts.Collapsible != SplitPaneNeither {
		sp.Reset(splitPaneFold)
	}
	// ui.Split tells no step from a drag; assistive technology steps without a key event.
	arrow := false
	sp.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			p.held = ev.Button == 0
		case ui.InputPointerUp:
			p.held = false
		}
		arrow = ev.Kind == ui.InputKeyDown && ev.Key >= ui.KeyLeft && ev.Key <= ui.KeyDown
	})
	// The panes hear a press after the split does.
	for _, e := range []ui.Element{p.a, p.b} {
		e.ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerDown {
				p.held = false
			}
		})
	}
	sp.OnChange(func() {
		p.moved(p.at.Peek(), arrow || !p.held)
		arrow = false
	})
	sp.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || !sp.FocusWithin() || p.a.FocusWithin() || p.b.FocusWithin() {
			return false
		}
		return p.key(k.Key)
	})
}

// edit gives the caller the state that change makes, if it is another.
func (p *splitPane) edit(change func(st *SplitPaneState)) {
	was := p.state.Peek()
	st := was
	change(&st)
	p.at.Set(p.place(st))
	if st.Collapsed != was.Collapsed {
		slog.Debug("mujica: split_pane toggled", "collapsed", st.Collapsed)
	}
	if st != was {
		p.state.Set(st)
		p.root.SetChanged()
	}
}

func toggleSplitPane(st *SplitPaneState) { st.Collapsed = !st.Collapsed }

// moved answers the divider set to at by a drag, an arrow or a double click.
func (p *splitPane) moved(at float32, arrow bool) {
	total := p.total()
	p.edit(func(st *SplitPaneState) {
		switch {
		case at == splitPaneFold:
			toggleSplitPane(st)
		case arrow:
			was := min(p.place(*st), p.lead+total-theme.BorderWidth)
			if at != was {
				p.step(st, at > was, total)
			}
		default:
			p.follow(st, at-p.lead, total)
		}
	})
}

// step moves the divider by an arrow; at a collapsible pane's minimum it closes the pane, and back opens it.
func (p *splitPane) step(st *SplitPaneState, forth bool, total float32) {
	side, edge, by := SplitPaneFirst, st.Size <= p.opts.MinFirst, -4*p.unit
	if forth {
		side, edge, by = SplitPaneSecond, st.Size >= p.most(total), 4*p.unit
	}
	switch {
	case st.Collapsed && p.opts.Collapsible != side, !st.Collapsed && p.opts.Collapsible == side && edge:
		toggleSplitPane(st)
	case !st.Collapsed:
		st.Size = p.fit(st.Size+by, total)
	}
}

// follow moves the divider where the pointer wants it; past half its minimum, a collapsible pane closes.
func (p *splitPane) follow(st *SplitPaneState, want, total float32) {
	switch p.opts.Collapsible {
	case SplitPaneFirst:
		st.Collapsed = want < p.opts.MinFirst/2
	case SplitPaneSecond:
		st.Collapsed = total-theme.BorderWidth-want < p.opts.MinSecond/2
	}
	if !st.Collapsed {
		st.Size = max(p.opts.MinFirst, min(want, p.most(total)))
	}
}

// key moves the divider to its ends, and toggles the collapsible pane.
func (p *splitPane) key(k ui.Key) bool {
	total := p.total()
	switch {
	case k == ui.KeyHome || k == ui.KeyEnd:
		p.edit(func(st *SplitPaneState) {
			if st.Collapsed {
				return
			}
			st.Size = p.opts.MinFirst
			if k == ui.KeyEnd {
				st.Size = p.most(total)
			}
		})
	case k == ui.KeyEnter && p.opts.Collapsible != SplitPaneNeither:
		p.edit(toggleSplitPane)
	default:
		return false
	}
	return true
}

// mark colors the divider in use, and draws a short tab on the edge a collapsed pane opens from.
func (p *splitPane) mark() {
	active := core.Tokens().AccentText
	for i, e := range []ui.Element{p.in, p.a, p.b} {
		e.OnHover(func(on bool) {
			p.over[i] = on
			p.root.Repaint()
		})
	}
	p.root.DrawOver(func(pt *ui.Painter, r ui.Rect) {
		// A press may end outside the split, where ObserveInput does not see it.
		pressed := pt.Pressed()
		p.held = p.held && pressed
		used := p.held || !pressed && p.over == [3]bool{true, false, false}
		root, in, left := p.root.LayoutBounds(), p.in.LayoutBounds(), p.a.LayoutBounds()
		// Right to left, the first pane is on the right.
		if b := p.b.LayoutBounds(); b.X < left.X {
			left = b
		}
		x, y := r.X-root.X, r.Y-root.Y
		line := ui.Rect{X: x + left.X + left.W, Y: y + in.Y, W: theme.BorderWidth, H: in.H}
		tab := ui.Rect{X: line.X - 1, Y: line.Y + in.H/2 - 12, W: 3, H: 24}
		if p.opts.Vertical {
			line = ui.Rect{X: x + in.X, Y: y + left.Y + left.H, W: in.W, H: theme.BorderWidth}
			tab = ui.Rect{X: line.X + in.W/2 - 12, Y: line.Y - 1, W: 24, H: 3}
		}
		color := s.Palette.Border
		if used {
			color = active
			pt.Fill(line, color, 0)
		}
		if p.state.Peek().Collapsed {
			pt.Fill(tab, color, 1.5)
		}
	})
	ui.Effect(func() {
		p.state.Get()
		p.root.Repaint()
	})
}
