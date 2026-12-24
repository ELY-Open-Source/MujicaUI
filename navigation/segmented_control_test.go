package navigation

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/icons"
)

// segments makes text segments whose IDs are their labels.
func segments(labels ...string) []Segment {
	var out []Segment
	for _, l := range labels {
		out = append(out, Segment{ID: l, Label: l})
	}
	return out
}

func viewSegments() []Segment {
	return []Segment{
		{ID: "list", Label: "List", Icon: icons.Must("list"), HideLabel: true},
		{ID: "grid", Label: "Grid", Icon: icons.Must("layout-grid"), HideLabel: true},
	}
}

func TestSegmentedControlClickAndKeys(t *testing.T) {
	sel, changes := ui.NewSignal("Day"), 0
	tt := open(t, 400, 100, func() {
		SegmentedControl(sel, segments("Day", "Week", "Month"), SegmentedControlOptions{Label: "Range"}).OnChange(func() { changes++ })
	})
	must(t, tt.Click("Month"))
	if sel.Peek() != "Month" || changes != 1 {
		t.Fatalf("click: %q changes %d", sel.Peek(), changes)
	}
	keys(tt, ui.KeyRight)
	if sel.Peek() != "Day" || changes != 2 {
		t.Fatalf("Right wraps to %q, changes %d", sel.Peek(), changes)
	}
	keys(tt, ui.KeyLeft)
	if sel.Peek() != "Month" {
		t.Fatalf("Left wraps to %q", sel.Peek())
	}
	keys(tt, ui.KeyHome)
	if sel.Peek() != "Day" || !tt.Focused("Day") {
		t.Fatalf("Home chose %q", sel.Peek())
	}
	must(t, tt.Click("Day"))
	if changes != 4 {
		t.Fatalf("the chosen segment clicked again: changes %d, want 4", changes)
	}
}

func TestSegmentedControlFollows(t *testing.T) {
	sel, list, changes := ui.NewSignal("Day"), ui.NewSignalFunc(segments("Day", "Week"), nil), 0
	tt := open(t, 400, 100, func() {
		SegmentedControl(sel, list, SegmentedControlOptions{}).OnChange(func() { changes++ })
	})
	chosen := func(label string) bool {
		t.Helper()
		info, ok := tt.AccessNamed(label)
		if !ok {
			t.Fatalf("no segment %q in %q", label, tt.Texts())
		}
		return info.Selected || info.Checked
	}
	sel.Set("Week")
	tt.Frame()
	if !chosen("Week") || chosen("Day") || changes != 0 {
		t.Fatalf("set from outside: Week %v, Day %v, changes %d", chosen("Week"), chosen("Day"), changes)
	}
	// The choice stays with its ID as its place changes.
	list.Set(segments("Year", "Week", "Day"))
	tt.Frame()
	if !chosen("Week") || sel.Peek() != "Week" {
		t.Fatalf("after another order: %q", sel.Peek())
	}
	list.Set(segments("Week", "Year", "Day"))
	tt.Frame()
	if !chosen("Week") || chosen("Year") || sel.Peek() != "Week" || changes != 0 {
		t.Fatalf("after a move: %q changes %d", sel.Peek(), changes)
	}
}

func TestSegmentedControlIconsAndDisabled(t *testing.T) {
	sel := ui.NewSignal("list")
	tt := open(t, 400, 100, func() { SegmentedControl(sel, viewSegments(), SegmentedControlOptions{}).Disabled(true) })
	if _, ok := tt.Find("Grid"); !ok {
		t.Fatal("icon segment has no name")
	}
	_ = tt.Click("Grid")
	keys(tt, ui.KeyTab, ui.KeyRight)
	if sel.Peek() != "list" {
		t.Fatalf("disabled control changed to %q", sel.Peek())
	}
}

func TestSegmentedControlEqualWidths(t *testing.T) {
	tt := open(t, 400, 100, func() {
		ui.Column().Style(s.Align(s.Start)).Children(func() {
			SegmentedControl(ui.NewSignal("A"), segments("A", "Much longer"), SegmentedControlOptions{Equal: true})
		})
	})
	a, _ := tt.AccessNamed("A")
	b, _ := tt.AccessNamed("Much longer")
	if a.Bounds.W != b.Bounds.W || a.Bounds.W == 0 {
		t.Fatalf("segments not equal: A %+v, long %+v", a.Bounds, b.Bounds)
	}
}

func TestSegmentedControlInvalid(t *testing.T) {
	const lost = "mujica: SegmentedControl selected index out of range"
	for want, segs := range map[string][]Segment{
		"mujica: SegmentedControl needs at least one segment": nil,
		"mujica: Segment needs a Label":                       {{ID: "a", Icon: icons.Must("list")}},
		"mujica: Segment with HideLabel needs an Icon":        {{ID: "a", Label: "X", HideLabel: true}},
		lost: segments("X"),
		"mujica: SegmentedControl duplicate key a (keys must be unique)": segments("a", "a"),
	} {
		viewPanics(t, want, func() { SegmentedControl(ui.NewSignal("a"), segs, SegmentedControlOptions{}) })
	}
	viewPanics(t, `mujica: SegmentedControl "Range" requires non-nil selected signal`, func() {
		SegmentedControl(nil, segments("a"), SegmentedControlOptions{Label: "Range"})
	})
	viewPanics(t, "mujica: SegmentedControl requires non-nil segments", func() {
		SegmentedControl(ui.NewSignal("a"), (func() []Segment)(nil), SegmentedControlOptions{})
	})
	sel := ui.NewSignal("a")
	laterPanics(t, lost, sel, "b", func() { SegmentedControl(sel, segments("a"), SegmentedControlOptions{}) })
}

func TestSegmentedControlSnapshot(t *testing.T) {
	snapshot(t, "segmented_control", 480, 180, func() {
		ui.Column().Style(s.Padding(16), s.Gap(16), s.Align(s.Start)).Children(func() {
			SegmentedControl(ui.NewSignal("Week"), segments("Day", "Week", "Month"), SegmentedControlOptions{})
			ui.Row().Style(s.Gap(16)).Children(func() {
				SegmentedControl(ui.NewSignal("list"), viewSegments(), SegmentedControlOptions{})
				SegmentedControl(ui.NewSignal("light"), []Segment{
					{ID: "light", Label: "Light", Icon: icons.Must("sun")}, {ID: "dark", Label: "Dark", Icon: icons.Must("moon")},
				}, SegmentedControlOptions{}).Disabled(true)
			})
			SegmentedControl(ui.NewSignal("XL"), segments("S", "Medium", "XL"), SegmentedControlOptions{Equal: true})
		})
	})
}
