package chart

import (
	"fmt"
	"log/slog"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CalendarHeatmapOptions configure a CalendarHeatmap.
type CalendarHeatmapOptions struct {
	Frame ChartFrame
	// WeekStart picks each column's first weekday; zero follows the locale.
	WeekStart datetime.WeekStart
	Format    func(v float64) string
}

// CalendarHeatmap colors each day of year, a column per week; values follows, nil is none.
func CalendarHeatmap(year *ui.Signal[int], values func() map[core.Date]float64, opts CalendarHeatmapOptions) ui.Element {
	if year == nil {
		panic(fmt.Sprintf("mujica: CalendarHeatmap %q requires non-nil value signal", opts.Frame.Label))
	}
	shownYear := func() int {
		y := year.Get()
		if y < 1 || y > 9999 {
			panic("mujica: CalendarHeatmap year out of range")
		}
		return y
	}
	k := core.Tokens()
	u := core.Density().Unit()
	size := core.FontSize(theme.CaptionSize)
	weekStart := datetime.CalendarFirstWeekday(opts.WeekStart)
	missing, less, more := core.Msg("chart.missing"), core.Msg("calendar_heatmap.less"), core.Msg("calendar_heatmap.more")
	wrap := ui.Column().Style(s.Gap(u*2), s.MinWidth(0))
	turn := func(by int) {
		y := year.Peek() + by
		if y < 1 || y > 9999 {
			return
		}
		year.Set(y)
		wrap.SetChanged()
		slog.Debug("mujica: calendar_heatmap year", "year", y)
	}
	return wrap.Children(func() {
		ui.Row().Style(s.Gap(u), s.Align(s.Center)).Children(func() {
			core.IconAction(icons.Must("chevron-left"), core.Msg("calendar_heatmap.prev"), func() { turn(-1) }).Disabled(func() bool { return shownYear() <= 1 })
			ui.Text(func() string { return strconv.Itoa(shownYear()) }).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.Width(64), s.TextAlign(s.Center))
			core.IconAction(icons.Must("chevron-right"), core.Msg("calendar_heatmap.next"), func() { turn(1) }).Disabled(func() bool { return shownYear() >= 9999 })
		})
		ch := NewChart(opts.Frame)
		ch.Build(func() ChartSpec {
			first := core.Date{Year: shownYear(), Month: time.January, Day: 1}
			var days map[core.Date]float64
			if values != nil {
				days = values()
			}
			colors := core.Resolved()
			n := int(first.AddMonths(12).Civil().Sub(first.Civil()).Hours() / 24)
			lead := (int(first.Weekday()) - int(weekStart) + 7) % 7
			weeks := (lead + n + 6) / 7
			top := 0.0
			for i := range n {
				if v, ok := days[first.AddDays(i)]; ok {
					top = max(top, v)
				}
			}
			// level is a day's color step, 0 to 4.
			level := func(i int) int {
				v, ok := days[first.AddDays(i)]
				if !ok || v <= 0 || top <= 0 {
					return 0
				}
				return 1 + min(3, int(v/top*4))
			}
			geom := func(r ui.Rect) (x, y, step float32) {
				step = min((r.W-36)/float32(weeks), (r.H-48)/7)
				return r.X + 32, r.Y + 18, step
			}
			cell := func(r ui.Rect, i int) ui.Rect {
				x, y, step := geom(r)
				at := lead + i
				return ui.Rect{X: x + float32(at/7)*step, Y: y + float32(at%7)*step, W: step - 2, H: step - 2}
			}
			spec := ChartSpec{Marks: n}
			spec.Readout = func(i int) string {
				d := first.AddDays(i)
				v, ok := days[d]
				s := d.String() + " · "
				if !ok {
					return s + missing
				}
				return s + ChartValue(v, opts.Format)
			}
			spec.Move = func(i int, key ui.Key) int {
				step := map[ui.Key]int{ui.KeyLeft: -7, ui.KeyRight: 7, ui.KeyUp: -1, ui.KeyDown: 1}[key]
				return max(0, min(n-1, i+step))
			}
			spec.Pick = func(r ui.Rect, x, y float32) int {
				x0, y0, step := geom(r)
				col, row := int((x-x0)/step), int((y-y0)/step)
				i := col*7 + row - lead
				if x < x0 || y < y0 || row > 6 || i < 0 || i >= n {
					return -1
				}
				return i
			}
			spec.Draw = func(p *ui.Painter, r ui.Rect, active int) {
				x0, y0, step := geom(r)
				for i := range n {
					b := cell(r, i)
					if lv := level(i); lv == 0 {
						p.Fill(b, k.SurfaceHover, 2)
					} else {
						p.Fill(b, internal.Ramp(colors, float64(lv)/4), 2)
					}
					if d := first.AddDays(i); d.Day == 1 {
						ChartText(p, d.Format("Jan"), b.X, y0-4, size, k.TextMuted, 0, 1)
					}
					if i == active {
						p.Border(ui.Rect{X: b.X - 2, Y: b.Y - 2, W: b.W + 4, H: b.H + 4}, k.Text, 2, 3)
					}
				}
				for row := 0; row < 7; row += 2 {
					wd := time.Weekday((int(weekStart) + row) % 7)
					ChartText(p, wd.String()[:3], x0-4, y0+float32(row)*step+step/2, size, k.TextMuted, 1, 0.5)
				}
				ly := y0 + 7*step + 8
				w, _ := ChartText(p, less, x0, ly, size, k.TextMuted, 0, 0)
				for lv := range 5 {
					sw := ui.Rect{X: x0 + w + 6 + float32(lv)*(step+2), Y: ly + 2, W: step - 2, H: step - 2}
					if lv == 0 {
						p.Fill(sw, k.SurfaceHover, 2)
					} else {
						p.Fill(sw, internal.Ramp(colors, float64(lv)/4), 2)
					}
				}
				ChartText(p, more, x0+w+12+5*(step+2), ly, size, k.TextMuted, 0, 0)
			}
			return spec
		})
	})
}
