package feedback

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

type toastLog struct{ acted, closed []string }

// toastTester shows a Toaster and a button that shows the messages next returns.
func toastTester(t *testing.T, next func() []ToastMessage, log *toastLog) *ui.Tester {
	return motionFrames(t, func() {
		ui.Button("Notify").OnClick(func() {
			for _, m := range next() {
				ShowToast(m)
			}
		})
		Toaster(ToasterOptions{
			OnAction: func(id string) { log.acted = append(log.acted, id) },
			OnClose:  func(id string) { log.closed = append(log.closed, id) },
		})
	}, 600, 400)
}

func fixedToasts(m ...ToastMessage) func() []ToastMessage { return func() []ToastMessage { return m } }

func notify(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if err := tt.Click("Notify"); err != nil {
		t.Fatal(err)
	}
	tt.MoveTo(ui.Point{})
	tt.Frame()
}

// toastsShown returns which of names are on screen.
func toastsShown(tt *ui.Tester, names ...string) []string {
	var out []string
	for _, n := range names {
		if tt.HasText(n) {
			out = append(out, n)
		}
	}
	return out
}

func TestToastQueueLimitsVisible(t *testing.T) {
	var msgs []ToastMessage
	for _, id := range []string{"a", "b", "c", "d", "e"} {
		msgs = append(msgs, ToastMessage{ID: id, Message: "toast " + id})
	}
	all := []string{"toast a", "toast b", "toast c", "toast d", "toast e"}
	tt := toastTester(t, fixedToasts(msgs...), &toastLog{})
	notify(t, tt)
	if got := toastsShown(tt, all...); !slices.Equal(got, all[:3]) {
		t.Fatalf("visible %v", got)
	}
	// d starts its 5 s only when it shows.
	tt.Advance(ToastDuration)
	tt.Frame()
	if got := toastsShown(tt, all...); !slices.Equal(got, all[3:]) {
		t.Fatalf("after expiry visible %v", got)
	}
	tt.Advance(ToastDuration - 100*time.Millisecond)
	if got := toastsShown(tt, all...); !slices.Equal(got, all[3:]) {
		t.Fatalf("expired early: %v", got)
	}
	tt.Advance(200 * time.Millisecond)
	if got := toastsShown(tt, all...); len(got) != 0 {
		t.Fatalf("left %v", got)
	}
}

func TestToastQueueDedupesByID(t *testing.T) {
	batch := []ToastMessage{{ID: "sync", Message: "Syncing 1 file"}, {Message: "Saved"}}
	tt := toastTester(t, func() []ToastMessage { return batch }, &toastLog{})
	notify(t, tt)
	tt.Advance(4 * time.Second)
	batch = []ToastMessage{{ID: "sync", Message: "Syncing 2 files"}, {Message: "Saved"}}
	notify(t, tt)
	if !tt.HasText("Syncing 2 files") || tt.HasText("Syncing 1 file") || motionCount(tt, "Saved") != 1 || motionCount(tt, "Syncing 2 files") != 1 {
		t.Fatalf("items %q", tt.Texts())
	}
	// The replaced toast restarted its time.
	tt.Advance(2 * time.Second)
	if !tt.HasText("Syncing 2 files") || !tt.HasText("Saved") {
		t.Fatalf("replacement kept the old time: %q", tt.Texts())
	}
}

func TestToastQueueErrorsStayAndPauseHolds(t *testing.T) {
	tt := toastTester(t, fixedToasts(
		ToastMessage{ID: "e", Severity: core.SeverityError, Message: "Failed"},
		ToastMessage{ID: "w", Severity: core.SeverityWarning, Message: "Slow", Action: "Details"}), &toastLog{})
	notify(t, tt)
	tt.Advance(4 * time.Second)
	r, _ := tt.Find("Slow")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
	tt.Advance(time.Hour)
	if !tt.HasText("Failed") || !tt.HasText("Slow") {
		t.Fatalf("visible %q", tt.Texts())
	}
	if n := tt.Timers(); n != 0 {
		t.Fatalf("paused toast still counts down: %d timers", n)
	}
	tt.MoveTo(ui.Point{})
	tt.Frame()
	if next, ok := tt.NextTimer(); !ok || next > time.Second || next < 900*time.Millisecond {
		t.Fatalf("resumed toast left %v %v, want 1s", next, ok)
	}
	tt.Advance(time.Second)
	tt.Advance(time.Second)
	if !tt.HasText("Failed") || tt.HasText("Slow") {
		t.Fatalf("visible %q", tt.Texts())
	}
}

