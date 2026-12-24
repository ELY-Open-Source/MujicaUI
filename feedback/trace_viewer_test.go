package feedback

import (
	"strconv"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func traceSample() []TraceSpan {
	ms := time.Millisecond
	return []TraceSpan{
		{ID: "root", Name: "agent.run", Start: 0, End: 900 * ms, Attrs: []TraceAttr{{"model", "opus"}}},
		{ID: "plan", Parent: "root", Name: "llm.plan", Start: 10 * ms, End: 210 * ms, Attrs: []TraceAttr{{"tokens", "1200"}}},
		{ID: "search", Parent: "root", Name: "tool.search", Start: 220 * ms, End: 520 * ms, Failed: true},
		{ID: "fetch", Parent: "search", Name: "http.get", Start: 230 * ms, End: 500 * ms},
		{ID: "write", Parent: "root", Name: "llm.write", Start: 530 * ms, End: 880 * ms},
	}
}

func TestTraceBuild(t *testing.T) {
	ix := traceBuild(traceSample())
	if len(ix.roots) != 1 || ix.roots[0] != "root" || len(ix.kids["root"]) != 3 || ix.end != 900*time.Millisecond {
		t.Fatalf("index %+v", ix)
	}
	for name, spans := range map[string][]TraceSpan{
		"dup":   {{ID: "a"}, {ID: "a"}},
		"time":  {{ID: "a", Start: 2, End: 1}},
		"cycle": {{ID: "a", Parent: "b"}, {ID: "b", Parent: "a"}},
		"self":  {{ID: "a", Parent: "a"}},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s did not panic", name)
				}
			}()
			traceBuild(spans)
		}()
	}
}

func TestTraceViewerSelectShowsAttributes(t *testing.T) {
	selected := ui.NewSignal("")
	spans := traceSample()
	changes := 0
	tt := motionFrames(t, func() {
		ui.Column().Style(s.Height(600)).Children(func() {
			TraceViewer(selected, spans, TraceViewerOptions{}).Style(s.Grow(1)).OnChange(func() { changes++ })
		})
	}, 900, 620)
	if !tt.HasText("llm.plan") || !tt.HasText("200.0 ms") {
		t.Fatalf("tree: %q", tt.Texts())
	}
	if _, ok := tt.Find("tool.search, failed"); !ok {
		t.Fatal("failed span not named")
	}
	if tt.HasText("http.get") {
		t.Fatal("nested span shown before opening its parent")
	}
	if err := tt.Click("llm.plan"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if selected.Peek() != "plan" || changes != 1 || !tt.HasText("tokens") || !tt.HasText("1200") {
		t.Fatalf("attributes: %d %q", changes, tt.Texts())
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	if selected.Peek() != "search" || !tt.HasText("http.get") {
		t.Fatalf("keyboard open: %q", tt.Texts())
	}
	before := changes
	selected.Set("root")
	tt.Frame()
	tt.Frame()
	if !tt.HasText("opus") || changes != before {
		t.Fatalf("app's set: %d %q", changes, tt.Texts())
	}
}

func TestTraceViewerSnapshot(t *testing.T) {
	spans := traceSample()
	selected, open := ui.NewSignal(""), ui.NewSet[string]()
	open.Add("search")
	snapshot(t, "trace_viewer", 820, 420, func() {
		ui.Column().Style(s.Padding(16), s.Height(420)).Children(func() {
			TraceViewer(selected, spans, TraceViewerOptions{Open: open}).Style(s.Grow(1))
		})
	})
}

func TestTraceViewerRefreshKeepsCollapsedRoot(t *testing.T) {
	selected, open := ui.NewSignal(""), ui.NewSet[string]()
	spans := ui.NewSignalFunc(traceSample(), nil)
	tt := motionFrames(t, func() {
		TraceViewer(selected, spans, TraceViewerOptions{Open: open}).Style(s.Height(300))
	}, 700, 400)
	open.Delete("root")
	tt.Frame()
	spans.Set(append([]TraceSpan(nil), spans.Peek()...))
	tt.Frame()
	if open.PeekHas("root") || tt.HasText("llm.plan") {
		t.Fatal("data refresh reopened a collapsed root")
	}
}

func TestTraceViewerLargeDataAndVersion(t *testing.T) {
	spans := make([]TraceSpan, 100000)
	for i := range spans {
		spans[i] = TraceSpan{ID: strconv.Itoa(i), Name: "Span " + strconv.Itoa(i), End: time.Millisecond}
	}
	selected, version := ui.NewSignal(""), ui.NewSignal(0)
	tt := motionFrames(t, func() {
		TraceViewer(selected, spans, TraceViewerOptions{Version: version.Get}).Style(s.Height(300))
	}, 700, 400)
	if len(tt.Texts()) > 150 {
		t.Fatalf("built %d texts", len(tt.Texts()))
	}
	spans[0].End = 2 * time.Millisecond
	version.Set(1)
	tt.Frame()
	if !tt.HasText("2.0 ms") {
		t.Fatal("stale duration")
	}
	if err := tt.Click("Span 0"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnd)
	if selected.Peek() != "99999" {
		t.Fatalf("last indexed span %q", selected.Peek())
	}
}

func TestTraceViewerLargeAttributePreview(t *testing.T) {
	spans := []TraceSpan{{ID: "root", Name: "Root", Attrs: make([]TraceAttr, 100000)}}
	for i := range spans[0].Attrs {
		spans[0].Attrs[i] = TraceAttr{Key: "Key " + strconv.Itoa(i), Value: "Value"}
	}
	selected := ui.NewSignal("")
	tt := motionFrames(t, func() {
		TraceViewer(selected, spans, TraceViewerOptions{}).Style(s.Height(500))
	}, 700, 600)
	if err := tt.Click("Root"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Key 0") || len(tt.Texts()) > 150 {
		t.Fatalf("attribute preview built %d texts", len(tt.Texts()))
	}
}

func TestTraceViewerAttributesKeepTreeVisible(t *testing.T) {
	spans := []TraceSpan{{ID: "a", Name: "First span", Attrs: make([]TraceAttr, 20)}, {ID: "b", Name: "Second span"}}
	for i := range spans[0].Attrs {
		spans[0].Attrs[i] = TraceAttr{Key: strconv.Itoa(i), Value: "Value"}
	}
	selected := ui.NewSignal("")
	tt := motionFrames(t, func() {
		TraceViewer(selected, spans, TraceViewerOptions{}).Style(s.Height(260))
	}, 700, 600)
	if err := tt.Click("First span"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	bounds, ok := tt.Find("Second span")
	if !ok || bounds.H <= 0 || bounds.W <= 0 {
		t.Fatalf("attributes hid tree row: %+v", bounds)
	}
}
