package datetime

import (
	"log/slog"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// EventEditorOptions configure an EventEditor.
type EventEditorOptions struct {
	// Location is the zone times are edited in; required.
	Location  *time.Location
	Hour12    bool
	WeekStart WeekStart
	Label     string
	// OnSave runs once a valid draft is written to the event.
	OnSave func()
	// OnCancel runs as the user discards the draft.
	OnCancel func()
}

// eventDraft is the copy of an event being edited, and whether Save was tried.
type eventDraft struct {
	// from is the event as the draft was made.
	from            CalendarEvent
	title, location *ui.Signal[string]
	allDay, tried   *ui.Signal[bool]
	start, end      *ui.Signal[time.Time]
	names           *ui.Signal[[]string]
	attendees       *ui.Signal[[]Attendee]
	reminders       *ui.Signal[[]time.Duration]
	repeat          *ui.Signal[Recurrence]
}

func newEventDraft(ev CalendarEvent) *eventDraft {
	ev = eventCopy(ev)
	return &eventDraft{from: ev, title: ui.NewSignal(ev.Title), location: ui.NewSignal(ev.Location), allDay: ui.NewSignal(ev.AllDay), tried: ui.NewSignal(false),
		start: ui.NewSignal(ev.Start), end: ui.NewSignal(ev.End), names: ui.NewSignalFunc(eventNames(ev.Attendees), nil),
		attendees: ui.NewSignalFunc(ev.Attendees, nil), reminders: ui.NewSignalFunc(ev.Reminders, nil), repeat: ui.NewSignalFunc(ev.Repeat, nil)}
}

// load begins a new draft of ev.
func (dr *eventDraft) load(ev CalendarEvent) {
	ev = eventCopy(ev)
	dr.from = ev
	dr.tried.Set(false)
	dr.title.Set(ev.Title)
	dr.location.Set(ev.Location)
	dr.allDay.Set(ev.AllDay)
	dr.start.Set(ev.Start)
	dr.end.Set(ev.End)
	dr.names.Set(eventNames(ev.Attendees))
	dr.attendees.Set(ev.Attendees)
	dr.reminders.Set(ev.Reminders)
	dr.repeat.Set(ev.Repeat)
}

// event is the draft as it is now.
func (dr *eventDraft) event() CalendarEvent {
	ev := dr.from
	ev.Title, ev.Location, ev.AllDay, ev.Start, ev.End = dr.title.Get(), dr.location.Get(), dr.allDay.Get(), dr.start.Get(), dr.end.Get()
	ev.Attendees, ev.Reminders, ev.Repeat = dr.attendees.Get(), dr.reminders.Get(), dr.repeat.Get()
	return eventCopy(ev)
}

// EventEditor edits a copy of ev; Save checks and writes. The caller makes ev with ui.NewSignalFunc.
func EventEditor(ev *ui.Signal[CalendarEvent], opts EventEditorOptions) ui.Element {
	loc := eventLocation("EventEditor", opts.Location)
	if ev == nil {
		panic("mujica: EventEditor requires non-nil value signal")
	}
	d, dr := core.Density(), newEventDraft(ev.Peek())
	ui.Watch(func() string { return ev.Get().ID }, func(_, _ string) { dr.load(ev.Peek()) })
	label := opts.Label
	if label == "" {
		label = core.Msg("event_editor.label")
	}
	problems := ui.NewMemo(func() eventProblems { return eventEditorProblems(dr.event(), dr.tried.Get()) })
	repeatStart := func() core.Date { return core.DateOf(dr.start.Get().In(loc)) }
	root := ui.Column().Style(s.Gap(d.Unit() * 4)).Role(ui.RoleGroup).Label(label)
	cancel := func() {
		slog.Debug("mujica: event_editor cancel", "id", ev.Peek().ID)
		dr.load(ev.Peek())
		if opts.OnCancel != nil {
			opts.OnCancel()
		}
	}
	save := func() {
		dr.tried.Set(true)
		out := dr.event()
		if eventEditorProblems(out, true) != (eventProblems{}) || RecurrenceProblem(out.Repeat, repeatStart()) != "" {
			slog.Debug("mujica: event_editor invalid", "id", ev.Peek().ID)
			return
		}
		slog.Debug("mujica: event_editor save", "id", ev.Peek().ID)
		if out.AllDay {
			first, last := core.DateOf(out.Start.In(loc)), core.DateOf(out.End.Add(-time.Nanosecond).In(loc))
			out.Start, out.End = eventDayStart(first, loc), eventDayStart(last.AddDays(1), loc)
		}
		if !reflect.DeepEqual(out, ev.Peek()) {
			ev.Set(out)
			root.SetChanged()
		}
		if opts.OnSave != nil {
			opts.OnSave()
		}
	}
	return root.Children(func() {
		title := core.Msg("event_editor.title")
		noTitle := func() string { return problems.Get().title }
		input.FormField(title, input.FormFieldOptions{Required: true, Error: noTitle}, func() ui.Element {
			_, in := input.TextInput(dr.title, input.TextInputOptions{Label: title, Error: noTitle})
			return in
		})
		input.Checkbox(dr.allDay, core.Msg("event_editor.all_day"), input.CheckboxOptions{})
		ui.Row().Style(s.Gap(d.Unit()*3), s.Wrap(true), s.Align(s.Start)).Children(func() {
			dr.when(core.Msg("event_editor.starts"), dr.start, func() string { return problems.Get().starts }, loc, opts)
			dr.when(core.Msg("event_editor.ends"), dr.end, func() string { return problems.Get().ends }, loc, opts)
		})
		where := core.Msg("event_editor.where")
		input.FormField(where, input.FormFieldOptions{}, func() ui.Element {
			_, in := input.TextInput(dr.location, input.TextInputOptions{Label: where})
			return in
		})
		guests, help := core.Msg("event_editor.guests"), core.Msg("event_editor.guests_help")
		input.FormField(guests, input.FormFieldOptions{Description: func() string { return help }}, func() ui.Element {
			tags, in := input.TagsInput(dr.names, input.TagsInputOptions{Label: guests})
			tags.OnChange(func() { dr.attendees.Set(eventAttendees(dr.attendees.Peek(), dr.names.Peek())) })
			return in
		})
		ui.Show(func() bool { return len(dr.attendees.Get()) > 0 }, func() { AttendeeList(dr.attendees, AttendeeListOptions{}) })
		input.FormField(core.Msg("event_editor.reminders"), input.FormFieldOptions{}, func() ui.Element {
			return ReminderPicker(dr.reminders, ReminderPickerOptions{})
		})
		input.FormField(core.Msg("recurrence_editor.repeat"), input.FormFieldOptions{}, func() ui.Element {
			return RecurrenceEditor(dr.repeat, RecurrenceEditorOptions{Start: repeatStart, WeekStart: opts.WeekStart})
		})
		core.DatetimeFooter(func() {
			input.Button(core.Msg("calendar.cancel"), cancel, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
			input.Button(core.Msg("event_editor.save"), save, input.ButtonOptions{})
		})
	})
}

// when edits one end of the event: a day while it lasts all day, else a day and time.
func (dr *eventDraft) when(label string, at *ui.Signal[time.Time], problem func() string, loc *time.Location, opts EventEditorOptions) {
	field := input.FormFieldOptions{Error: problem}
	ui.Show(dr.allDay, func() {
		input.FormField(label, field, func() ui.Element {
			day := ui.NewSignal(core.DateOf(at.Peek().In(loc)))
			ui.Watch(at.Get, func(t, _ time.Time) { day.Set(core.DateOf(t.In(loc))) })
			root, in := DatePicker(day, DatePickerOptions{Label: label, WeekStart: opts.WeekStart})
			root.OnChange(func() { at.Set(eventDayStart(day.Peek(), loc)) })
			return in
		})
	}, func() {
		input.FormField(label, field, func() ui.Element {
			return DateTimePicker(at, DateTimePickerOptions{Location: loc, Hour12: opts.Hour12, MinuteStep: 5, WeekStart: opts.WeekStart, Label: label})
		})
	})
}

// eventProblems are the errors of a draft by field.
type eventProblems struct{ title, starts, ends string }

// eventEditorProblems checks a draft once Save was tried.
func eventEditorProblems(ev CalendarEvent, tried bool) (p eventProblems) {
	if !tried {
		return p
	}
	if strings.TrimSpace(ev.Title) == "" {
		p.title = core.Msg("event_editor.need_title")
	}
	if ev.Start.IsZero() {
		p.starts = core.Msg("event_editor.need_start")
	}
	if !ev.End.After(ev.Start) {
		p.ends = core.Msg("event_editor.end_order")
	}
	return p
}

// eventNames are the names of attendees, each once, as tags are unique.
func eventNames(all []Attendee) []string {
	var names []string
	for _, a := range all {
		if !slices.Contains(names, a.Name) {
			names = append(names, a.Name)
		}
	}
	return names
}

// eventAttendees keeps known attendees and adds new ones, whose ID is the name, numbered if taken.
func eventAttendees(old []Attendee, names []string) []Attendee {
	out := make([]Attendee, 0, len(names))
	for _, name := range names {
		known := len(out)
		for _, a := range old {
			if a.Name == name {
				out = append(out, a)
			}
		}
		if len(out) > known {
			continue
		}
		id := name
		for n := 2; slices.ContainsFunc(slices.Concat(old, out), func(a Attendee) bool { return a.ID == id }); n++ {
			id = name + " " + strconv.Itoa(n)
		}
		out = append(out, Attendee{ID: id, Name: name})
	}
	return out
}

// eventCopy clones an event's slices for a draft.
func eventCopy(ev CalendarEvent) CalendarEvent {
	ev.Attendees = slices.Clone(ev.Attendees)
	ev.Reminders = slices.Clone(ev.Reminders)
	ev.Repeat.Weekdays = slices.Clone(ev.Repeat.Weekdays)
	return ev
}
