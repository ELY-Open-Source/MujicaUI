package files

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

var liveNow = time.Date(2026, 10, 5, 12, 0, 0, 0, time.UTC)

type liveProbe struct {
	status  *ui.Signal[LiveStatus]
	err     *ui.Signal[string]
	retried int
}

func newLiveProbe(status LiveStatus) *liveProbe {
	return &liveProbe{status: ui.NewSignal(status), err: ui.NewSignal("")}
}

func (p *liveProbe) view() {
	at := func(v time.Time) func() time.Time { return func() time.Time { return v } }
	ui.Column().Style(s.Padding(12)).Children(func() {
		LiveIndicator(p.status.Get, LiveIndicatorOptions{LastSynced: at(liveNow.Add(-3 * time.Minute)), Now: at(liveNow), Error: p.err.Get,
			OnRetry: func() { p.retried++ }})
	})
}

func TestLiveIndicatorStates(t *testing.T) {
	p := newLiveProbe(LiveSynced)
	tt := show(t, 500, 120, p.view)
	if !tt.HasText("All changes saved") || !tt.HasText("3 min ago") || tt.HasText("Retry") {
		t.Fatalf("synced: %q", tt.Texts())
	}
	if ann := newOfflineAnnouncements(t); len(ann) != 0 {
		t.Fatalf("announced at the first view: %q", ann)
	}
	p.status.Set(LiveOffline)
	tt.Frame()
	if !tt.HasText("Offline, changes kept on this device") {
		t.Fatalf("offline: %q", tt.Texts())
	}
	ann := tt.Announcements()
	if len(ann) == 0 || ann[len(ann)-1] != "Offline, changes kept on this device" {
		t.Fatalf("not announced: %q", ann)
	}
	if err := tt.Click("Retry"); err != nil {
		t.Fatal(err)
	}
	p.status.Set(LiveError)
	p.err.Set("server refused")
	tt.Frame()
	if !tt.HasText("Sync failed: server refused") {
		t.Fatalf("error: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if p.retried != 2 {
		t.Fatalf("retried %d", p.retried)
	}
	p.status.Set(LiveSyncing)
	tt.Frame()
	if !tt.HasText("Saving…") || tt.HasText("Retry") {
		t.Fatalf("syncing: %q", tt.Texts())
	}
}

func TestLiveAgo(t *testing.T) {
	var got []string
	show(t, 10, 10, func() {
		w := liveWords()
		got = []string{w.ago(10 * time.Second), w.ago(5 * time.Hour), w.ago(50 * time.Hour)}
	})
	if got[0] != "just now" || got[1] != "5 h ago" || got[2] != "2 days ago" {
		t.Fatalf("ago %q", got)
	}
}

func TestLiveIndicatorInvalid(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("bad status did not panic")
		}
	}()
	ui.NewTester(func() { core.Use(nil, newLiveProbe(9).view) }, 400, 100)
}

func TestLiveIndicatorSnapshot(t *testing.T) {
	snapshot(t, "live_indicator", 520, 150, func() {
		last := func() time.Time { return liveNow.Add(-3 * time.Minute) }
		ui.Column().Style(s.Gap(4)).Children(func() {
			LiveIndicator(func() LiveStatus { return LiveSynced }, LiveIndicatorOptions{LastSynced: last, Now: func() time.Time { return liveNow }})
			LiveIndicator(func() LiveStatus { return LiveOffline }, LiveIndicatorOptions{})
		})
	})
}

// newOfflineAnnouncements is what a view that starts offline announces.
func newOfflineAnnouncements(t *testing.T) []string {
	return show(t, 500, 120, newLiveProbe(LiveOffline).view).Announcements()
}
