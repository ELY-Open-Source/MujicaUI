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

// removableToaster shows a Toaster only while the returned signal is true.
func removableToaster(t *testing.T, log *toastLog, msgs ...ToastMessage) (*ui.Tester, *ui.Signal[bool]) {
	show := ui.NewSignal(true)
	tt := motionFrames(t, func() {
		ui.Button("Notify").OnClick(func() {
			for _, m := range msgs {
				ShowToast(m)
			}
		})
		ui.Show(show.Get, func() {
			Toaster(ToasterOptions{
				OnAction: func(id string) { log.acted = append(log.acted, id) },
				OnClose:  func(id string) { log.closed = append(log.closed, id) },
			})
		})
	}, 600, 400)
	return tt, show
}

func setShown(tt *ui.Tester, show *ui.Signal[bool], v bool) {
	show.Set(v)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
}

func TestToastReturnsWithToaster(t *testing.T) {
	ran := 0
	for name, c := range map[string]struct {
		use           func(tt *ui.Tester)
		acted, closed []string
	}{
		"close":  {use: func(tt *ui.Tester) { _ = tt.Click("Dismiss notification") }, closed: []string{"e"}},
		"action": {use: func(tt *ui.Tester) { _ = tt.Click("Retry") }, acted: []string{"e"}},
		"escape": {use: func(tt *ui.Tester) {
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEscape)
		}, closed: []string{"e"}},
	} {
		t.Run(name, func(t *testing.T) {
			ran++
			log := &toastLog{}
			tt, show := removableToaster(t, log, ToastMessage{ID: "e", Severity: core.SeverityError, Message: "Failed", Action: "Retry"})
			notify(t, tt)
			before := motionCount(tt, "Failed")
			setShown(tt, show, false)
			if tt.HasText("Failed") {
				t.Fatalf("toast without a Toaster: %q", tt.Texts())
			}
			setShown(tt, show, true)
			if before == 0 || motionCount(tt, "Failed") != before {
				t.Fatalf("toast did not return: %q", tt.Texts())
			}
			c.use(tt)
			tt.Advance(time.Second)
			if tt.HasText("Failed") || !slices.Equal(log.acted, c.acted) || !slices.Equal(log.closed, c.closed) {
				t.Fatalf("still shown %v, %+v", tt.HasText("Failed"), log)
			}
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

// As at the window root in v0.8.3, time runs on without a Toaster.
func TestToastTimeRunsWithoutToaster(t *testing.T) {
	tt, show := removableToaster(t, &toastLog{},
		ToastMessage{Message: "Short", Duration: 2 * time.Second},
		ToastMessage{Message: "Long", Duration: 10 * time.Second})
	notify(t, tt)
	setShown(tt, show, false)
	tt.Advance(3 * time.Second)
	setShown(tt, show, true)
	if tt.HasText("Short") || !tt.HasText("Long") {
		t.Fatalf("on return: %q", tt.Texts())
	}
	// About five of the ten seconds have passed.
	tt.Advance(4 * time.Second)
	if !tt.HasText("Long") {
		t.Fatal("expired early")
	}
	tt.Advance(2 * time.Second)
	if tt.HasText("Long") {
		t.Fatal("time did not run on")
	}
}

func TestToastLeavesMyGoToastsWorking(t *testing.T) {
	undone := 0
	log := &toastLog{}
	tt := motionFrames(t, func() {
		c := ui.Current()
		ui.Button("Delete").OnClick(func() { c.ToastAction("Deleted", "Undo", func() { undone++ }) })
		ui.Button("Save").OnClick(func() { c.Toast("Saved") })
		Toaster(ToasterOptions{
			OnAction: func(id string) { log.acted = append(log.acted, id) },
			OnClose:  func(id string) { log.closed = append(log.closed, id) },
		})
	}, 600, 400)
	click(t, tt, "Delete")
	click(t, tt, "Undo")
	tt.Advance(time.Second)
	if undone != 1 || tt.HasText("Deleted") {
		t.Fatalf("action ran %d, shown %v", undone, tt.HasText("Deleted"))
	}
	click(t, tt, "Save")
	click(t, tt, "Dismiss notification")
	tt.Advance(time.Second)
	if tt.HasText("Saved") {
		t.Fatal("close left MyGo's toast")
	}
	click(t, tt, "Save")
	tt.MoveTo(ui.Point{})
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Dismiss notification") {
		t.Fatal("Tab does not reach the toast")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if tt.HasText("Saved") || len(log.acted)+len(log.closed) != 0 {
		t.Fatalf("escape: shown %v, %+v", tt.HasText("Saved"), log)
	}
}

func TestToastReportsToMountedToaster(t *testing.T) {
	page := ui.NewSignal(true)
	var root, paged []string
	tt := motionFrames(t, func() {
		ui.Button("Notify").OnClick(func() { ShowToast(ToastMessage{Message: "Copied", Action: "Undo"}) })
		Toaster(ToasterOptions{OnClose: func(id string) { root = append(root, "close "+id) }})
		ui.Show(page.Get, func() {
			Toaster(ToasterOptions{
				OnAction: func(id string) { paged = append(paged, "action "+id) },
				OnClose:  func(id string) { paged = append(paged, "close "+id) },
			})
		})
	}, 600, 400)
	notify(t, tt)
	click(t, tt, "Dismiss notification")
	page.Set(false)
	tt.Frame()
	notify(t, tt)
	click(t, tt, "Dismiss notification")
	notify(t, tt)
	click(t, tt, "Undo")
	if !slices.Equal(paged, []string{"close Copied"}) || !slices.Equal(root, []string{"close Copied"}) {
		t.Fatalf("page heard %v, root heard %v", paged, root)
	}
}

func TestToastWidthFollowsWindow(t *testing.T) {
	tt := toastTester(t, fixedToasts(ToastMessage{Message: "Saved"}), &toastLog{})
	notify(t, tt)
	tt.Advance(time.Second)
	span := func() float32 {
		text, _ := tt.Find("Saved")
		x, _ := tt.Find("Dismiss notification")
		return x.X + x.W - text.X
	}
	wide := span()
	u := core.Settings{}.Density.Unit()
	for _, c := range []struct{ window, width float32 }{{300, 300 - u*8}, {600, 360}} {
		tt.Resize(c.window, 400)
		tt.Advance(time.Second)
		if got, want := span(), wide-360+c.width; got != want {
			t.Fatalf("window %v: span %v, want %v", c.window, got, want)
		}
	}
}

// core.Use makes the view anew on a density switch.
func TestToastNeedsMountedToaster(t *testing.T) {
	show := ui.NewSignal(true)
	tt := motionFrames(t, func() {
		ui.Button("Notify").OnClick(func() {
			defer func() {
				if recover() == nil {
					t.Error("ShowToast without a Toaster: no panic")
				}
			}()
			ShowToast(ToastMessage{Message: "Second"})
		})
		ui.Show(show.Get, func() { Toaster(ToasterOptions{}) })
		ui.Button("First").OnClick(func() {
			ShowToast(ToastMessage{Message: "Stays", Severity: core.SeverityError})
		})
	}, 600, 400)
	click(t, tt, "First")
	setShown(tt, show, false)
	click(t, tt, "Notify")
}

func TestToastSurvivesRemake(t *testing.T) {
	density := ui.NewSignal(theme.Default)
	log := &toastLog{}
	tt := ui.NewTester(func() {
		core.Use(func() core.Settings { return core.Settings{Density: density.Get()} }, func() {
			ui.Button("Notify").OnClick(func() { ShowToast(ToastMessage{ID: "s", Message: "Saved"}) })
			Toaster(ToasterOptions{OnClose: func(id string) { log.closed = append(log.closed, id) }})
		})
	}, 600, 400)
	notify(t, tt)
	density.Set(theme.Compact)
	tt.Frame()
	tt.Advance(time.Second)
	if a := tt.Announcements(); len(a) != 1 {
		t.Fatalf("announced %q", a)
	}
	click(t, tt, "Dismiss notification")
	tt.Advance(time.Second)
	if tt.HasText("Saved") || !slices.Equal(log.closed, []string{"s"}) {
		t.Fatalf("shown %v, %+v", tt.HasText("Saved"), log)
	}
}
