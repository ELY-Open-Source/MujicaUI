package datetime

import (
	"fmt"
	"log/slog"
	"reflect"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// timeGridConfig is what the week and day views give their grid.
type timeGridConfig struct {
	log   string
	slot  int
	today func() core.Date
	now   time.Time
	// first is the first of the days shown.
	first *ui.Memo[core.Date]
	days  int
}

// timeGesture is a drag in progress on the time grid.
type timeGesture struct {
	active bool
	kind   CalendarChangeKind
	id     string
	day    int
	anchor int
	dx, dy float32
	cur    int
}

// timeGridDay is one column's timed and all-day events.
type timeGridDay struct {
	timed  []timePlaced
	allDay []string
}

type timePlaced struct {
	id        string
	from, to  int
	col, cols int
}

// timeGridState is the live state of one time grid.
type timeGridState struct {
	*calendarView
	cfg          timeGridConfig
	span         *ui.Memo[calendarSpan[[]timeGridDay]]
	gesture      *ui.Signal[timeGesture]
	now          *ui.Signal[time.Time]
	hourH, slotH float32
}

// timeGridSlot checks and defaults the slot length.
func timeGridSlot(name string, slot int) int {
	if slot == 0 {
		return 30
	}
	if slot < 0 || 60%slot != 0 && slot%60 != 0 {
		panic(fmt.Sprintf("mujica: %s SlotMinutes %d must divide an hour", name, slot))
	}
	return slot
}

// timeGrid draws day columns and turns gestures into changes.
func (v *calendarView) timeGrid(cfg timeGridConfig) {
	k, d, loc := core.Tokens(), core.Density(), v.loc
	v.problem = ui.NewSignal("")
	v.log = func(ch CalendarChange) {
		slog.Debug("mujica: "+cfg.log+" change", "kind", ch.Kind, "id", ch.ID, "start", ch.Start, "end", ch.End)
	}
	g := &timeGridState{calendarView: v, cfg: cfg, gesture: ui.NewSignal(timeGesture{}), now: calendarNow(cfg.now), hourH: d.ControlHeight() * 2}
	g.slotH = g.hourH * float32(cfg.slot) / 60
	g.span = calendarSpanOf(v.calendarSource, func() (from, to time.Time) {
		return eventDayStart(cfg.first.Get(), loc), eventDayStart(cfg.first.Get().AddDays(cfg.days), loc)
	}, func(hits []CalendarEvent) []timeGridDay { return timeGridLayout(hits, cfg.first.Get(), cfg.days, loc) })
	cursors := make([]*ui.Signal[int], cfg.days)
	for i := range cursors {
		cursors[i] = ui.NewSignal(8 * 60 / cfg.slot)
	}
	gutter, caption := d.ControlHeight()*1.6, s.FontSize(core.FontSize(theme.CaptionSize))
	eachDay := func(fn func(i int, day core.Date)) {
		ui.DynamicOn(cfg.first.Get, func(first core.Date) {
			for i := range cfg.days {
				fn(i, first.AddDays(i))
			}
		})
	}
	ui.Row().Children(func() {
		ui.Box().Style(s.Width(gutter), s.NoShrink(true))
		eachDay(func(_ int, day core.Date) { g.head(day) })
	})
	ui.Row().Style(s.BorderWidth(0, 0, theme.BorderWidth, 0), s.BorderColor(k.Border)).Children(func() {
		ui.Text(core.Msg("calendar_week_view.all_day")).Style(s.Width(gutter), s.NoShrink(true), caption, s.TextColor(k.TextMuted), s.Padding(d.Unit()))
		eachDay(func(i int, day core.Date) {
			cell := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.MinHeight(theme.MinHitSize), s.Padding(d.Unit()/2), s.Gap(d.Unit()/2))
			cell.OnDrop(func(id monthDrag, _ ui.Point) { v.drop(id, day) }).Children(func() {
				ui.For(func() []string { return g.span.Get().lay[i].allDay }, func(id string) string { return id }, func(id string) { v.chip(id, g.event(id)) })
			})
		})
	})
	ui.ScrollView().Style(s.Height(g.hourH * 9)).Children(func() {
		ui.Row().Children(func() {
			ui.Column().Style(s.Width(gutter), s.NoShrink(true)).Children(func() {
				for h := range 24 {
					hour := ui.Text(timeText(TimeOfDay{h, 0, 0}, timeConfig{hour12: v.hour12})).
						Style(s.Height(g.hourH), caption, s.TextColor(k.TextMuted), s.FontFeatures("tnum"), s.Padding(0, d.Unit()))
					if h == 8 {
						hour.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Start, NearestContainer: true})
					}
				}
			})
			eachDay(func(i int, day core.Date) { g.column(i, day, cursors[i]) })
		})
	})
	core.DatetimeError(v.problem)
}

// event reads the event of an id as it is now.
func (g *timeGridState) event(id string) func() CalendarEvent {
	return func() CalendarEvent { return g.span.Get().byID[id] }
}

