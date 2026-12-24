package datetime

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// datetimeGridConfig describes a page of month or year cells, addressed by ordinal; bindings run its funcs, which follow what they read.
type datetimeGridConfig struct {
	// pageOf returns the first ordinal and count of the page holding o; every page has the same count.
	pageOf  func(o int) (start, n int)
	cols    int
	page    int
	title   func(start int) string
	prev    string
	next    string
	text    func(o int) string
	label   func(o int) string
	chosen  func(o int) bool
	current func(o int) bool
	enabled func(o int) bool
	// muted greys cells of the page that belong to a neighbor page.
	muted     func(o, start int) bool
	autoFocus bool
}

// datetimeGrid draws the page of cursor; a click on an enabled cell runs onPick. Its cells stay as the page changes.
func datetimeGrid(cursor *ui.Signal[int], cfg datetimeGridConfig, onPick func(o int)) ui.Element {
	c, k, d := ui.Current(), core.Tokens(), core.Density()
	start := ui.NewMemo(func() int {
		first, _ := cfg.pageOf(cursor.Get())
		return first
	})
	_, n := cfg.pageOf(cursor.Peek())
	return ui.Column().Style(s.Gap(d.Unit()*2), s.NoShrink(true), s.Width(d.ControlHeight()*7)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(d.Unit()), s.BorderWidth(0, 0, theme.BorderWidth, 0), s.BorderColor(k.Border), s.Padding(d.Unit(), 0)).Children(func() {
			core.IconAction(icons.Must("chevron-left"), cfg.prev, func() { cursor.Set(cursor.Peek() - cfg.page) })
			calendarTitle(func() string { return cfg.title(start.Get()) })
			core.IconAction(icons.Must("chevron-right"), cfg.next, func() { cursor.Set(cursor.Peek() + cfg.page) })
		})
		cells := make([]ui.Element, n)
		at := func() ui.Element { return cells[cursor.Peek()-start.Peek()] }
		grid := ui.Column().Style(s.Gap(d.Unit())).FocusGroup(ui.Horizontal | ui.Vertical)
		grid.OnKey(func(ev ui.KeyEvent) bool {
			to, ok := datetimeGridKey(cursor.Peek(), ev, cfg)
			if ok {
				cursor.Set(to)
				// The cells show the new page once this handler is done.
				c.Post(func() { at().Focus(ui.FocusOptions{FocusVisible: true}) })
			}
			return ok
		})
		grid.Children(func() {
			for r := 0; r < n; r += cfg.cols {
				ui.Row().Children(func() {
					for i := r; i < min(r+cfg.cols, n); i++ {
						o := func() int { return start.Get() + i }
						cells[i] = calendarCell(calendarCellConfig{
							w: d.ControlHeight() * 7 / float32(cfg.cols), h: d.ControlHeight(), mark: 6,
							label: func() string { return cfg.label(o()) },
							text:  func() string { return cfg.text(o()) },
							look: func() calendarCellLook {
								v := o()
								return calendarCellLook{chosen: cfg.chosen(v), enabled: cfg.enabled(v), current: cfg.current(v), muted: cfg.muted(v, start.Get())}
							},
							onPick: func() {
								v := start.Peek() + i
								onPick(v)
								cursor.Set(v)
							},
						})
					}
				})
			}
		})
		if cfg.autoFocus && ui.Untrack(func() bool { return cfg.enabled(cursor.Get()) }) {
			at().AutoFocus()
		}
	})
}

// datetimeGridKey is where a key moves the cursor from o.
func datetimeGridKey(o int, ev ui.KeyEvent, cfg datetimeGridConfig) (to int, ok bool) {
	if ev.Mods != 0 {
		return o, false
	}
	first, last := datetimeGridBounds(o, cfg)
	switch ev.Key {
	case ui.KeyLeft:
		return o - 1, true
	case ui.KeyRight:
		return o + 1, true
	case ui.KeyUp:
		return o - cfg.cols, true
	case ui.KeyDown:
		return o + cfg.cols, true
	case ui.KeyPageUp:
		return o - cfg.page, true
	case ui.KeyPageDown:
		return o + cfg.page, true
	case ui.KeyHome:
		return first, true
	case ui.KeyEnd:
		return last, true
	}
	return o, false
}

// datetimeGridBounds returns the page's own first and last ordinals.
func datetimeGridBounds(o int, cfg datetimeGridConfig) (first, last int) {
	start, n := cfg.pageOf(o)
	first, last = start, start+n-1
	for first < last && cfg.muted(first, start) {
		first++
	}
	for last > first && cfg.muted(last, start) {
		last--
	}
	return first, last
}

// datetimeGridField is the field and popup shared by MonthPicker and YearPicker.
type datetimeGridField struct {
	// text follows and is empty without a value.
	text               func() string
	placeholder, label string
	clearable          bool
	// readOnly follows; nil is false.
	readOnly func() bool
	// home is the ordinal the popup opens on, read at each opening.
	home func() int
}

// datetimeGridPicker draws f and its popup; onPick gets the ordinal picked, onClear runs on the clear button.
func datetimeGridPicker(f datetimeGridField, cfg datetimeGridConfig, onPick func(o int), onClear func()) ui.Element {
	d := core.Density()
	open, cursor := ui.NewSignal(false), ui.NewSignal(0)
	readOnly := func() bool { return f.readOnly != nil && f.readOnly() }
	toggle := func() {
		if !readOnly() {
			cursor.Set(f.home())
			open.Set(!open.Peek())
		}
	}
	col := ui.Column().Style(s.Width(d.ControlHeight()*6), s.Gap(d.Unit()), s.Align(s.Stretch))
	return col.Children(func() {
		field := core.DatetimeField(ui.Row(), nil, f.readOnly)
		field.Children(func() {
			core.DatetimeTrigger(f.text, f.placeholder, "calendar", toggle).Label(f.label).Description(f.text).
				OnKey(func(ev ui.KeyEvent) bool {
					if ev.Key != ui.KeyDown || ev.Mods != 0 || open.Peek() || readOnly() {
						return false
					}
					toggle()
					return true
				})
			if f.clearable {
				ui.Show(func() bool { return f.text() != "" && !readOnly() }, func() {
					core.IconAction(icons.Must("x"), core.Msg("calendar.clear"), onClear)
				})
			}
		})
		core.DatetimePopup(field, open, f.readOnly, func() {
			cfg.autoFocus = true
			datetimeGrid(cursor, cfg, func(o int) {
				open.Set(false)
				onPick(o)
			})
		})
	})
}
