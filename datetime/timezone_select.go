package datetime

import (
	"cmp"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TimezoneSelectOptions configure a TimezoneSelect.
type TimezoneSelectOptions struct {
	// Zones are the IANA names offered; empty uses built-ins.
	Zones []string
	// Common are pinned first; empty uses a built-in short list.
	Common []string
	// Now follows and dates the offsets; nil is the window's clock.
	Now   func() time.Time
	Label string
}

var timezoneCommon = []string{"UTC", "Asia/Shanghai", "Asia/Tokyo", "Europe/London", "Europe/Paris", "America/New_York", "America/Los_Angeles"}

var timezoneWorld = []string{"Pacific/Honolulu", "America/Anchorage", "America/Los_Angeles", "America/Denver", "America/Chicago",
	"America/Mexico_City", "America/New_York", "America/Toronto", "America/Bogota", "America/Lima", "America/Caracas",
	"America/Santiago", "America/Halifax", "America/St_Johns", "America/Sao_Paulo", "America/Argentina/Buenos_Aires",
	"Atlantic/Azores", "UTC", "Europe/London", "Europe/Dublin", "Europe/Lisbon", "Africa/Lagos", "Europe/Paris",
	"Europe/Berlin", "Europe/Madrid", "Europe/Rome", "Europe/Amsterdam", "Europe/Stockholm", "Europe/Warsaw",
	"Africa/Cairo", "Africa/Johannesburg", "Europe/Athens", "Europe/Helsinki", "Europe/Kyiv", "Europe/Istanbul",
	"Asia/Jerusalem", "Europe/Moscow", "Asia/Riyadh", "Africa/Nairobi", "Asia/Tehran", "Asia/Dubai", "Asia/Kabul",
	"Asia/Karachi", "Asia/Tashkent", "Asia/Kolkata", "Asia/Kathmandu", "Asia/Dhaka", "Asia/Yangon", "Asia/Bangkok",
	"Asia/Jakarta", "Asia/Ho_Chi_Minh", "Asia/Shanghai", "Asia/Hong_Kong", "Asia/Taipei", "Asia/Singapore",
	"Asia/Manila", "Australia/Perth", "Asia/Seoul", "Asia/Tokyo", "Australia/Darwin", "Australia/Adelaide",
	"Australia/Brisbane", "Australia/Sydney", "Pacific/Guam", "Pacific/Noumea", "Pacific/Auckland", "Pacific/Fiji",
	"Pacific/Chatham", "Pacific/Tongatapu", "Pacific/Kiritimati"}

var timezoneCache sync.Map

// timezoneLoad resolves an IANA name once or panics.
func timezoneLoad(name string) *time.Location {
	if v, ok := timezoneCache.Load(name); ok {
		return v.(*time.Location)
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(fmt.Sprintf("mujica: TimezoneSelect zone %q: %v", name, err))
	}
	timezoneCache.Store(name, loc)
	return loc
}

// TimezoneOffset formats a zone's offset at t, as "UTC+09:00".
func TimezoneOffset(loc *time.Location, t time.Time) string {
	_, off := t.In(loc).Zone()
	sign := "+"
	if off < 0 {
		sign, off = "−", -off
	}
	return fmt.Sprintf("UTC%s%02d:%02d", sign, off/3600, off%3600/60)
}

// TimezoneSelect searches zones by name or offset into zone.
func TimezoneSelect(zone *ui.Signal[string], opts TimezoneSelectOptions) ui.Element {
	title := pickerTitle("TimezoneSelect", opts.Label)
	if zone == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil value signal", title))
	}
	zones, common := opts.Zones, opts.Common
	if len(zones) == 0 {
		zones = timezoneWorld
	}
	if len(common) == 0 {
		common = timezoneCommon
	}
	for _, names := range [][]string{zones, common} {
		for _, z := range names {
			timezoneLoad(z)
		}
		core.Unique(names, func(z string) string { return z }, "mujica: "+title)
	}
	now := minuteClock(opts.Now)
	text := ui.NewMemo(func() string {
		z := zone.Get()
		if z == "" {
			return ""
		}
		return TimezoneOffset(timezoneLoad(z), now()) + " · " + timezoneName(z)
	})
	d, open := core.Density(), ui.NewSignal(false)
	root := ui.Column().Style(s.Width(d.ControlHeight()*9), s.Gap(d.Unit()), s.Align(s.Stretch))
	choose := func(name string) {
		open.Set(false)
		if from := zone.Peek(); name != from {
			slog.Debug("mujica: timezone_select change", "from", from, "to", name)
			zone.Set(name)
			root.SetChanged()
		}
	}
	return root.Children(func() {
		field := pickerTrigger{text: text.Get, placeholder: core.Msg("timezone_select.placeholder"), icon: "clock",
			label: cmp.Or(opts.Label, core.Msg("timezone_select.label"))}.field(open)
		core.DatetimePopup(field, open, nil, func() {
			timezonePanel(func(query string) []timezoneEntry { return timezoneFilter(zones, common, query, now()) }, zone.Get, choose)
		})
	})
}

// pickerTrigger is the field of a picker, whose button toggles the popup.
type pickerTrigger struct {
	text                     func() string
	placeholder, icon, label string
	// problem and readOnly follow; nil is none.
	problem  func() string
	readOnly func() bool
	// opened runs before the popup shows.
	opened func()
	// more makes content after the button.
	more func()
}

