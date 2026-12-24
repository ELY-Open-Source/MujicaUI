package datetime

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// columns lists the choosable values of each part.
func (e *timeEditor) columns() {
	d := core.Density()
	h := d.ControlHeight() - 4
	ui.Row().Style(s.Gap(d.Unit())).Children(func() {
		for _, part := range timeParts(e.cfg) {
			ui.ScrollView().Style(s.Height(h*6), s.Width(d.ControlHeight()*1.5)).Children(func() {
				ui.Column().FocusGroup(ui.Vertical).Role(ui.RoleRadioGroup).Label(core.Msg(timePartNames[part])).Children(func() {
					ui.For(func() []int { return timeColumnValues(e.draft.Get(), part, e.cfg) }, func(v int) int { return v }, func(v int) { e.option(part, v, h) })
				})
			})
		}
	})
}

// timeColumnValues are the values a column offers: an hour is 0 to 23, a period 0 or 1.
func timeColumnValues(t TimeOfDay, part timePart, cfg timeConfig) []int {
	from, to, step := 0, 60, 1
	switch part {
	case timeHourPart:
		to = 24
		if cfg.hour12 {
			from = t.Hour / 12 * 12
			to = from + 12
		}
	case timeMinutePart:
		step = cfg.minuteStep
	case timeSecondPart:
		step = cfg.secondStep
	case timePeriodPart:
		to = 2
	}
	var values []int
	for v := from; v < to; v += step {
		values = append(values, v)
	}
	return values
}

// timeColumnTime is t with v of a column in part, and the first and last time v stands for.
func timeColumnTime(t TimeOfDay, part timePart, v int) (o, lo, hi TimeOfDay) {
	switch part {
	case timeHourPart:
		return TimeOfDay{v, t.Minute, t.Second}, TimeOfDay{v, 0, 0}, TimeOfDay{v, 59, 59}
	case timeMinutePart:
		return TimeOfDay{t.Hour, v, t.Second}, TimeOfDay{t.Hour, v, 0}, TimeOfDay{t.Hour, v, 59}
	case timeSecondPart:
		o = TimeOfDay{t.Hour, t.Minute, v}
		return o, o, o
	}
	return TimeOfDay{t.Hour%12 + v*12, t.Minute, t.Second}, TimeOfDay{v * 12, 0, 0}, TimeOfDay{v*12 + 11, 59, 59}
}

// option makes the row of v in the column of part.
func (e *timeEditor) option(part timePart, v int, h float32) {
	k, cfg := core.Tokens(), e.cfg
	text := fmt.Sprintf("%02d", v)
	switch {
	case part == timePeriodPart:
		text = timePeriod(v * 12)
	case part == timeHourPart && cfg.hour12:
		text = fmt.Sprintf("%d", timeHour12(v))
	}
	on := ui.NewMemo(func() bool {
		o, _, _ := timeColumnTime(e.draft.Get(), part, v)
		return o == e.draft.Get()
	})
	item := ui.ButtonBase().Role(ui.RoleRadio).Checked(on).Label(text).
		Disabled(func() bool {
			_, lo, hi := timeColumnTime(e.draft.Get(), part, v)
			return hi.Compare(cfg.min) < 0 || lo.Compare(cfg.max) > 0
		}).
		OnClick(func() {
			o, _, _ := timeColumnTime(e.draft.Peek(), part, v)
			e.set(part, o)
		}).
		Draw(func(p *ui.Painter, r ui.Rect) {
			if on.Peek() {
				core.DatetimeSelectedMark(p, r, k.OnAccent)
			}
		})
	ui.Effect(func() {
		on.Get()
		item.Repaint()
	})
	item.Style(s.Height(h), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Radius(theme.ControlRadius),
		s.Dynamic(func() s.Attr {
			if on.Get() {
				return s.Of(s.Background(k.Accent), s.TextColor(k.OnAccent))
			}
			return s.Of(s.TextColor(k.Text), s.Hover(s.Background(k.SurfaceHover)), s.Pressed(s.Background(k.Selection)))
		}))
	item.Children(func() { ui.Text(text).Style(s.FontFeatures("tnum")) })
	if on.Peek() {
		item.ScrollIntoView(ui.ScrollIntoViewOptions{})
	}
}
