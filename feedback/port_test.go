package feedback

import (
	"image/png"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func open(t *testing.T, view func()) *ui.Tester {
	t.Helper()
	return snaptest.Open(t, 800, 900, core.Settings{}, ui.TesterOptions{}, view)
}

func click(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
}

func shoot(t *testing.T, name string, tt *ui.Tester) {
	t.Helper()
	dir := os.Getenv("FEEDBACK_SHOTS")
	if dir == "" {
		return
	}
	tt.Advance(time.Second)
	f, err := os.Create(dir + "/" + name + ".png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}

func TestPortStatic(t *testing.T) {
	active := ui.NewSignal(true)
	tt := open(t, func() {
		ui.Column().Children(func() {
			Alert(nil, "Read only", AlertOptions{Title: "Storage", Action: "Free space"})
			Progress(0.4, ProgressOptions{Label: "Upload", ShowValue: true})
			Progress(0.7, ProgressOptions{Shape: ProgressRing, ShowValue: true})
			Meter(0.9, MeterOptions{Label: "Disk", ShowValue: true, Levels: &ui.MeterLevels{Warning: 0.7, Critical: 0.9}})
			StatusIndicator(func() Status { return StatusWarning }, StatusIndicatorOptions{})
			Skeleton(SkeletonOptions{Lines: 2})
			Shimmer(true, ShimmerOptions{}, nil)
			ShimmerText("Thinking", ShimmerTextOptions{Active: active.Get})
			DotsLoader(LoaderOptions{ShowLabel: true})
			BarsLoader(LoaderOptions{})
			PulseLoader(LoaderOptions{})
			OrbitLoader(LoaderOptions{})
			WaveLoader(LoaderOptions{})
			Result(ResultOptions{Actions: []ResultAction{{ID: "home", Label: "Home"}}})
		})
	})
	for _, s := range []string{"Read only", "40%", "Degraded", "Thinking", "Home"} {
		if !tt.HasText(s) {
			t.Errorf("missing %q in %q", s, tt.Texts())
		}
	}
	shoot(t, "static", tt)
}

func TestPortData(t *testing.T) {
	selected, chosen := ui.NewSignal(""), ui.NewSignal("")
	tool, span := ui.NewSignal("search"), ui.NewSignal("a")
	tt := open(t, func() {
		ui.Column().Children(func() {
			CostBreakdown(selected, []CostItem{{Model: "m1", InputTokens: 2, Cost: 1}}, CostBreakdownOptions{})
			EvalResultTable(chosen, []EvalCase{{ID: "1", Name: "case one", Score: 1, Passed: true}}, EvalResultTableOptions{})
			ToolRegistryPanel(tool, []AgentTool{{Name: "search", Description: "Finds", Params: []ToolParam{{Name: "q", Type: "string", Required: true}}}}, ToolRegistryPanelOptions{})
			TraceViewer(span, []TraceSpan{{ID: "a", Name: "root", End: time.Second, Attrs: []TraceAttr{{"k", "v"}}}, {ID: "b", Parent: "a", Name: "child", End: time.Millisecond}}, TraceViewerOptions{})
		})
	})
	for _, s := range []string{"m1", "case one", "search", "child"} {
		if !tt.HasText(s) {
			t.Errorf("missing %q in %q", s, tt.Texts())
		}
	}
	shoot(t, "data", tt)
}

func TestPortFeedAndChart(t *testing.T) {
	at := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)
	tt := open(t, func() {
		ui.Column().Children(func() {
			ActivityFeed([]Activity{{ID: "1", Actor: "Ann", Action: "opened", Object: "PR", Time: at}}, ActivityFeedOptions{Location: time.UTC}).Style()
			TokenUsageChart([]TokenUsage{{Label: "s1", Input: 3, Output: 4}}, TokenUsageChartOptions{})
		})
	})
	if !tt.HasText("Ann") {
		t.Errorf("feed: %q", tt.Texts())
	}
	shoot(t, "feed", tt)
}

func TestPortAlertClose(t *testing.T) {
	isOpen := ui.NewSignal(true)
	changes := 0
	tt := open(t, func() {
		Alert(isOpen, "Disk almost full", AlertOptions{}).OnChange(func() { changes++ })
	})
	click(t, tt, "Dismiss")
	if isOpen.Peek() || changes != 1 || tt.HasText("Disk almost full") {
		t.Fatalf("open %v changes %d", isOpen.Peek(), changes)
	}
	isOpen.Set(true)
	tt.Frame()
	if !tt.HasText("Disk almost full") || changes != 1 {
		t.Fatal("app's set did not show it")
	}
}

func TestPortNotifications(t *testing.T) {
	items := ui.NewSignalFunc([]Notification{{ID: "a", Title: "First"}, {ID: "b", Title: "Second"}}, nil)
	changes := 0
	var removed []string
	tt := open(t, func() {
		NotificationCenter(items, NotificationCenterOptions{OnRemove: func(id string) { removed = append(removed, id) }}).
			OnChange(func() { changes++ })
	})
	click(t, tt, "Mark all read")
	if changes != 1 || !items.Peek()[0].Read || !items.Peek()[1].Read {
		t.Fatalf("mark all: %d %v", changes, items.Peek())
	}
	click(t, tt, "Clear all")
	if changes != 2 || len(items.Peek()) != 0 || tt.HasText("First") {
		t.Fatalf("clear all: %d %v", changes, items.Peek())
	}
	items.Set([]Notification{{ID: "c", Title: "Third"}})
	tt.Frame()
	if !tt.HasText("Third") {
		t.Fatalf("app's set: %q", tt.Texts())
	}
	click(t, tt, "Clear")
	if !slices.Equal(removed, []string{"c"}) || len(items.Peek()) != 0 {
		t.Fatalf("removed %v", removed)
	}
}

func TestPortToast(t *testing.T) {
	var closed, acted []string
	tt := open(t, func() {
		ui.Button("show").OnClick(func() {
			for _, id := range []string{"a", "b", "c", "d"} {
				ShowToast(ToastMessage{ID: id, Message: "toast " + id, Action: "act " + id})
			}
		})
		Toaster(ToasterOptions{OnAction: func(id string) { acted = append(acted, id) }, OnClose: func(id string) { closed = append(closed, id) }})
	})
	click(t, tt, "show")
	if !tt.HasText("toast a") || !tt.HasText("toast c") || tt.HasText("toast d") {
		t.Fatalf("shown: %q", tt.Texts())
	}
	shoot(t, "toast", tt)
	click(t, tt, "act a")
	if !slices.Equal(acted, []string{"a"}) || !tt.HasText("toast d") || len(closed) != 0 {
		t.Fatalf("action: %v %v %q", acted, closed, tt.Texts())
	}
	tt.MoveTo(ui.Point{})
	tt.Advance(ToastDuration + time.Second)
	tt.Frame()
	// With the pointer away every toast runs out, which is no close by the user.
	if tt.HasText("toast b") || tt.HasText("toast c") || len(closed) != 0 {
		t.Fatalf("expiry: %q %v", tt.Texts(), closed)
	}
}

func TestPortUndoToast(t *testing.T) {
	isOpen := ui.NewSignal(false)
	undone, expired := 0, 0
	tt := open(t, func() {
		UndoToast(isOpen, "Deleted", UndoToastOptions{OnUndo: func() { undone++ }, OnExpire: func() { expired++ }})
	})
	isOpen.Set(true)
	tt.Frame()
	if !tt.HasText("Deleted") {
		t.Fatalf("not shown: %q", tt.Texts())
	}
	click(t, tt, "Undo (5)")
	if undone != 1 || isOpen.Peek() {
		t.Fatalf("undone %d", undone)
	}
	isOpen.Set(true)
	tt.Frame()
	shoot(t, "undo", tt)
	tt.MoveTo(ui.Point{})
	tt.Advance(ToastDuration + time.Second)
	if expired != 1 || isOpen.Peek() {
		t.Fatalf("expired %d", expired)
	}
}

func TestPortBehavior(t *testing.T) {
	value, show := ui.NewSignal(1.0), ui.NewSignal(false)
	running, loading := ui.NewSignal(true), ui.NewSignal(false)
	list := ui.NewSignalFunc([]string{"x", "y"}, nil)
	stops, done, cancels := 0, 0, 0
	key := func(s string) string { return s }
	tt := open(t, func() {
		ui.Column().Children(func() {
			CountUp(value, CountUpOptions{})
			BlinkHighlight(value, BlinkHighlightOptions{})
			Presence(show, PresenceOptions{Kind: PresenceCollapse}, func() { ui.Text("present") })
			ReorderTransition(list, ReorderTransitionOptions{}, func(k string) { ui.Text("re " + k) })
			Stagger(list, key, StaggerOptions{}, func(k string) { ui.Text("st " + k) })
			LayoutTransition(LayoutTransitionOptions{Clip: true}, func() { ui.Text("laid") })
			Typewriter("hello", TypewriterOptions{Skippable: true, OnDone: func() { done++ }})
			InterruptButton(running, func() { stops++ }, InterruptButtonOptions{})
			LoadingOverlay(loading, LoadingOverlayOptions{Cancel: "Abort", OnCancel: func() { cancels++ }}, func() { ui.Text("content") })
			EmptyState(EmptyStateOptions{})
		})
	})
	click(t, tt, "Skip")
	tt.Advance(time.Second)
	if done != 1 || !tt.HasText("hello") {
		t.Fatalf("typewriter %d %q", done, tt.Texts())
	}
	click(t, tt, "Stop")
	if stops != 1 {
		t.Fatalf("stops %d", stops)
	}
	value.Set(2)
	show.Set(true)
	list.Set([]string{"y", "x", "z"})
	tt.Advance(time.Second)
	tt.Frame()
	for _, s := range []string{"2", "2.00", "present", "re z", "st z"} {
		if !tt.HasText(s) {
			t.Errorf("missing %q in %q", s, tt.Texts())
		}
	}
	loading.Set(true)
	tt.Advance(time.Second)
	click(t, tt, "Abort")
	if cancels != 1 {
		t.Fatalf("cancels %d", cancels)
	}
}
