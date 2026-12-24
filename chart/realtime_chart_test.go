package chart

import (
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

var rtStart = time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)

func TestRealtimeBufferTrims(t *testing.T) {
	b := NewRealtimeBuffer(100, "a")
	for i := range 100_000 {
		b.Append(rtStart.Add(time.Duration(i)*time.Second), float64(i))
	}
	if b.Len() != 100 || len(b.times) >= 200 || b.vals[0][len(b.vals[0])-1] != 99_999 {
		t.Fatalf("kept %d samples, %d stored", b.Len(), len(b.times))
	}
	defer func() {
		if recover() == nil {
			t.Fatal("no panic for a sample back in time")
		}
	}()
	b.Append(rtStart, 1)
}

func TestRealtimeChartWindowAndPause(t *testing.T) {
	buf := NewRealtimeBuffer(1000, "Bell", "Organ")
	st := ui.NewSignal(RealtimeChartState{})
	values := 0
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return RealtimeChart(st, buf, RealtimeChartOptions{Frame: ChartFrame{Label: "Sound", OnPoint: on}, Window: 10 * time.Second}).
			OnChange(func() { values++ })
	}}
	tt := ui.NewTester(h.view, 520, 440)
	if !tt.HasText("No data") {
		t.Fatalf("empty buffer: %q", tt.Texts())
	}
	for i := range 30 {
		buf.Append(rtStart.Add(time.Duration(i)*time.Second), float64(i), float64(2*i))
	}
	tt.Frame()
	tabTo(t, tt, "Sound")
	tt.Key(0, ui.KeyHome)
	if got := chartReadout(tt); got != "2026-10-05 09:00:19 · Bell 19 · Organ 38" {
		t.Fatalf("window start %q", got)
	}
	if err := tt.Click("Pause"); err != nil || !st.Peek().Paused || values != 1 {
		t.Fatalf("pause: %v %v %d", err, st.Peek().Paused, values)
	}
	for i := 30; i < 40; i++ {
		buf.Append(rtStart.Add(time.Duration(i)*time.Second), float64(i), 0)
	}
	tt.Frame()
	tabTo(t, tt, "Sound")
	tt.Key(0, ui.KeyEnd)
	if got := chartReadout(tt); !strings.HasPrefix(got, "2026-10-05 09:00:29 ·") {
		t.Fatalf("paused view moved: %q", got)
	}
	_ = tt.Click("Resume")
	tabTo(t, tt, "Sound")
	tt.Key(0, ui.KeyEnd)
	if got := chartReadout(tt); !strings.HasPrefix(got, "2026-10-05 09:00:39 ·") || st.Peek().Paused {
		t.Fatalf("resumed view %q", got)
	}
}

func TestRealtimeChartFollowsState(t *testing.T) {
	buf := NewRealtimeBuffer(100, "Bell")
	st := ui.NewSignal(RealtimeChartState{})
	changes := 0
	tt := snaptest.Open(t, 520, 440, core.Settings{}, ui.TesterOptions{}, func() {
		RealtimeChart(st, buf, RealtimeChartOptions{Frame: ChartFrame{Label: "Sound"}, Window: 10 * time.Second}).OnChange(func() { changes++ })
	})
	st.Set(RealtimeChartState{Paused: true})
	tt.Frame()
	if !tt.HasText("Resume") || changes != 0 {
		t.Fatalf("texts %q changes %d", tt.Texts(), changes)
	}
}

func TestRealtimeChartSnapshot(t *testing.T) {
	buf := NewRealtimeBuffer(200, "Bell", "Organ")
	for i := range 60 {
		x := float64(i)
		buf.Append(rtStart.Add(time.Duration(i)*time.Second), 5+3*math.Sin(x/5), 4+2*math.Sin(x/3+1))
	}
	st := ui.NewSignal(RealtimeChartState{})
	snapshot(t, "realtime_chart", 520, 380, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			RealtimeChart(st, buf, RealtimeChartOptions{Frame: ChartFrame{Label: "Sound"}, Window: 30 * time.Second})
		})
	})
}
