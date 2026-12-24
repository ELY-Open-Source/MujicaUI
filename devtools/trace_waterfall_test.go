package devtools

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var waterfallSample = []WaterfallSpan{
	{ID: "db", Parent: "api", Name: "SELECT guests", Service: "postgres", Start: 40 * time.Millisecond, Duration: 90 * time.Millisecond},
	{ID: "root", Name: "GET /ball", Service: "gateway", Duration: 320 * time.Millisecond},
	{ID: "api", Parent: "root", Name: "ListGuests", Service: "api", Start: 20 * time.Millisecond, Duration: 200 * time.Millisecond},
	{ID: "pay", Parent: "root", Name: "Charge", Service: "payments", Start: 230 * time.Millisecond, Duration: 80 * time.Millisecond, Error: true},
}

func traceTester(t *testing.T, spans []WaterfallSpan, changes *int) *ui.Tester {
	return showClean(t, 700, 460, func() {
		TraceWaterfall(spans, TraceWaterfallOptions{}).OnChange(func() { *changes++ })
	})
}

func TestTraceWaterfallOrderAndDetail(t *testing.T) {
	n := 0
	tt := traceTester(t, waterfallSample, &n)
	if !tt.HasText("4 spans · 320 ms") {
		t.Fatalf("summary: %q", tt.Texts())
	}
	root, _ := tt.Find("GET /ball")
	api, _ := tt.Find("ListGuests")
	db, _ := tt.Find("SELECT guests")
	pay, _ := tt.Find("Charge")
	if !(root.Y < api.Y && api.Y < db.Y && db.Y < pay.Y && db.X > api.X && api.X > root.X) {
		t.Fatalf("tree order: root %v api %v db %v pay %v", root, api, db, pay)
	}
	_ = tt.Click("Charge")
	if n != 1 || !tt.HasText("payments · starts at 230 ms · takes 80 ms") {
		t.Fatalf("detail: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("postgres · starts at 40 ms · takes 90 ms") {
		t.Fatalf("keyboard detail: %q", tt.Texts())
	}
}

func TestTraceWaterfallRulesAndMany(t *testing.T) {
	n := 0
	tt := traceTester(t, nil, &n)
	if !tt.HasText("No spans") {
		t.Fatal("empty")
	}
	many := make([]WaterfallSpan, 100000)
	many[0] = WaterfallSpan{ID: "0", Name: "root", Duration: time.Second}
	for i := 1; i < len(many); i++ {
		many[i] = WaterfallSpan{ID: fmt.Sprint(i), Parent: "0", Name: fmt.Sprint("span ", i), Start: time.Duration(i) * time.Microsecond, Duration: time.Microsecond}
	}
	tt = traceTester(t, many, &n)
	if got := len(tt.Texts()); got > 400 {
		t.Fatalf("%d texts for 100000 spans", got)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("cycle did not panic")
		}
	}()
	traceTester(t, []WaterfallSpan{{ID: "a", Parent: "b", Name: "a"}, {ID: "b", Parent: "a", Name: "b"}}, &n)
}

func TestTraceWaterfallSnapshot(t *testing.T) {
	snapshot(t, "trace_waterfall", 680, 280, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { TraceWaterfall(waterfallSample, TraceWaterfallOptions{Height: 180}) })
	})
}

func TestTraceWaterfallAncestorDisabled(t *testing.T) {
	disabled := ui.NewSignal(false)
	changes := 0
	tt := showClean(t, 700, 460, func() {
		ui.Column().Disabled(disabled).Children(func() {
			TraceWaterfall(waterfallSample, TraceWaterfallOptions{}).OnChange(func() { changes++ })
		})
	})
	_ = tt.Click("Charge")
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyEnter)
	_ = tt.Click("ListGuests")
	if changes != 1 || !tt.HasText("payments · starts at 230 ms · takes 80 ms") {
		t.Fatal("disabled trace selection changed")
	}
}

func TestTraceWaterfallFollowsSpans(t *testing.T) {
	spans := ui.NewSignalFunc(waterfallSample[1:2], nil)
	tt := showClean(t, 700, 460, func() { TraceWaterfall(spans, TraceWaterfallOptions{}) })
	spans.Set(waterfallSample)
	tt.Frame()
	if !tt.HasText("4 spans · 320 ms") || !tt.HasText("Charge") {
		t.Fatalf("new spans: %q", tt.Texts())
	}
}
