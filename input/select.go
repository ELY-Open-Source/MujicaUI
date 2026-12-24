package input

import (
	"cmp"
	"log/slog"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// SelectOption is one choice of a Select or MultiSelect; Value is unique.
type SelectOption[T comparable] struct {
	Value    T
	Label    string
	Disabled bool
}

// SelectOptions configure a Select.
type SelectOptions struct {
	// Placeholder shows while nothing is chosen; empty uses "Select…".
	Placeholder string
	// Clearable adds a button and Backspace/Delete for the zero value.
	Clearable bool
	// Empty shows when options are none; empty uses "No options".
	Empty string
	// Label names the select for assistive technology.
	Label string
}

// selectChoice is the option that holds the value, if any.
type selectChoice struct {
	label string
	found bool
}

// Select chooses value from options, in a popup or typing.
func Select[T comparable, V ui.ListValue[SelectOption[T]]](value *ui.Signal[T], options V, opts SelectOptions) ui.Element {
	name := titled("Select", opts.Label)
	if value == nil {
		panic(name + " requires non-nil value signal")
	}
	list := selectList[T](options, name)
	c, open, byValue := ui.Current(), ui.NewSignal(false), choicesByValue(list, func(o SelectOption[T]) T { return o.Value }, name)
	chosen := ui.NewMemo(func() selectChoice {
		o, found := byValue.Get()[value.Get()]
		return selectChoice{o.Label, found}
	})

	parts := ui.SelectBaseOpen(value, open)
	root := parts.Trigger
	root.OnChange(func() { slog.Debug("mujica: select changed", "label", opts.Label, "value", value.Peek()) })
	// The base reports its own choices, not these.
	edit := func(v T) {
		if v != value.Peek() {
			value.Set(v)
			root.SetChanged()
		}
	}
	clearValue := func() {
		var zero T
		edit(zero)
	}
	clearKey := func(k ui.KeyEvent) bool {
		if k.Mods != 0 || k.Key != ui.KeyBackspace && k.Key != ui.KeyDelete || !opts.Clearable || !chosen.Peek().found {
			return false
		}
		clearValue()
		return true
	}
	var prefix string
	var typedAt time.Time
	jump := func(text string) {
		if strings.TrimSpace(text) == "" {
			return
		}
		now := c.Now()
		if now.Sub(typedAt) > time.Second {
			prefix = ""
		}
		prefix, typedAt = prefix+strings.ToLower(text), now
		all := list()
		if i := selectFind(all, value.Peek(), prefix); i >= 0 {
			edit(all[i].Value)
		}
	}
	off := core.Disabled(root)
	ui.AfterFrame(func() {
		if prefix != "" && off() {
			prefix = ""
		}
	})

	placeholder := cmp.Or(opts.Placeholder, core.Msg("select.placeholder"))
	if opts.Label != "" {
		root.Label(opts.Label)
	}
	root.Value(func() string { return chosen.Get().label }).OnKey(clearKey).
		TextClient(selectTyping{jump, root.Bounds})
	// The base fills a column and shrinks in a row.
	root.Style(s.Width(s.MaxContent), s.NoShrink(true))
	SelectField(root, open.Get, func() {
		ui.Text(func() string {
			if v := chosen.Get(); v.found {
				return v.label
			}
			return placeholder
		}).Style(s.SingleLine(true), s.Grow(1), s.Shrink(1),
			s.When(func() bool { return !chosen.Get().found }, s.TextColor(s.Palette.TextMuted)))
		if opts.Clearable {
			ui.Show(func() bool { return chosen.Get().found }, func() { selectClear(core.Msg("select.clear"), clearValue) })
		}
	})
	core.CloseBlocked(root, open, nil, func() {
		parts.Popup(func(panel ui.Element) {
			SelectPanel(panel, cmp.Or(opts.Label, placeholder)).Style(s.MinWidth(root.LayoutBounds().W)).OnKey(clearKey)
			// In a ScrollView the options lose their "2 of 5".
			rows := ui.Column().Style(s.MaxHeight(280), s.Overflow(s.Scroll))
			// The base moves among enabled options only.
			selectScrollKeys(panel, rows, func() bool {
				return !slices.ContainsFunc(list(), func(o SelectOption[T]) bool { return !o.Disabled })
			})
			rows.Children(func() {
				ui.Show(func() bool { return len(list()) == 0 }, func() { SelectNote(cmp.Or(opts.Empty, core.Msg("select.empty"))) })
				// By value, so that a changed label keeps the focus.
				ui.For(func() []T { return selectValues(list()) }, func(v T) T { return v }, func(v T) {
					row := parts.Item(v).Disabled(func() bool { return byValue.Get()[v].Disabled })
					chosen := func() bool { return value.Get() == v && !byValue.Get()[v].Disabled }
					SelectRow(row, row.Focused, chosen, func() string { return byValue.Get()[v].Label })
					selectItem(row, chosen)
				})
			})
			// An option that goes or turns off drops the focus.
			ui.WatchFunc(byValue.Get, func(_, _ map[T]SelectOption[T]) {
				c.Post(func() {
					if !c.FocusInOverlay() {
						panel.Focus()
					}
				})
			}, nil)
		})
	})
	return root
}

// selectList reads options, which must not be nil.
func selectList[T comparable, V ui.ListValue[SelectOption[T]]](options V, name string) func() []SelectOption[T] {
	list := core.List[SelectOption[T]](options)
	if list == nil {
		panic(name + " requires non-nil options")
	}
	return list
}

func selectValues[T comparable](options []SelectOption[T]) []T {
	values := make([]T, len(options))
	for i, o := range options {
		values[i] = o.Value
	}
	return values
}

// SelectLabel returns the label of the option that holds v, and whether one does.
func SelectLabel[T comparable](options []SelectOption[T], v T) (string, bool) {
	for _, o := range options {
		if o.Value == v {
			return o.Label, true
		}
	}
	return "", false
}

// selectFind returns the enabled option matching prefix, -1 for none.
func selectFind[T comparable](options []SelectOption[T], current T, prefix string) int {
	start := 0
	// Repeating one letter cycles through the options starting with it.
	if r := []rune(prefix); strings.Count(prefix, string(r[0])) == len(r) {
		prefix = string(r[0])
		for i, o := range options {
			if o.Value == current {
				start = i + 1
			}
		}
	}
	for n := range options {
		i := (start + n) % len(options)
		if !options[i].Disabled && strings.HasPrefix(strings.ToLower(options[i].Label), prefix) {
			return i
		}
	}
	return -1
}

// selectTyping hands typed text, from input methods too, to jump.
type selectTyping struct {
	jump func(text string)
	box  func() ui.Rect
}

func (t selectTyping) InsertText(text string, _ bool, _, _ int) { t.jump(text) }

func (selectTyping) Compose(string, int, bool, int, int) {}

func (selectTyping) EndComposition() {}

// TextInputState puts an input method's candidates below the field.
func (t selectTyping) TextInputState() ui.TextInputState {
	r := t.box()
	return ui.TextInputState{Caret: ui.Rect{X: r.X, Y: r.Y, W: theme.BorderWidth, H: r.H}}
}

// SelectField styles root as a field that opens a popup, with content and a chevron; open follows.
func SelectField(root ui.Element, open func() bool, content func()) {
	if !root.Valid() {
		panic("mujica: SelectField requires live root element")
	}
	if open == nil {
		panic("mujica: SelectField requires non-nil open")
	}
	if content == nil {
		panic("mujica: SelectField requires non-nil content")
	}
	d, accent := core.Density(), s.BorderColor(core.Tokens().AccentText)
	root.Style(
		s.MinHeight(d.ControlHeight()), s.MinWidth(180), s.Padding(0, d.Unit()*2, 0, d.Unit()*3), s.Gap(d.Unit()*2),
		s.Justify(s.Start), s.Radius(theme.ControlRadius), s.Background(s.Palette.Surface),
		s.BorderWidth(theme.BorderWidth), s.BorderColor(s.Palette.Border), s.Hover(s.BorderColor(s.Palette.Text)),
		s.When(open, accent, s.Hover(accent)))
	// MyGo rings no element that takes text.
	root.FocusRing(false).Draw(func(p *ui.Painter, r ui.Rect) {
		if root.FocusVisible() {
			p.FocusRing(r, theme.ControlRadius)
		}
	})
	root.Children(func() {
		content()
		selectChevron(open)
	})
}

// selectChevron is the arrow of a field: up while its popup shows.
func selectChevron(open func() bool) ui.Element {
	up, down := icons.Must("chevron-up"), icons.Must("chevron-down")
	return ui.Icon(func() *ui.SVG {
		if open() {
			return up
		}
		return down
	}).Style(s.Size(16, 16), s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
}

var selectClearLook = s.Of(
	s.Size(s.Length(theme.MinHitSize), s.Length(theme.MinHitSize)), s.Margin(-5), s.NoShrink(true), s.Radius(theme.ControlRadius),
	s.Align(s.Center), s.Justify(s.Center), s.TextColor(s.Palette.TextMuted), s.Cursor(s.CursorPointer),
	s.Hover(s.Background(s.Palette.SurfaceHover)), s.Disabled(s.Invisible(true), s.Position(s.Absolute)))

// selectClear is a cross button without a Tab stop, gone while disabled.
func selectClear[L ui.StringValue](name L, onClick func()) {
	ui.Box().Style(selectClearLook).Role(ui.RoleButton).Label(name).OnClick(onClick).Children(func() {
		ui.Icon(icons.Must("x")).Style(s.Size(14, 14))
	})
}

// SelectPanel styles a popup's panel and names it; the caller gives it its width.
func SelectPanel(panel ui.Element, name string) ui.Element {
	if !panel.Valid() {
		panic("mujica: SelectPanel requires live panel element")
	}
	return panel.Style(core.OverlayStyle(), s.Padding(4)).FocusRing(false).Label(name)
}

// selectScrollKeys lets the keys scroll rows while off holds: when no row takes the focus.
func selectScrollKeys(panel, rows ui.Element, off func() bool) {
	at := ui.NewScrollState()
	rows.TrackScroll(at)
	panel.OnKey(func(k ui.KeyEvent) bool { return off() && selectScroll(rows, at, k) })
}

// selectScroll scrolls rows by the keys, as MyGo scrolls a view.
func selectScroll(rows ui.Element, at *ui.ScrollState, k ui.KeyEvent) bool {
	const line = 40
	h := rows.LayoutBounds().H
	page := max(h-line, h/2)
	by, ok := map[ui.Key]float32{
		ui.KeyUp: -line, ui.KeyDown: line, ui.KeyPageUp: -page, ui.KeyPageDown: page, ui.KeyHome: -at.MaxY(), ui.KeyEnd: at.MaxY(),
	}[k.Key]
	if !ok || k.Mods != 0 {
		return false
	}
	at.ScrollTo(0, at.Y()+by)
	return true
}

// SelectRow styles an option row: chosen has the selection fill and a check, highlighted a side bar. Both follow.
func SelectRow[L ui.StringValue](row ui.Element, highlighted, chosen func() bool, label L) {
	if !row.Valid() {
		panic("mujica: SelectRow requires live row element")
	}
	if highlighted == nil {
		panic("mujica: SelectRow requires non-nil highlighted")
	}
	if chosen == nil {
		panic("mujica: SelectRow requires non-nil chosen")
	}
	if core.IsNil(label) {
		panic("mujica: SelectRow requires non-nil label")
	}
	d, accent, on := core.Density(), core.Tokens().AccentText, ui.NewMemo(highlighted)
	row.Style(
		s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*3, 0, d.Unit()*2), s.Gap(d.Unit()*2), s.Radius(theme.ControlRadius),
		s.When(on, s.Background(s.Palette.SurfaceHover)), s.When(chosen, s.Background(s.Palette.Selection), s.TextColor(accent)))
	row.FocusRing(false).Draw(func(p *ui.Painter, r ui.Rect) {
		if on.Peek() {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + 4, W: 2, H: r.H - 8}, accent, 1)
		}
	})
	ui.Effect(func() {
		on.Get()
		row.Repaint()
	})
	row.Label(label).Children(func() {
		SelectCheck(chosen)
		ui.Text(label).Style(s.SingleLine(true))
	})
}

// selectItem corrects how a row of a SelectBase takes the highlight.
func selectItem(row ui.Element, chosen func() bool) {
	// MyGo opens the popup without scrolling to the choice.
	if ui.Untrack(chosen) {
		row.ScrollIntoView(ui.ScrollIntoViewOptions{})
	}
	// MyGo's hover also takes rows that scroll under the pointer.
	row.OnHover(func(bool) {}).OnPointerMove(func(float32, float32) {
		if !row.Focused() {
			// A scroll here would move the next row under it.
			row.Focus(ui.FocusOptions{NoRing: true, PreventScroll: true})
		}
	})
}

// SelectCheck reserves room for the chosen mark and shows it while on.
func SelectCheck(on func() bool) {
	if on == nil {
		panic("mujica: SelectCheck requires non-nil on")
	}
	ui.Icon(icons.Must("check")).Style(s.Size(16, 16), s.NoShrink(true), s.TextColor(core.Tokens().AccentText),
		s.Invisible(func() bool { return !on() }))
}

// SelectNote shows a muted line in a popup, as an empty state.
func SelectNote(text string) {
	d := core.Density()
	ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*3), s.Align(s.Center)).Children(func() {
		ui.Text(text).Style(s.TextColor(s.Palette.TextMuted))
	})
}