// head is the button over a day's column.
func (g *timeGridState) head(day core.Date) {
	k, d, today := core.Tokens(), core.Density(), ui.NewMemo(func() bool { return day == g.cfg.today() })
	ui.ButtonBase().Label(core.DatetimeDayLabel(day)).OnClick(func() { g.choose(day) }).
		Style(s.Grow(1), s.Basis(0), s.MinHeight(theme.MinHitSize), s.Gap(d.Unit()), s.Radius(theme.ControlRadius), s.Dynamic(func() s.Attr {
			if today.Get() {
				return s.Background(k.Selection)
			}
			return s.Hover(s.Background(k.SurfaceHover))
		})).
		Children(func() {
			ui.Text(core.Msg("calendar.weekday_"+strconv.Itoa(int(day.Weekday())))).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
			ui.Text(strconv.Itoa(day.Day)).Style(s.TextColor(k.Text), s.FontFeatures("tnum"), s.When(today, s.FontWeight(s.Bold), s.TextColor(k.AccentText)))
		})
}

// column is one day: lines, events, preview and cursor.
func (g *timeGridState) column(i int, day core.Date, cursor *ui.Signal[int]) {
	k, slots := core.Tokens(), 24*60/g.cfg.slot
	create := func(a, b int) { g.apply(timeCreate(day, a, b, g.cfg.slot, g.loc)) }
	col := ui.Box().Focusable().Role(ui.RoleGroup).Label(fmt.Sprintf(core.Msg("calendar_week_view.column"), core.DatetimeDayLabel(day))).
		Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(g.hourH*24), s.BorderWidth(0, 0, 0, theme.BorderWidth), s.BorderColor(k.Border))
	col.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || !col.Focused() {
			return false
		}
		switch ev.Key {
		case ui.KeyUp:
			cursor.Set(max(0, cursor.Peek()-1))
		case ui.KeyDown:
			cursor.Set(min(slots-1, cursor.Peek()+1))
		case ui.KeyEnter:
			create(cursor.Peek(), cursor.Peek()+1)
		default:
			return false
		}
		return true
	})
	var pressY float32
	col.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		at := max(0, min(slots-1, int(ev.Y/g.slotH)))
		now := g.gesture.Peek()
		mine := now.active && now.kind == CalendarCreate && now.day == i
		switch {
		case ev.Kind == ui.PointerPress && !now.active:
			pressY = ev.Window.Y
			g.gesture.Set(timeGesture{active: true, kind: CalendarCreate, day: i, anchor: at, cur: at})
		case ev.Kind == ui.PointerMove && mine:
			now.dy, now.cur = ev.Window.Y-pressY, at
			g.gesture.Set(now)
		case ev.Kind == ui.PointerRelease && mine:
			g.gesture.Set(timeGesture{})
			cursor.Set(now.anchor)
			if now.dy >= 4 || now.dy <= -4 {
				create(min(now.anchor, now.cur), max(now.anchor, now.cur)+1)
			}
		case ev.Kind == ui.PointerCancel && mine:
			g.gesture.Set(timeGesture{})
		}
	})
	col.Draw(func(p *ui.Painter, r ui.Rect) {
		for h := 1; h < 24; h++ {
			internal.Rule(p, r.X, r.X+r.W, r.Y+float32(h)*g.hourH, k.Border)
		}
		if col.Focused() {
			box := ui.Rect{X: r.X + 2, Y: r.Y + float32(cursor.Peek())*g.slotH + 1, W: r.W - 4, H: g.slotH - 2}
			p.Fill(box, k.Selection, theme.ControlRadius)
			core.DatetimeSelectedMark(p, box, k.Focus)
		}
		if now := g.gesture.Peek(); now.active && now.kind == CalendarCreate && now.day == i {
			a, b := min(now.anchor, now.cur), max(now.anchor, now.cur)+1
			box := ui.Rect{X: r.X + 2, Y: r.Y + float32(a)*g.slotH, W: r.W - 4, H: float32(b-a) * g.slotH}
			p.Fill(box, k.Selection, theme.ControlRadius)
			p.StrokeDashed(box, k.AccentText, theme.ControlRadius, theme.BorderWidth)
		}
	})
	ui.Effect(func() {
		cursor.Get()
		g.gesture.Get()
		col.Repaint()
	})
	timed := ui.NewMemoFunc(func() []timePlaced { return g.span.Get().lay[i].timed }, func(a, b []timePlaced) bool { return reflect.DeepEqual(a, b) })
	col.Children(func() {
		ui.For(func() []string {
			var ids []string
			for _, pl := range timed.Get() {
				ids = append(ids, pl.id)
			}
			return ids
		}, func(id string) string { return id }, func(id string) {
			g.chipAt(i, id, ui.NewMemo(func() timePlaced {
				for _, pl := range timed.Get() {
					if pl.id == id {
						return pl
					}
				}
				return timePlaced{cols: 1}
			}))
		})
		currentTimeLine(g.loc, day, g.now, g.hour12)
	})
}
