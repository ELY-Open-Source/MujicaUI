package datetime

import (
	"fmt"
	"slices"
	"sort"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// EventColor picks an event's color from the theme's event palette.
type EventColor int

const (
	EventAccent EventColor = iota
	EventInfo
	EventSuccess
	EventWarning
	EventDanger
	EventNeutral
)

// CalendarEvent is one entry of the views; End is exclusive.
type CalendarEvent struct {
	ID       string
	Title    string
	Start    time.Time
	End      time.Time
	AllDay   bool
	Color    EventColor
	Location string
	// Attendees, Reminders and Repeat are edited by EventEditor.
	Attendees []Attendee
	Reminders []time.Duration
	Repeat    Recurrence
}

// CalendarChangeKind says what a view gesture did.
type CalendarChangeKind int

const (
	CalendarMove CalendarChangeKind = iota
	CalendarResize
	CalendarCreate
)

// CalendarChange is a move, resize or creation to apply.
type CalendarChange struct {
	Kind       CalendarChangeKind
	ID         string
	Start, End time.Time
	AllDay     bool
}

// eventPalette maps EventColor to tokens at 3:1 on Surface.
func eventPalette(k theme.Tokens) [6]s.Color {
	return [6]s.Color{k.AccentText, k.Info, k.Success, k.Warning, k.Danger, k.TextMuted}
}

// EventTone returns the color of c among the tokens k.
func EventTone(k theme.Tokens, c EventColor) s.Color {
	if c < EventAccent || c > EventNeutral {
		panic(fmt.Sprintf("mujica: EventColor %d out of range", c))
	}
	return eventPalette(k)[c]
}

// eventsCheck panics on events no view can place.
func eventsCheck(name string, events []CalendarEvent) {
	for _, e := range events {
		if e.ID == "" {
			panic("mujica: " + name + " event without ID")
		}
		if !e.End.After(e.Start) {
			panic(fmt.Sprintf("mujica: %s event %q ends before it starts", name, e.ID))
		}
	}
}

// calendarSource is the checked list of events a view shows.
type calendarSource struct {
	all *ui.Memo[[]CalendarEvent]
}

// calendarSourceOf reads events for the view name, again as the list or version changes, and checks them each time.
func calendarSourceOf[V ui.ListValue[CalendarEvent]](name, label string, events V, version func() int) calendarSource {
	title := "mujica: " + name
	if label != "" {
		title = fmt.Sprintf("mujica: %s %q", name, label)
	}
	read := core.List[CalendarEvent](events)
	if read == nil {
		panic("mujica: " + name + " requires non-nil events")
	}
	return calendarSource{ui.NewMemoFunc(func() []CalendarEvent {
		if version != nil {
			version()
		}
		list := read()
		eventsCheck(name, list)
		core.Unique(list, func(e CalendarEvent) string { return e.ID }, title)
		return list
	}, nil)}
}

// find returns the event of an ID as the list is now.
func (src calendarSource) find(id string) (CalendarEvent, bool) {
	i := slices.IndexFunc(src.all.Peek(), func(e CalendarEvent) bool { return e.ID == id })
	if i < 0 {
		return CalendarEvent{}, false
	}
	return src.all.Peek()[i], true
}

// calendarSpan is what a view shows of its events: those overlapping its days, by ID, and their layout.
type calendarSpan[T any] struct {
	byID map[string]CalendarEvent
	lay  T
}

// calendarSpanOf lays out the events overlapping [from, to), in order of start, again as either changes.
func calendarSpanOf[T any](src calendarSource, span func() (from, to time.Time), build func(hits []CalendarEvent) T) *ui.Memo[calendarSpan[T]] {
	return ui.NewMemoFunc(func() calendarSpan[T] {
		from, to := span()
		hits := eventsWithin(src.all.Get(), from, to)
		out := calendarSpan[T]{byID: make(map[string]CalendarEvent, len(hits)), lay: build(hits)}
		for _, ev := range hits {
			out.byID[ev.ID] = ev
		}
		return out
	}, nil)
}

// eventsWithin returns the events overlapping [from, to) by start, the longer first.
func eventsWithin(events []CalendarEvent, from, to time.Time) []CalendarEvent {
	var hits []CalendarEvent
	for _, ev := range events {
		if ev.Start.Before(to) && ev.End.After(from) {
			hits = append(hits, ev)
		}
	}
	sort.SliceStable(hits, func(a, b int) bool {
		x, y := hits[a], hits[b]
		if !x.Start.Equal(y.Start) {
			return x.Start.Before(y.Start)
		}
		return x.End.After(y.End)
	})
	return hits
}

// eventSpan is a placed interval, in any unit.
type eventSpan struct{ from, to float64 }

// eventColumns gives overlapping spans side-by-side columns and cluster widths.
func eventColumns(spans []eventSpan) (col, cols []int) {
	col, cols = make([]int, len(spans)), make([]int, len(spans))
	order := make([]int, len(spans))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return spans[order[a]].from < spans[order[b]].from })
	var ends []float64
	var cluster []int
	clusterEnd := -1.0
	flush := func() {
		for _, i := range cluster {
			cols[i] = len(ends)
		}
		cluster, ends = cluster[:0], ends[:0]
	}
	for _, i := range order {
		sp := spans[i]
		if len(cluster) > 0 && sp.from >= clusterEnd {
			flush()
		}
		placed := false
		for at, end := range ends {
			if end <= sp.from {
				ends[at], col[i], placed = sp.to, at, true
				break
			}
		}
		if !placed {
			col[i] = len(ends)
			ends = append(ends, sp.to)
		}
		cluster = append(cluster, i)
		clusterEnd = max(clusterEnd, sp.to)
	}
	flush()
	return col, cols
}

