package datetime

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// chipAt places an event in column i; a drag moves it, one of its bottom edge resizes it.
func (g *timeGridState) chipAt(i int, id string, place *ui.Memo[timePlaced]) {
	c, slot, ev := ui.Current(), g.cfg.slot, g.event(id)
	snap := func(v float32) int { return int(math.Round(float64(v/g.slotH))) * slot }
	mine := ui.NewMemo(func() bool {
		now := g.gesture.Get()
		return now.active && now.id == id && now.day == i
	})
	// pull is how far a drag of a kind has moved the event, in whole slots.
	pull := func(kind CalendarChangeKind) float32 {
		if now := g.gesture.Get(); mine.Get() && now.kind == kind {
			return float32(snap(now.dy)) * g.hourH / 60
		}
		return 0
	}
	height := func() float32 { return float32(place.Get().to-place.Get().from) * g.hourH / 60 }
	box := ui.Box().Style(s.Position(s.Absolute), s.Padding(1), s.Dynamic(func() s.Attr {
		pl := place.Get()
		return s.Of(s.Top(float32(pl.from)*g.hourH/60+pull(CalendarMove)), s.Height(max(height()+pull(CalendarResize), theme.MinHitSize)),
			s.Left(s.Percent(100*float32(pl.col)/float32(pl.cols))), s.Width(s.Percent(100/float32(pl.cols))))
	}))
	box.Children(func() {
		var chip ui.Element
		// dragged keeps the release of a drag from being a click.
		dragged := false
		drag := func(kind CalendarChangeKind) func(ui.PointerEvent) {
			var from ui.Point
			return func(p ui.PointerEvent) {
				now := g.gesture.Peek()
				held := now.active && now.id == id && now.day == i && now.kind == kind
				switch {
				case p.Button != 0:
				case p.Kind == ui.PointerPress:
					from = p.Window
				case p.Kind == ui.PointerMove && (held || !now.active && p.Window != from):
					g.gesture.Set(timeGesture{active: true, kind: kind, id: id, day: i, dx: p.Window.X - from.X, dy: p.Window.Y - from.Y})
				case p.Kind == ui.PointerRelease && held:
					dragged = true
					c.Post(func() { dragged = false })
					g.gesture.Set(timeGesture{})
					minutes := snap(now.dy)
					if kind == CalendarResize {
						if minutes != 0 {
							g.apply(timeResize(ev(), minutes, g.loc))
						}
						return
					}
					days := int(math.Round(float64(now.dx / max(chip.LayoutBounds().W*float32(place.Peek().cols), 1))))
					if minutes != 0 || days != 0 {
						g.apply(timeMove(ev(), days, minutes, g.loc))
					}
				case p.Kind == ui.PointerCancel && held:
					g.gesture.Set(timeGesture{})
				}
			}
		}
		chip = eventChip(ev, func() {
			if !dragged {
				g.open(id)
			}
		}, g.loc, func() bool { return height() < g.hourH*0.75 }, EventChipOptions{Hour12: g.hour12, Selected: mine.Get})
		chip.Style(s.Width(s.Fill), s.Height(s.Fill)).OnPointer(drag(CalendarMove)).OnKey(func(k ui.KeyEvent) bool {
			minutes := map[ui.Key]int{ui.KeyUp: -slot, ui.KeyDown: slot}[k.Key]
			days := map[ui.Key]int{ui.KeyLeft: -1, ui.KeyRight: 1}[k.Key]
			switch {
			case k.Mods == ui.Alt && (minutes != 0 || days != 0):
				g.apply(timeMove(ev(), days, minutes, g.loc))
			case k.Mods == ui.Alt|ui.Shift && minutes != 0:
				g.apply(timeResize(ev(), minutes, g.loc))
			default:
				return false
			}
			return true
		})
		resize := core.Msg("calendar_week_view.resize")
		ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0), s.Height(6), s.Cursor(s.CursorResizeNS)).
			Label(func() string { return fmt.Sprintf(resize, ev().Title) }).OnPointer(drag(CalendarResize))
	})
}
