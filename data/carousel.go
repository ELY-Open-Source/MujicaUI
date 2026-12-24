package data

import (
	"fmt"
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CarouselOptions configure a Carousel.
type CarouselOptions struct {
	// Label names the carousel for assistive technology.
	Label string
	// Autoplay advances slides every Interval; it pauses on hover, focus or the pause button.
	Autoplay bool
	// Interval defaults to 5 seconds.
	Interval time.Duration
	// Loop wraps from the last slide to the first and back; Autoplay always wraps.
	Loop bool
}

// carousel is what the parts of a Carousel share.
type carousel struct {
	c     *ui.Context
	index *ui.Signal[int]
	count func() int
	wrap  bool
	// position is the text naming slide i of n.
	position string
	// dots counts the position buttons with the focus, which keep the arrows.
	dots       int
	prev, next ui.Element
	changed    func()
}

// Carousel shows the slide at index with previous, next and position controls; an index out of range is moved to the nearest slide.
func Carousel[T any, K comparable, V ui.ListValue[T]](index *ui.Signal[int], slides V, key func(item T) K, opts CarouselOptions, slide func(item T)) ui.Element {
	if opts.Interval < 0 {
		panic("mujica: Carousel with negative count or Interval")
	}
	if index == nil {
		panic("mujica: Carousel requires non-nil value signal")
	}
	if key == nil {
		panic("mujica: Carousel requires non-nil key")
	}
	need(slide, "Carousel", "slide")
	interval := opts.Interval
	if interval == 0 {
		interval = 5 * time.Second
	}
	all := itemsOf[T](slides, key, "Carousel")
	k, u := core.Tokens(), core.Density().Unit()
	root := ui.Column()
	r := &carousel{c: ui.Current(), index: index, count: func() int { return len(all.Get()) }, wrap: opts.Loop || opts.Autoplay,
		position: core.Msg("carousel.position"), changed: func() { root.SetChanged() }}
	ui.Watch(func() [2]int { return [2]int{index.Get(), r.count()} }, func(now, _ [2]int) {
		if i, n := now[0], now[1]; n > 0 && (i < 0 || i >= n) {
			slog.Debug("mujica: carousel index clamped", "index", i, "n", n)
			index.Set(r.clamp(i, n))
		}
	})
	hover, paused := ui.NewSignal(false), ui.NewSignal(false)
	if opts.Autoplay {
		r.autoplay(interval, func() bool {
			return r.count() > 1 && !paused.Get() && !hover.Get() && !root.FocusWithin()
		})
	}
	name := func() string { return fmt.Sprintf(r.position, index.Get()+1, r.count()) }
	return root.Style(s.Gap(u * 2)).Label(opts.Label).OnHover(hover.Set).OnKey(r.key).Children(func() {
		ui.Row().Style(s.Grow(1), s.MinHeight(120), s.Gap(u*2)).Children(func() {
			r.prev = iconButton("chevron-left", core.Msg("carousel.prev"), func() { r.step(-1) }).
				Disabled(func() bool { return r.count() < 2 || !r.wrap && index.Get() == 0 })
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.AlignSelf(s.Stretch), s.Overflow(s.Clip), s.Background(k.Surface),
				s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Radius(theme.CardRadius)).
				Role(ui.RoleGroup).Label(name).Children(func() {
				ui.For(func() []T {
					now := all.Get()
					if len(now) == 0 {
						return nil
					}
					i := r.clamp(index.Get(), len(now))
					return now[i : i+1]
				}, key, func(item T) {
					ui.Column().Style(s.Grow(1)).Children(func() { slide(item) })
				})
			})
			r.next = iconButton("chevron-right", core.Msg("carousel.next"), func() { r.step(1) }).
				Disabled(func() bool { return r.count() < 2 || !r.wrap && index.Get() == r.count()-1 })
		})
		ui.Row().Style(s.Justify(s.Center), s.Gap(u*2)).Children(func() {
			ui.Row().Style(s.Gap(u)).FocusGroup(ui.Horizontal).Children(func() {
				ui.For(func() []int {
					at := make([]int, r.count())
					for i := range at {
						at[i] = i
					}
					return at
				}, func(i int) int { return i }, r.dot)
			})
			if opts.Autoplay {
				carouselPause(paused)
			}
		})
	})
}

func (r *carousel) clamp(i, n int) int { return max(0, min(i, n-1)) }

