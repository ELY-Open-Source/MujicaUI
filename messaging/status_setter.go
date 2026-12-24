package messaging

import (
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CustomStatus stores content and an optional expiry.
type CustomStatus struct {
	Emoji, Text string
	Until       time.Time
}

// StatusSetterOptions configure a StatusSetter.
type StatusSetterOptions struct {
	// Location defines day boundaries; nil uses local time.
	Location *time.Location
}

var statusClear = []struct {
	key   string
	after time.Duration
}{
	{"status_setter.never", 0}, {"status_setter.30m", 30 * time.Minute}, {"status_setter.1h", time.Hour},
	{"status_setter.4h", 4 * time.Hour}, {"status_setter.today", -1}, {"status_setter.week", -2},
}

// statusSetter is the value one StatusSetter edits and its root.
type statusSetter struct {
	st   *ui.Signal[CustomStatus]
	root ui.Element
}

// edit changes the value as the user's edit.
func (e *statusSetter) edit(change func(*CustomStatus)) {
	v := e.st.Peek()
	change(&v)
	if v == e.st.Peek() {
		return
	}
	e.st.Set(v)
	slog.Debug("mujica: status_setter changed", "emoji", v.Emoji, "until", v.Until)
	e.root.SetChanged()
}

// StatusSetter edits st's emoji and text, and when it clears.
func StatusSetter(st *ui.Signal[CustomStatus], opts StatusSetterOptions) ui.Element {
	if st == nil {
		panic("mujica: StatusSetter requires non-nil st")
	}
	loc := opts.Location
	if loc == nil {
		loc = time.Local
	}
	u := core.Density().Unit()
	e := &statusSetter{st: st, root: ui.Column().Style(s.Gap(u * 2)).Role(ui.RoleGroup).Label(core.Msg("status_setter.label"))}
	return e.root.Children(func() {
		var face ui.Element
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			face = e.emoji()
			e.text()
		})
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() { e.expiry(loc, face) })
	})
}

// emoji is the face button and its picker.
func (e *statusSetter) emoji() ui.Element {
	k := core.Tokens()
	h := core.Density().ControlHeight()
	picking := ui.NewSignal(false)
	b := ui.ButtonBase().Style(s.Size(s.Length(h), s.Length(h)), s.Radius(theme.ControlRadius), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth),
		s.BorderColor(k.ControlBorder), s.Hover(s.Background(k.SurfaceHover))).Label(core.Msg("status_setter.emoji"))
	b.OnClick(func() { picking.Set(!picking.Peek()) })
	b.Children(func() {
		ui.Text(func() string {
			if face := e.st.Get().Emoji; face != "" {
				return face
			}
			return "🙂"
		}).Style(s.FontSize(core.FontSize(18)))
	})
	core.CloseBlocked(b, picking, nil, func() {
		overlay.Popover(b, picking, overlay.PopoverOptions{Label: core.Msg("emoji_picker.label")}, func() {
			EmojiPicker(func(emoji string) {
				picking.Set(false)
				e.edit(func(v *CustomStatus) { v.Emoji = emoji })
			}, EmojiPickerOptions{})
		})
	})
	return b
}

// text is the status line's field, kept together with the value.
func (e *statusSetter) text() {
	draft := ui.NewSignal(e.st.Peek().Text)
	ui.Watch(func() string { return e.st.Get().Text }, func(v, _ string) { draft.Set(v) })
	field, _ := input.TextInput(draft, input.TextInputOptions{Placeholder: core.Msg("status_setter.placeholder"),
		Label: core.Msg("status_setter.text"), Clearable: true})
	field.OnChange(func() { e.edit(func(v *CustomStatus) { v.Text = draft.Peek() }) }).Style(s.Grow(1))
}

// expiry chooses when the status clears; home takes the focus as the status is cleared.
func (e *statusSetter) expiry(loc *time.Location, home ui.Element) {
	k := core.Tokens()
	c := ui.Current()
	options := make([]input.SelectOption[int], len(statusClear))
	for i, o := range statusClear {
		options[i] = input.SelectOption[int]{Value: i, Label: core.Msg(o.key)}
	}
	format := func(t time.Time) string { return core.MessagingDate(t.In(loc), "status_setter.until") }
	// A time set from outside has no option: the select shows it as its placeholder.
	last := e.st.Peek().Until
	choice, loaded := ui.NewSignal(statusChoice(last)), ui.NewSignal(format(last))
	ui.Watch(func() time.Time { return e.st.Get().Until }, func(until, _ time.Time) {
		if until.Equal(last) {
			return
		}
		last = until
		if !until.IsZero() {
			loaded.Set(format(until))
		}
		choice.Set(statusChoice(until))
	})
	label := core.Msg("status_setter.clearAfter")
	ui.Text(label).Style(s.TextColor(k.TextMuted), s.SingleLine(true), s.NoShrink(true))
	ui.DynamicOn(loaded.Get, func(text string) {
		picker := input.Select(choice, options, input.SelectOptions{Label: label, Placeholder: text})
		picker.OnChange(func() {
			last = statusUntil(c.Now().In(loc), statusClear[choice.Peek()].after)
			e.edit(func(v *CustomStatus) { v.Until = last })
		})
	})
	set := func() bool { return !e.st.Get().Until.IsZero() }
	ui.Show(set, func() {
		ui.Text(func() string { return format(e.st.Get().Until) }).
			Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
	})
	ui.Box().Style(s.Grow(1))
	input.Button(core.Msg("status_setter.clear"), func() {
		// The button turns off now, and would drop the focus.
		home.Focus()
		last = time.Time{}
		choice.Set(0)
		e.edit(func(v *CustomStatus) { *v = CustomStatus{} })
	}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }}).
		Disabled(func() bool { return e.st.Get() == CustomStatus{} })
}

// statusChoice is the option a loaded time shows as: never, or none.
func statusChoice(until time.Time) int {
	if until.IsZero() {
		return 0
	}
	return -1
}

func statusUntil(now time.Time, d time.Duration) time.Time {
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	switch {
	case d == 0:
		return time.Time{}
	case d == -1:
		return day.AddDate(0, 0, 1)
	case d == -2:
		// Weeks end on Sunday night: the next Monday at midnight.
		add := (8 - int(day.Weekday())) % 7
		if add == 0 {
			add = 7
		}
		return day.AddDate(0, 0, add)
	}
	return now.Add(d)
}
