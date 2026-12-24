package agent

import (
	"fmt"
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ScreenshotFrame is one caller-supplied frame of the agent's screen.
type ScreenshotFrame struct {
	Image   ui.ImageSource
	Caption string
	// At is the time since the run started.
	At time.Duration
}

// ScreenshotStreamState is the shown frame; unpaused, it follows the newest.
type ScreenshotStreamState struct {
	Index  int
	Paused bool
}

// ScreenshotStreamOptions configure a ScreenshotStream.
type ScreenshotStreamOptions struct {
	// Height of the viewport; 280 DIPs when zero.
	Height float32
}

// ScreenshotStream shows screen frames live, paused or stepped.
func ScreenshotStream[V ui.ListValue[ScreenshotFrame]](st *ui.Signal[ScreenshotStreamState], frames V, opts ScreenshotStreamOptions) ui.Element {
	if st == nil {
		panic("mujica: ScreenshotStream needs a state")
	}
	read := core.List[ScreenshotFrame](frames)
	if read == nil {
		panic("mujica: ScreenshotStream requires non-nil frames")
	}
	if opts.Height < 0 {
		panic("mujica: ScreenshotStream Height is negative")
	}
	h := opts.Height
	if h == 0 {
		h = 280
	}
	all := ui.NewMemoFunc(func() []ScreenshotFrame {
		v := read()
		for i, f := range v {
			if f.Image == nil {
				panic(fmt.Sprintf("mujica: ScreenshotStream frame %d has no Image", i))
			}
		}
		return v
	}, nil)
	count := func() int { return len(all.Get()) }
	index := ui.NewMemo(func() int {
		v := st.Get()
		if v.Index < 0 {
			panic(fmt.Sprintf("mujica: ScreenshotStream Index %d is negative", v.Index))
		}
		if !v.Paused || v.Index >= count() { // frames may be dropped while paused
			return max(0, count()-1)
		}
		return v.Index
	})
	// The caller's state says which frame shows.
	follow := func(i int) {
		if v := st.Peek(); v.Index != i {
			v.Index = i
			st.Set(v)
		}
	}
	c := ui.Current()
	start := c.After(0, func() { follow(index.Peek()) })
	ui.OnCleanup(start)
	ui.Watch(index.Get, func(i, _ int) { follow(i) })
	k := core.Tokens()
	u := core.Density().Unit()
	paused := func() bool { return st.Get().Paused }
	frame := func() ScreenshotFrame {
		if v := all.Get(); index.Get() < len(v) {
			return v[index.Get()]
		}
		return ScreenshotFrame{}
	}
	root := AgentCard().Label(core.Msg("screenshot_stream.label"))
	moved := func(v ScreenshotStreamState) {
		st.Set(v)
		slog.Debug("mujica: screenshot_stream move", "index", v.Index, "paused", v.Paused)
		root.SetChanged()
	}
	step := func(d int) {
		if n := len(all.Peek()); n > 0 {
			next := ScreenshotStreamState{Index: max(0, min(n-1, index.Peek()+d)), Paused: true}
			if next != st.Peek() {
				moved(next)
			}
		}
	}
	toggle := func() { moved(ScreenshotStreamState{Index: index.Peek(), Paused: !st.Peek().Paused}) }
	return root.Children(func() {
		view := ui.Box().Style(s.Width(s.Fill), s.Height(h), s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip),
			s.Radius(theme.ControlRadius), s.Background(k.Background), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border)).
			Focusable().Label(core.Msg("screenshot_stream.label"))
		view.OnKey(func(e ui.KeyEvent) bool {
			if e.Mods != 0 {
				return false
			}
			switch e.Key {
			case ui.KeyLeft:
				step(-1)
			case ui.KeyRight:
				step(1)
			case ui.KeySpace:
				toggle()
			default:
				return false
			}
			return true
		})
		view.Children(func() {
			ui.Show(func() bool { return count() == 0 }, func() {
				AgentCaption(core.Msg("screenshot_stream.waiting"))
			}, func() {
				ui.Image(func() ui.ImageSource { return frame().Image }).Fit(ui.Contain).Style(s.Width(s.Fill), s.Height(s.Fill)).
					Label(func() string { return frame().Caption })
			})
		})
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			core.IconAction(icons.Must("chevron-left"), core.Msg("screenshot_stream.prev"), func() { step(-1) }).
				Disabled(func() bool { return index.Get() == 0 })
			pause, live := core.Msg("screenshot_stream.pause"), core.Msg("screenshot_stream.live")
			input.Button(func() string {
				if paused() {
					return live
				}
				return pause
			}, toggle, input.ButtonOptions{Variant: agentVariant(input.Secondary)}).Disabled(func() bool { return count() == 0 })
			core.IconAction(icons.Must("chevron-right"), core.Msg("screenshot_stream.next"), func() { step(1) }).
				Disabled(func() bool { return index.Get() >= count()-1 })
			format := core.Msg("screenshot_stream.counter")
			AgentCaption(func() string { return fmt.Sprintf(format, min(index.Get()+1, count()), count()) }).Role(ui.RoleStatus)
			ui.Show(func() bool { return count() > 0 }, func() {
				ui.Text(func() string { return frame().Caption }).Style(s.SingleLine(true), s.Grow(1), s.Shrink(1))
				AgentCaption(func() string { return AgentDuration(frame().At) })
			})
			ui.Show(func() bool { return !paused() && count() > 0 }, func() {
				AgentStatus(func() AgentState { return AgentRunning },
					AgentStatusOptions{Label: core.Msg("screenshot_stream.following"), Still: true})
			})
		})
	})
}