func (r *carousel) goTo(i int) {
	n := ui.Untrack(r.count)
	if n == 0 {
		return
	}
	if r.wrap {
		i = (i%n + n) % n
	}
	if i < 0 || i >= n || i == r.index.Peek() {
		return
	}
	atPrev, atNext := r.prev.Focused(), r.next.Focused()
	r.index.Set(i)
	// A button that turns off drops the focus, and with it the arrows: the other one, on by then, takes it.
	if !r.wrap && i == 0 && atPrev {
		ui.Flush()
		r.next.Focus()
	} else if !r.wrap && i == n-1 && atNext {
		ui.Flush()
		r.prev.Focus()
	}
	r.c.Announce(fmt.Sprintf(r.position, i+1, n))
	slog.Debug("mujica: carousel slide", "index", i)
	r.changed()
}

func (r *carousel) step(by int) { r.goTo(r.index.Peek() + by) }

func (r *carousel) key(e ui.KeyEvent) bool {
	if r.dots > 0 || e.Mods != 0 {
		return false
	}
	switch e.Key {
	case ui.KeyLeft:
		r.step(-1)
	case ui.KeyRight:
		r.step(1)
	case ui.KeyHome:
		r.goTo(0)
	case ui.KeyEnd:
		r.goTo(ui.Untrack(r.count) - 1)
	default:
		return false
	}
	return true
}

// autoplay shows the next slide every interval while playing.
func (r *carousel) autoplay(interval time.Duration, playing func() bool) {
	stop := func() {}
	var arm func()
	arm = func() {
		stop = r.c.After(interval, func() {
			r.step(1)
			arm()
		})
	}
	on := ui.NewMemo(playing)
	ui.Effect(func() {
		stop()
		stop = func() {}
		if on.Get() {
			ui.Untrack(func() bool { arm(); return true })
		}
	})
	ui.OnCleanup(func() { stop() })
}

// dot is a position button: a filled diamond for the current slide.
func (r *carousel) dot(i int) {
	k := core.Tokens()
	on, hover := func() bool { return r.index.Get() == i }, ui.NewSignal(false)
	focused := false
	b := ui.ButtonBase()
	b.Style(s.Size(s.Length(theme.MinHitSize), s.Length(theme.MinHitSize)), s.Radius(theme.ControlRadius), s.Background(s.Transparent)).
		Label(func() string { return fmt.Sprintf(r.position, i+1, r.count()) }).Role(ui.RoleTab).AccessSelected(on).
		OnHover(hover.Set).OnClick(func() { r.goTo(i) }).
		// The arrows move the focus among the dots; the slide follows it.
		OnFocus(func(in bool) {
			if in == focused {
				return
			}
			focused = in
			if !in {
				r.dots--
				return
			}
			r.dots++
			r.goTo(i)
		}).
		Draw(func(p *ui.Painter, box ui.Rect) {
			cx, cy := box.X+box.W/2, box.Y+box.H/2
			switch {
			case r.index.Peek() == i:
				p.FillPath(internal.Diamond(cx, cy, 12), k.AccentText)
			case hover.Peek():
				p.FillPath(internal.Diamond(cx, cy, 8), k.TextMuted)
			default:
				p.StrokePath(internal.Diamond(cx, cy, 8), 1.25, k.TextMuted)
			}
		})
	ui.OnCleanup(func() {
		if focused {
			r.dots--
		}
	})
	ui.Effect(func() {
		on()
		hover.Get()
		b.Repaint()
	})
}

// carouselPause is the pause button: two bars, or a play triangle while paused.
func carouselPause(paused *ui.Signal[bool]) {
	k := core.Tokens()
	pause, play := core.Msg("carousel.pause"), core.Msg("carousel.play")
	b := ui.ButtonBase().Style(s.Size(s.Length(theme.MinHitSize), s.Length(theme.MinHitSize)), s.Radius(theme.ControlRadius),
		s.Hover(s.Background(k.SurfaceHover)), s.Pressed(s.Background(k.Selection))).
		Label(func() string {
			if paused.Get() {
				return play
			}
			return pause
		}).
		OnClick(func() {
			paused.Set(!paused.Peek())
			slog.Debug("mujica: carousel autoplay", "paused", paused.Peek())
		})
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		if !paused.Peek() {
			p.Fill(ui.Rect{X: cx - 4, Y: cy - 5, W: 3, H: 10}, k.AccentText, 0)
			p.Fill(ui.Rect{X: cx + 1, Y: cy - 5, W: 3, H: 10}, k.AccentText, 0)
			return
		}
		var tri ui.Path
		tri.MoveTo(cx-3, cy-5).LineTo(cx+5, cy).LineTo(cx-3, cy+5).Close()
		p.FillPath(&tri, k.AccentText)
	})
	ui.Effect(func() {
		paused.Get()
		b.Repaint()
	})
}
