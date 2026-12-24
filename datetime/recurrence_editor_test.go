package datetime

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// recurrences makes the signal of a caller.
func recurrences(r Recurrence) *ui.Signal[Recurrence] { return ui.NewSignalFunc(r, nil) }

type recurrenceProbe struct {
	rule     *ui.Signal[Recurrence]
	changes  int
	problem  string
	summary  string
	disabled bool
}

func (p *recurrenceProbe) tester(t *testing.T) *ui.Tester {
	t.Helper()
	return pickerOpen(t, 720, 520, func() {
		RecurrenceEditor(p.rule, RecurrenceEditorOptions{Start: func() core.Date { return oct(5) }}).
			Disabled(p.disabled).OnChange(func() { p.changes++ })
		ui.Effect(func() {
			p.problem, p.summary = RecurrenceProblem(p.rule.Get(), oct(5)), RecurrenceSummary(p.rule.Get())
		})
	})
}

func recurrencePick(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click("Repeat"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}

func TestRecurrenceEditorPresets(t *testing.T) {
	p := &recurrenceProbe{rule: recurrences(Recurrence{})}
	tt := p.tester(t)
	recurrencePick(t, tt, "Weekly")
	if p.rule.Peek().Unit != RepeatWeekly || p.rule.Peek().Interval != 1 || !slices.Equal(p.rule.Peek().Weekdays, []time.Weekday{time.Monday}) || p.changes != 1 {
		t.Fatalf("weekly preset %+v", p.rule.Peek())
	}
	_ = tt.Click("Wednesday")
	if p.summary != "Weekly on Monday, Wednesday" {
		t.Fatalf("summary %q", p.summary)
	}
	for _, c := range []struct {
		label string
		unit  RepeatUnit
	}{{"Daily", RepeatDaily}, {"Monthly", RepeatMonthly}, {"Yearly", RepeatYearly}} {
		recurrencePick(t, tt, c.label)
		if p.rule.Peek().Unit != c.unit || p.rule.Peek().Interval != 1 {
			t.Fatalf("%s gave %+v", c.label, p.rule.Peek())
		}
	}
	recurrencePick(t, tt, "Does not repeat")
	if p.rule.Peek().Unit != RepeatNone || p.summary != "Does not repeat" {
		t.Fatalf("none gave %+v", p.rule.Peek())
	}
}

func TestRecurrenceEditorCustomAndEnds(t *testing.T) {
	p := &recurrenceProbe{rule: recurrences(Recurrence{Unit: RepeatDaily, Interval: 1})}
	tt := p.tester(t)
	recurrencePick(t, tt, "Custom")
	if p.rule.Peek().Interval != 2 || !tt.HasText("Every") {
		t.Fatalf("custom %+v", p.rule.Peek())
	}
	_ = tt.Click("Interval")
	tt.Key(0, ui.KeyUp)
	_ = tt.Click("After")
	if p.rule.Peek().Interval != 3 || p.rule.Peek().End != RepeatCount || p.rule.Peek().Count != 10 || p.summary != "Every 3 days, 10 times" {
		t.Fatalf("custom count %+v %q", p.rule.Peek(), p.summary)
	}
	_ = tt.Click("On date")
	if p.rule.Peek().End != RepeatUntil || p.rule.Peek().Until != (core.Date{Year: 2026, Month: time.November, Day: 5}) || p.problem != "" {
		t.Fatalf("until %+v %q", p.rule.Peek(), p.problem)
	}
}

func TestRecurrenceEditorProblems(t *testing.T) {
	p := &recurrenceProbe{rule: recurrences(Recurrence{Unit: RepeatWeekly, Interval: 1, Weekdays: []time.Weekday{time.Monday}})}
	tt := p.tester(t)
	_ = tt.Click("Monday")
	if len(p.rule.Peek().Weekdays) != 0 || p.problem != "Choose at least one day." || !tt.HasText("Choose at least one day.") {
		t.Fatalf("no-day problem %+v %q", p.rule.Peek(), p.problem)
	}
	p.rule.Set(Recurrence{Unit: RepeatDaily, Interval: 1, End: RepeatUntil, Until: core.Date{Year: 2026, Month: time.September, Day: 1}})
	tt.Frame()
	if p.problem != "The end date must not precede the start." {
		t.Fatalf("until problem %q", p.problem)
	}
	for _, bad := range []Recurrence{{Unit: 9}, {Unit: RepeatDaily}, {Interval: -1}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%+v: expected panic", bad)
				}
			}()
			q := &recurrenceProbe{rule: recurrences(bad)}
			q.tester(t)
		}()
	}
}

func TestRecurrenceEditorDisabled(t *testing.T) {
	p := &recurrenceProbe{rule: recurrences(Recurrence{Unit: RepeatWeekly, Interval: 1, Weekdays: []time.Weekday{time.Monday}}), disabled: true}
	tt := p.tester(t)
	_ = tt.Click("Repeat")
	_ = tt.Click("Daily")
	_ = tt.Click("Friday")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if p.rule.Peek().Unit != RepeatWeekly || len(p.rule.Peek().Weekdays) != 1 || p.changes != 0 {
		t.Fatalf("disabled editor changed: %+v", p.rule.Peek())
	}
}

func TestRecurrenceEditorSnapshot(t *testing.T) {
	r := recurrences(Recurrence{Unit: RepeatWeekly, Interval: 2, Weekdays: []time.Weekday{time.Monday, time.Thursday}, End: RepeatCount, Count: 8})
	snapshot(t, "recurrence_editor", 640, 280, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { RecurrenceEditor(r, RecurrenceEditorOptions{Start: func() core.Date { return oct(5) }}) })
	})
}