func TestToastQueuePanics(t *testing.T) {
	for _, m := range []ToastMessage{{}, {Message: "x", Duration: -1}, {Message: "x", Severity: 9}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%+v: no panic", m)
				}
			}()
			var q toastQueue
			q.push(m)
		}()
	}
}

func TestToastActionAndClose(t *testing.T) {
	log := &toastLog{}
	tt := toastTester(t, fixedToasts(ToastMessage{ID: "del", Message: "Note deleted", Action: "Undo"}), log)
	if err := tt.Click("Notify"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Note deleted") {
		t.Fatal("toast not shown")
	}
	if err := tt.Click("Undo"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !slices.Equal(log.acted, []string{"del"}) || len(log.closed) != 0 || tt.HasText("Note deleted") {
		t.Fatalf("after undo %+v, still shown %v", log, tt.HasText("Note deleted"))
	}
	*log = toastLog{}
	_ = tt.Click("Notify")
	if err := tt.Click("Dismiss notification"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !slices.Equal(log.closed, []string{"del"}) || len(log.acted) != 0 || tt.HasText("Note deleted") {
		t.Fatalf("after close %+v", log)
	}
}

func TestToastKeepsFocusAndEscapeCloses(t *testing.T) {
	log := &toastLog{}
	tt := toastTester(t, fixedToasts(ToastMessage{ID: "s", Message: "Saved"}), log)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("Saved") || !tt.Focused("Notify") {
		t.Fatalf("shown %v, focus kept %v", tt.HasText("Saved"), tt.Focused("Notify"))
	}
	if a := tt.Announcements(); !slices.Contains(a, "Saved") {
		t.Fatalf("announcements %q", a)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Dismiss notification") {
		t.Fatal("Tab does not reach the toast")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if !slices.Equal(log.closed, []string{"s"}) || tt.HasText("Saved") {
		t.Fatalf("Escape: %+v", log)
	}
}

func TestToastExpiresAndHoverPauses(t *testing.T) {
	const life = 500 * time.Millisecond
	tt := toastTester(t, fixedToasts(ToastMessage{Message: "Copied", Duration: life}), &toastLog{})
	_ = tt.Click("Notify")
	if _, ok := tt.NextTimer(); !ok {
		t.Fatal("no wake-up scheduled for a running toast")
	}
	r, _ := tt.Find("Copied")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
	if n := tt.Timers(); n != 0 {
		t.Fatalf("hovered toast still schedules its expiry: %d", n)
	}
	tt.Advance(2 * life)
	if !tt.HasText("Copied") {
		t.Fatal("hovered toast expired")
	}
	tt.MoveTo(ui.Point{X: 5, Y: 395})
	tt.Frame()
	wake, ok := tt.NextTimer()
	// The frame that ends the hover must schedule the expiry itself.
	if !ok || wake > life {
		t.Fatalf("release scheduled wake %v %v", wake, ok)
	}
	tt.Advance(wake + 5*time.Millisecond)
	tt.Advance(time.Second)
	if tt.HasText("Copied") {
		t.Fatal("toast stayed after its wake-up")
	}
}

// The close button is as tall as a control, which sets the card's height.
func TestToastCloseIsControlHigh(t *testing.T) {
	tt := toastTester(t, fixedToasts(ToastMessage{Message: "Saved"}), &toastLog{})
	notify(t, tt)
	tt.Advance(time.Second)
	r, ok := tt.Find("Dismiss notification")
	want := core.Settings{}.Density.ControlHeight()
	if !ok || r.H != want || r.W != theme.MinHitSize {
		t.Fatalf("close button %v, want %v by %v", r, theme.MinHitSize, want)
	}
}

func TestToastSnapshot(t *testing.T) {
	var queued map[*ui.Context]bool
	snapshot(t, "toast", 480, 300, func() {
		Toaster(ToasterOptions{})
		// ShowToast needs the Toaster above and runs outside the body, once for each window.
		if c := ui.Current(); !queued[c] {
			queued = map[*ui.Context]bool{c: true}
			c.Post(func() {
				ShowToast(ToastMessage{ID: "1", Message: "Settings saved", Severity: core.SeveritySuccess})
				ShowToast(ToastMessage{ID: "2", Message: "Note moved to trash", Action: "Undo"})
				ShowToast(ToastMessage{ID: "3", Message: "Upload failed: network lost", Severity: core.SeverityError})
				ShowToast(ToastMessage{ID: "4", Message: "Queued and not shown"})
			})
		}
	})
}
