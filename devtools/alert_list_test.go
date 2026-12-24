package devtools

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func alertSample() []AlertItem {
	probe := ui.NewTester(func() {}, 1, 1)
	now := probe.Now() // the Tester clock's start
	probe.Close()
	return []AlertItem{
		{ID: "a", Title: "Disk 92% full", Level: AlertCritical, Source: "db-1", At: now.Add(-5 * time.Minute)},
		{ID: "b", Title: "Latency above 500 ms", Level: AlertWarning, Source: "api", At: now.Add(-time.Hour), Acked: true},
		{ID: "c", Title: "Deploy finished", Level: AlertInfo, Source: "ci", Silence: now.Add(time.Hour)},
	}
}

type alertAct struct{ Ack, Silence string }

func alertTester(t *testing.T, alerts []AlertItem, off bool, got *[]alertAct) *ui.Tester {
	opts := AlertListOptions{OnAck: func(id string) { *got = append(*got, alertAct{Ack: id}) },
		OnSilence: func(id string) { *got = append(*got, alertAct{Silence: id}) }}
	return devtoolsTester(t, func() { AlertList(alerts, opts).Disabled(off) }, 640, 400)
}

func TestAlertListLevelsAndActions(t *testing.T) {
	var got []alertAct
	tt := alertTester(t, alertSample(), false, &got)
	for _, s := range []string{"Critical", "Warning", "Info", "db-1 · 5 m 00 s ago", "Acknowledged"} {
		if !tt.HasText(s) {
			t.Fatalf("missing %q in %q", s, tt.Texts())
		}
	}
	_ = tt.Click("Acknowledge")
	silences, _ := tt.Find("Silence 1 h")
	tt.ClickAt(ui.Point{X: silences.X + 4, Y: silences.Y + 4})
	if len(got) != 2 || got[0].Ack != "a" || got[1].Silence != "a" {
		t.Fatalf("actions %+v", got)
	}
	tt = alertTester(t, alertSample(), false, &got)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if len(got) != 3 || got[2].Ack != "a" {
		t.Fatalf("keyboard ack: %+v", got)
	}
}

func TestAlertListDisabledEmptyMany(t *testing.T) {
	var got []alertAct
	tt := alertTester(t, alertSample(), true, &got)
	_ = tt.Click("Acknowledge")
	_ = tt.Click("Silence 1 h")
	if len(got) != 0 {
		t.Fatalf("disabled list acted: %+v", got)
	}
	tt = alertTester(t, nil, false, &got)
	if !tt.HasText("No alerts") {
		t.Fatal("empty text missing")
	}
	many := make([]AlertItem, 100000)
	for i := range many {
		many[i] = AlertItem{ID: fmt.Sprint(i), Title: fmt.Sprintf("alert %d", i)}
	}
	tt = alertTester(t, many, false, &got)
	if n := len(tt.Texts()); n > 300 {
		t.Fatalf("%d texts for 100000 alerts", n)
	}
}

func TestAlertListSnapshot(t *testing.T) {
	snapshot(t, "alert_list", 640, 260, func() {
		alerts := alertSample()
		for i := range alerts {
			alerts[i].At = time.Time{}
		}
		alerts[2].Silence = time.Time{}
		ui.Column().Style(s.Padding(16)).Children(func() { AlertList(alerts, AlertListOptions{}) })
	})
}

func TestAlertListRejectsDuplicateIDs(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("duplicate alerts accepted")
		}
	}()
	var got []alertAct
	alertTester(t, []AlertItem{{ID: "a", Title: "One"}, {ID: "a", Title: "Two"}}, false, &got)
}
