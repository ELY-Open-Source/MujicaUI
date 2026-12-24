package project

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

type pomodoroProbe struct {
	s        *ui.Signal[PomodoroState]
	clock    *ui.Signal[time.Time]
	now      time.Time
	opts     PomodoroTimerOptions
	disabled bool
	finished []PomodoroPhase
	changes  int
}

func (p *pomodoroProbe) tester() *ui.Tester {
	p.now = time.Date(2026, time.October, 5, 9, 0, 0, 0, time.UTC)
	p.s, p.clock = ui.NewSignal(PomodoroState{}), ui.NewSignal(p.now)
	return ui.NewTester(func() {
		core.Use(nil, func() {
			o := p.opts
			o.Now = p.clock.Get
			o.OnFinish = func(ph PomodoroPhase) { p.finished = append(p.finished, ph) }
			PomodoroTimer(p.s, o).Disabled(p.disabled).OnChange(func() { p.changes++ })
		})
	}, 400, 400)
}

// pass moves the fixed clock.
func (p *pomodoroProbe) pass(d time.Duration) {
	p.now = p.now.Add(d)
	p.clock.Set(p.now)
}

func TestPomodoroTimerCycle(t *testing.T) {
	p := &pomodoroProbe{opts: PomodoroTimerOptions{Focus: 2 * time.Second, Break: time.Second, LongBreak: 3 * time.Second, LongEvery: 2}}
	tt := p.tester()
	if !tt.HasText("Focus, 2 s left") {
		t.Fatalf("start %v", tt.Texts())
	}
	_ = tt.Click("Start")
	p.pass(900 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("Focus, 2 s left") {
		t.Fatal("seconds round up")
	}
	_ = tt.Click("Pause")
	p.pass(time.Hour)
	tt.Frame()
	if !tt.HasText("Focus, 2 s left") || p.s.Peek().Running() {
		t.Fatal("pause should hold the clock")
	}
	_ = tt.Click("Start")
	p.pass(1100 * time.Millisecond)
	tt.Frame()
	if len(p.finished) != 1 || p.finished[0] != PomodoroFocus || p.s.Peek().Phase() != PomodoroBreak || p.s.Peek().Running() || p.s.Peek().Sessions() != 1 {
		t.Fatalf("focus end: %v %v", p.finished, p.s.Peek().Phase())
	}
	if a := tt.Announcements(); len(a) == 0 || a[len(a)-1] != "Focus finished." {
		t.Fatalf("announce %q", a)
	}
	_ = tt.Click("Skip")
	_ = tt.Click("Skip")
	if p.s.Peek().Phase() != PomodoroLongBreak || p.s.Peek().Sessions() != 2 {
		t.Fatalf("second focus should earn a long break: %v", p.s.Peek().Phase())
	}
	_ = tt.Click("Reset")
	if p.s.Peek().Phase() != PomodoroFocus || p.s.Peek().Sessions() != 0 || p.changes != 6 {
		t.Fatalf("reset %v (%d)", p.s.Peek().Phase(), p.changes)
	}
}

func TestPomodoroTimerKeyboardDisabledInvalid(t *testing.T) {
	p := &pomodoroProbe{disabled: true}
	tt := p.tester()
	_ = tt.Click("Start")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if p.s.Peek().Running() || p.changes != 0 || !tt.HasText("Focus, 25 min left") {
		t.Fatal("disabled timer started")
	}
	q := &pomodoroProbe{}
	tt = q.tester()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !q.s.Peek().Running() {
		t.Fatal("Enter should start")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	bad := &pomodoroProbe{opts: PomodoroTimerOptions{Focus: 1500 * time.Millisecond}}
	bad.tester()
}

func TestPomodoroTimerSnapshot(t *testing.T) {
	now := time.Date(2026, time.October, 5, 9, 0, 0, 0, time.UTC)
	state := ui.NewSignal(PomodoroState{spent: 10 * time.Minute})
	snapshot(t, "pomodoro_timer", 360, 300, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { PomodoroTimer(state, PomodoroTimerOptions{Now: func() time.Time { return now }}) })
	})
}

func TestPomodoroTimerIdleAndHidden(t *testing.T) {
	s, shown := ui.NewSignal(PomodoroState{}), ui.NewSignal(true)
	tt := ui.NewTester(func() {
		core.Use(nil, func() {
			ui.Show(shown, func() { PomodoroTimer(s, PomodoroTimerOptions{}) })
		})
	}, 400, 400)
	if tt.Timers() != 0 || tt.Animating() {
		t.Fatalf("idle timer holds %d timers", tt.Timers())
	}
	if err := tt.Click("Start"); err != nil {
		t.Fatal(err)
	}
	shown.Set(false)
	tt.Frame()
	tt.Advance(1100 * time.Millisecond)
	if tt.Timers() != 0 || !s.Peek().Running() {
		t.Fatalf("hidden timer: timers %d, running %v", tt.Timers(), s.Peek().Running())
	}
	shown.Set(true)
	tt.Frame()
	if !tt.HasText("Pause") {
		t.Fatal("visible timer did not retain its clock")
	}
}