// eventDayStart is d's first instant in loc.
func eventDayStart(d core.Date, loc *time.Location) time.Time {
	return time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, loc)
}

// eventTimeText formats an event's wall-clock span in loc.
func eventTimeText(ev CalendarEvent, loc *time.Location, hour12 bool) string {
	if ev.AllDay {
		return core.Msg("event_chip.all_day")
	}
	cfg := timeConfig{hour12: hour12}
	from, to := ev.Start.In(loc), ev.End.In(loc)
	return timeText(TimeOfDay{from.Hour(), from.Minute(), 0}, cfg) + " – " + timeText(TimeOfDay{to.Hour(), to.Minute(), 0}, cfg)
}

// eventShift moves ev by days, keeping wall time.
func eventShift(ev CalendarEvent, days int, loc *time.Location) (CalendarChange, string) {
	from, to := ev.Start.In(loc), ev.End.In(loc)
	ch := CalendarChange{Kind: CalendarMove, ID: ev.ID, AllDay: ev.AllDay}
	if ev.AllDay {
		ch.Start, ch.End = eventDayStart(core.DateOf(from).AddDays(days), loc), eventDayStart(core.DateOf(to).AddDays(days), loc)
		return ch, ""
	}
	day := core.DateOf(from).AddDays(days)
	wall := TimeOfDay{from.Hour(), from.Minute(), from.Second()}
	at, n := dateTimeResolve(day, wall, loc)
	if p := eventWallProblem(day, wall, loc, n); p != "" {
		return ch, p
	}
	ch.Start, ch.End = at, at.Add(ev.End.Sub(ev.Start))
	return ch, ""
}

// eventWallProblem reports a wall time DST skips or repeats.
func eventWallProblem(day core.Date, wall TimeOfDay, loc *time.Location, n int) string {
	key := ""
	switch {
	case n == 0:
		key = "date_time_picker.gap"
	case n > 1:
		key = "date_time_picker.ambiguous"
	default:
		return ""
	}
	return fmt.Sprintf(core.Msg(key), day.String()+" "+fmt.Sprintf("%02d:%02d", wall.Hour, wall.Minute), loc.String())
}

// eventLocation panics without a caller zone; views never assume UTC.
func eventLocation(name string, loc *time.Location) *time.Location {
	if loc == nil {
		panic("mujica: " + name + " needs a Location")
	}
	return loc
}
