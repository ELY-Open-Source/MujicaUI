package datetime

import (
	"math"
	"time"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// timeGridLayout places each day's events in minutes with side-by-side columns.
func timeGridLayout(hits []CalendarEvent, first core.Date, days int, loc *time.Location) []timeGridDay {
	out := make([]timeGridDay, days)
	for i := range out {
		day := first.AddDays(i)
		from, to := eventDayStart(day, loc), eventDayStart(day.AddDays(1), loc)
		var spans []eventSpan
		for _, ev := range hits {
			if !ev.Start.Before(to) || !ev.End.After(from) {
				continue
			}
			if ev.AllDay || ev.End.Sub(ev.Start) >= 24*time.Hour {
				out[i].allDay = append(out[i].allDay, ev.ID)
				continue
			}
			a, b := 0, 24*60
			if !ev.Start.Before(from) {
				a = timeWallMinutes(ev.Start.In(loc))
			}
			if ev.End.Before(to) {
				b = timeWallMinutes(ev.End.In(loc))
			}
			b = max(b, a+1)
			out[i].timed = append(out[i].timed, timePlaced{id: ev.ID, from: a, to: b})
			spans = append(spans, eventSpan{float64(a), float64(b)})
		}
		col, cols := eventColumns(spans)
		for j := range out[i].timed {
			out[i].timed[j].col, out[i].timed[j].cols = col[j], cols[j]
		}
	}
	return out
}

func timeWallMinutes(t time.Time) int { return t.Hour()*60 + t.Minute() }

// timeCreate makes an event over slots [a, b).
func timeCreate(day core.Date, a, b int, slot int, loc *time.Location) (CalendarChange, string) {
	from, fromHits := timeAt(day, a*slot, loc)
	to, toHits := timeAt(day, b*slot, loc)
	if p := eventWallProblem(timeDay(day, a*slot), timeWall(a*slot), loc, fromHits); p != "" {
		return CalendarChange{}, p
	}
	if p := eventWallProblem(timeDay(day, b*slot), timeWall(b*slot), loc, toHits); p != "" {
		return CalendarChange{}, p
	}
	return CalendarChange{Kind: CalendarCreate, Start: from, End: to}, ""
}

// timeMove shifts ev by days and minutes of wall time.
func timeMove(ev CalendarEvent, days, minutes int, loc *time.Location) (CalendarChange, string) {
	from := ev.Start.In(loc)
	day := core.DateOf(from).AddDays(days)
	m := timeWallMinutes(from) + minutes
	at, n := timeAt(day, m, loc)
	if p := eventWallProblem(timeDay(day, m), timeWall(m), loc, n); p != "" {
		return CalendarChange{}, p
	}
	return CalendarChange{Kind: CalendarMove, ID: ev.ID, Start: at, End: at.Add(ev.End.Sub(ev.Start))}, ""
}

// timeResize moves ev's end by minutes of wall time.
func timeResize(ev CalendarEvent, minutes int, loc *time.Location) (CalendarChange, string) {
	to := ev.End.In(loc)
	day, m := core.DateOf(to), timeWallMinutes(to)+minutes
	at, n := timeAt(day, m, loc)
	if p := eventWallProblem(timeDay(day, m), timeWall(m), loc, n); p != "" {
		return CalendarChange{}, p
	}
	if !at.After(ev.Start) {
		return CalendarChange{}, core.Msg("calendar_week_view.too_short")
	}
	return CalendarChange{Kind: CalendarResize, ID: ev.ID, Start: ev.Start, End: at}, ""
}

// timeAt resolves minute m of day as wall time.
func timeAt(day core.Date, m int, loc *time.Location) (time.Time, int) {
	return dateTimeResolve(timeDay(day, m), timeWall(m), loc)
}

func timeDay(day core.Date, m int) core.Date {
	return day.AddDays(int(math.Floor(float64(m) / (24 * 60))))
}

func timeWall(m int) TimeOfDay {
	m = ((m % (24 * 60)) + 24*60) % (24 * 60)
	return TimeOfDay{m / 60, m % 60, 0}
}