// field makes the field; Down on its button opens the popup too.
func (p pickerTrigger) field(open *ui.Signal[bool]) ui.Element {
	problem, readOnly := followed(p.problem), followed(p.readOnly)
	toggle := func() {
		if readOnly() {
			return
		}
		if !open.Peek() && p.opened != nil {
			p.opened()
		}
		open.Set(!open.Peek())
	}
	field := core.DatetimeField(ui.Row(), func() bool { return problem() != "" }, readOnly)
	return field.Children(func() {
		core.DatetimeTrigger(p.text, p.placeholder, p.icon, toggle).Label(p.label).Description(p.text).Error(problem).
			OnKey(func(ev ui.KeyEvent) bool {
				if ev.Mods != 0 || ev.Key != ui.KeyDown || open.Peek() || readOnly() {
					return false
				}
				toggle()
				return true
			})
		if p.more != nil {
			p.more()
		}
	})
}

type timezoneEntry struct {
	name, offset string
	common       bool
}

// timezoneFilter matches names and offsets, common zones first.
func timezoneFilter(zones, common []string, query string, now time.Time) []timezoneEntry {
	q := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(query, " ", "_")))
	var out []timezoneEntry
	add := func(names []string, isCommon bool) {
		for _, z := range names {
			off := TimezoneOffset(timezoneLoad(z), now)
			if q == "" || strings.Contains(strings.ToLower(z), q) || strings.Contains(strings.ToLower(off), q) {
				out = append(out, timezoneEntry{z, off, isCommon})
			}
		}
	}
	add(common, true)
	add(zones, false)
	return out
}

// timezoneName is a zone's city part, readable.
func timezoneName(z string) string {
	return strings.ReplaceAll(z, "_", " ")
}

// timezoneLine is a line of the list: a zone, or a heading with its message key.
type timezoneLine struct {
	timezoneEntry
	heading string
}

// timezoneLines puts a heading above the common zones and above all.
func timezoneLines(list []timezoneEntry) []timezoneLine {
	var lines []timezoneLine
	for i, z := range list {
		if i == 0 || z.common != list[i-1].common {
			key := "timezone_select.all"
			if z.common {
				key = "timezone_select.common"
			}
			lines = append(lines, timezoneLine{heading: key})
		}
		lines = append(lines, timezoneLine{timezoneEntry: z})
	}
	return lines
}

// timezonePanel makes the search field and the list that filter gives for its text; choose takes a zone's name.
func timezonePanel(filter func(query string) []timezoneEntry, chosen func() string, choose func(name string)) {
	c, k, d := ui.Current(), core.Tokens(), core.Density()
	query, at := ui.NewSignal(""), ui.NewSignal(0)
	list := ui.NewMemoFunc(func() []timezoneEntry { return filter(query.Get()) }, slices.Equal[[]timezoneEntry])
	lit := ui.NewMemo(func() timezoneEntry {
		if i := at.Get(); i < len(list.Get()) {
			return list.Get()[i]
		}
		return timezoneEntry{}
	})
	search := core.Msg("timezone_select.search")
	field, in := input.TextInput(query, input.TextInputOptions{Placeholder: search, Label: search, OnSubmit: func() {
		if z := lit.Peek(); z.name != "" {
			choose(z.name)
		}
	}})
	field.OnChange(func() { at.Set(0) })
	in.AutoFocus()
	in.OnShortcut(0, ui.KeyDown, func() { at.Set(max(min(at.Peek()+1, len(list.Peek())-1), 0)) })
	in.OnShortcut(0, ui.KeyUp, func() { at.Set(max(at.Peek()-1, 0)) })
	size := c.Size()
	ui.ScrollView().Style(s.MaxHeight(func() float32 { return min(d.ControlHeight()*8, size.Get().Height/2) })).Children(func() {
		ui.Show(func() bool { return len(list.Get()) == 0 }, func() {
			ui.Text(core.Msg("timezone_select.empty")).Style(s.TextColor(k.TextMuted), s.Padding(d.Unit()*2))
		})
		ui.For(func() []timezoneLine { return timezoneLines(list.Get()) }, func(l timezoneLine) timezoneLine { return l }, func(l timezoneLine) {
			if l.heading != "" {
				ui.Text(core.Msg(l.heading)).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.Padding(d.Unit(), d.Unit()*2))
				return
			}
			timezoneRow(l.timezoneEntry, func() bool { return lit.Get() == l.timezoneEntry }, func() bool { return chosen() == l.name }, func() { choose(l.name) })
		})
	})
}

// timezoneRow makes one zone; highlighted and chosen follow.
func timezoneRow(z timezoneEntry, highlighted, chosen func() bool, onClick func()) {
	k, d, name := core.Tokens(), core.Density(), timezoneName(z.name)
	row := ui.ButtonBase().Label(z.offset + " " + name).OnClick(onClick)
	row.Style(s.MinHeight(d.ControlHeight()), s.Justify(s.Start), s.Gap(d.Unit()*3), s.Padding(0, d.Unit()*2), s.Radius(theme.ControlRadius),
		s.Hover(s.Background(k.SurfaceHover)),
		s.When(func() bool { return chosen() || highlighted() }, s.Background(k.Selection), s.Hover(s.Background(k.Selection))))
	ui.Watch(highlighted, func(on, _ bool) {
		if on {
			row.ScrollIntoView(ui.ScrollIntoViewOptions{})
		}
	})
	row.Children(func() {
		ui.Text(z.offset).Style(s.Width(d.ControlHeight()*2.4), s.NoShrink(true), s.FontFeatures("tnum"), s.TextColor(k.TextMuted))
		ui.Text(name).Style(s.TextColor(k.Text), s.Grow(1), s.Shrink(1), s.SingleLine(true), s.Ellipsis("…"))
		ui.Show(chosen, func() {
			ui.Icon(icons.Must("check")).Style(s.Size(16, 16), s.NoShrink(true), s.TextColor(k.AccentText))
		})
	})
}
