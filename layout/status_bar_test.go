package layout

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// items is a group that never changes.
func items(list ...StatusItem) func() []StatusItem { return func() []StatusItem { return list } }

func statusBarSample() StatusBarOptions {
	return StatusBarOptions{
		Left: items(
			StatusItem{ID: "branch", Text: "main", Icon: icons.Must("folder")},
			StatusItem{ID: "sync", Text: "Syncing", ShowProgress: true, Progress: 0.4},
			StatusItem{ID: "lint", Text: "2 warnings", Tone: StatusItemWarning, Secondary: true},
		),
		Right: items(
			StatusItem{ID: "enc", Text: "UTF-8", Secondary: true},
			StatusItem{ID: "pos", Text: "Ln 12, Col 4", Secondary: true},
			StatusItem{ID: "bell", Label: "Notifications", Icon: icons.Must("bell"), Action: true},
		),
	}
}

// statusBarTester shows o in a bar and returns the IDs it reports.
func statusBarTester(t *testing.T, o StatusBarOptions, w, h float32) (*ui.Tester, *[]string) {
	t.Helper()
	clicked := &[]string{}
	o.OnAction = func(id string) { *clicked = append(*clicked, id) }
	return open(t, w, h, func() { StatusBar(o) }), clicked
}

func TestStatusBarActionClick(t *testing.T) {
	tt, clicked := statusBarTester(t, statusBarSample(), 800, 100)
	must(t, tt.Click("Notifications"))
	_ = tt.Click("main")
	if !slices.Equal(*clicked, []string{"bell"}) {
		t.Fatalf("clicked %v, want [bell]", *clicked)
	}
}

func TestStatusBarActionKeyboard(t *testing.T) {
	tt, clicked := statusBarTester(t, statusBarSample(), 800, 100)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Notifications") {
		t.Fatal("Tab did not reach the action")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if !slices.Equal(*clicked, []string{"bell", "bell"}) {
		t.Fatalf("keyboard activations %v, want 2 of bell", *clicked)
	}
}

func TestStatusBarCollapsesSecondary(t *testing.T) {
	tt, _ := statusBarTester(t, statusBarSample(), 800, 100)
	for _, text := range []string{"main", "Syncing", "2 warnings", "UTF-8", "Ln 12, Col 4"} {
		if !tt.HasText(text) {
			t.Fatalf("wide bar lost %q", text)
		}
	}
	tt.Resize(330, 100)
	for _, text := range []string{"Ln 12, Col 4", "UTF-8", "2 warnings"} {
		if tt.HasText(text) {
			t.Fatalf("narrow bar still shows secondary %q; texts %q", text, tt.Texts())
		}
	}
	if !tt.HasText("main") || !tt.HasText("Syncing") {
		t.Fatalf("narrow bar hid primary items: %q", tt.Texts())
	}
	if !tt.HasText("3 more items") {
		t.Fatalf("no hidden count named: %q", tt.Texts())
	}
	// Medium width drops only the last secondary items.
	tt.Resize(400, 100)
	if !tt.HasText("2 warnings") || tt.HasText("Ln 12, Col 4") {
		t.Fatalf("medium bar hid the wrong items: %q", tt.Texts())
	}
	// At every width the visible items stay inside the bar.
	for w := float32(320); w <= 800; w += 10 {
		tt.Resize(w, 100)
		bell, ok := tt.Find("Notifications")
		if !ok || bell.X+bell.W > w-8+0.5 || bell.W < 28 {
			t.Fatalf("width %v: action at %+v", w, bell)
		}
	}
	tt.Resize(800, 100)
	if !tt.HasText("UTF-8") {
		t.Fatal("secondary items did not come back when wide")
	}
}

func TestStatusBarManyActionsKeepMinimumWidth(t *testing.T) {
	var list []StatusItem
	for i := range 16 {
		list = append(list, StatusItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Action %d", i),
			Icon: icons.Must("bell"), Action: true, Secondary: i >= 8})
	}
	tt, _ := statusBarTester(t, StatusBarOptions{Right: items(list...)}, 560, 100)
	shown := 0
	for i := range 16 {
		r, ok := tt.Find(fmt.Sprintf("Action %d", i))
		if !ok {
			continue
		}
		shown++
		if r.W < 28 || r.X+r.W > 560-8+0.5 {
			t.Fatalf("Action %d at %+v: narrower than 28 or past the bar", i, r)
		}
	}
	if shown == 16 {
		t.Fatal("no secondary action folded")
	}
	if _, ok := tt.Find(fmt.Sprintf("%d more items", 16-shown)); !ok {
		t.Fatalf("no button for the %d hidden actions", 16-shown)
	}
}

func TestStatusBarHiddenActionsByKeyboard(t *testing.T) {
	tt, clicked := statusBarTester(t, StatusBarOptions{
		Left:  items(StatusItem{ID: "main", Text: "A long primary status text that fills the bar"}),
		Right: items(StatusItem{ID: "fmt", Text: "Format", Action: true, Secondary: true}),
	}, 300, 300)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	if tt.HasText("Format") {
		t.Fatal("secondary action not folded")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("1 more items") {
		t.Fatal("Tab did not reach the hidden-items button")
	}
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("Format") {
		t.Fatal("Enter did not open the hidden items")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(*clicked, []string{"fmt"}) {
		t.Fatalf("clicked %v, want [fmt]", *clicked)
	}
	if tt.HasText("Format") {
		t.Fatal("running a hidden action did not close the list")
	}
	if !tt.Focused("1 more items") {
		t.Fatal("focus did not return to the hidden-items button")
	}
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("Format") {
		t.Fatal("Enter did not open the hidden items again")
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Format") || !tt.Focused("1 more items") {
		t.Fatal("Escape did not close the list back to its button")
	}
}

func TestStatusBarIconSize(t *testing.T) {
	tt, _ := statusBarTester(t, StatusBarOptions{Left: items(StatusItem{ID: "i", Label: "Online", Icon: icons.Must("wifi-off")})}, 400, 100)
	// Padding of one unit each side around a 16 DIP icon.
	if r, _ := tt.Find("Online"); r.W != 24 {
		t.Fatalf("icon item width %v, want 24", r.W)
	}
}

func TestStatusBarTextScale(t *testing.T) {
	tt, _ := statusBarTester(t, StatusBarOptions{Left: ready}, 400, 200)
	plain, _ := tt.Find("Ready")
	tt.SetPreferences(ui.Preferences{TextScale: 2})
	tt.Frame()
	big, _ := tt.Find("Ready")
	bar, _ := tt.Find("Status bar")
	if big.H < 1.8*plain.H {
		t.Fatalf("text height %v at 200%%, was %v", big.H, plain.H)
	}
	if bar.H < big.H {
		t.Fatalf("bar %v shorter than its text %v", bar.H, big.H)
	}
}

func TestStatusBarRejectsBadItems(t *testing.T) {
	for want, o := range map[string]StatusBarOptions{
		"mujica: StatusItem needs an ID": {Left: items(StatusItem{Text: "no id"})},
		"mujica: duplicate StatusItem ID a": {
			Left: items(StatusItem{ID: "a", Text: "a"}), Right: items(StatusItem{ID: "a", Text: "b"})},
		"mujica: StatusItem Progress must be within 0 and 1": {
			Left: items(StatusItem{ID: "p", Text: "p", ShowProgress: true, Progress: 1.5})},
		"mujica: StatusItem n needs Text or Label": {Left: items(StatusItem{ID: "n", Icon: icons.Must("bell")})},
		"mujica: invalid StatusItemTone":           {Left: items(StatusItem{ID: "t", Text: "t", Tone: 9})},
	} {
		refuses(t, want, func() { StatusBar(o) })
	}
}

// TestStatusBarFollowsItems shows the app's changes of the items: values, order, adding and removing.
func TestStatusBarFollowsItems(t *testing.T) {
	list := ui.NewSignalFunc([]StatusItem{{ID: "a", Text: "Saving", ShowProgress: true, Progress: 0.25}, {ID: "b", Text: "Idle"}}, nil)
	tt, clicked := statusBarTester(t, StatusBarOptions{Left: list.Get}, 500, 100)
	if n, ok := tt.AccessByRole(ui.RoleProgress, "Saving"); !ok || n.Value != "25%" {
		t.Fatalf("progress %+v, want 25%%", n)
	}
	list.Set([]StatusItem{{ID: "c", Text: "Run", Action: true}, {ID: "a", Text: "Saved", ShowProgress: true, Progress: 1}})
	tt.Frame()
	if n, ok := tt.AccessByRole(ui.RoleProgress, "Saved"); !ok || n.Value != "100%" {
		t.Fatalf("progress %+v, want 100%%", n)
	}
	run, _ := tt.Find("Run")
	if saved, _ := tt.Find("Saved"); run.X >= saved.X || tt.HasText("Idle") || tt.HasText("Saving") {
		t.Fatalf("items did not follow: %q", tt.Texts())
	}
	// An item turned into an action is one at once.
	list.Set([]StatusItem{{ID: "a", Text: "Saved", Action: true}})
	tt.Frame()
	must(t, tt.Click("Saved"))
	if !slices.Equal(*clicked, []string{"a"}) {
		t.Fatalf("clicked %v, want [a]", *clicked)
	}
}

func TestStatusBarSnapshot(t *testing.T) {
	snapshot(t, "status_bar", 560, 60, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End)).Children(func() {
			o := statusBarSample()
			o.Left = items(append(o.Left(), StatusItem{ID: "ok", Text: "Saved", Tone: StatusItemSuccess, Icon: icons.Must("check")})...)
			StatusBar(o)
		})
	})
}

func TestStatusBarFoldsOnResizeAlone(t *testing.T) {
	tt, _ := statusBarTester(t, statusBarSample(), 400, 100)
	tt.Resize(160, 100)
	for _, text := range []string{"2 warnings", "UTF-8", "Ln 12, Col 4"} {
		if tt.HasText(text) {
			t.Fatalf("160 DIP bar still shows %q", text)
		}
	}
	if !tt.HasText("3 more items") {
		t.Fatalf("no hidden count: %q", tt.Texts())
	}
}

// densityBar shows o in a window whose density the test sets.
func densityBar(t *testing.T, o StatusBarOptions, w, h float32) (*ui.Tester, *ui.Signal[theme.Density], *[]string) {
	t.Helper()
	density, clicked := ui.NewSignal(theme.Default), &[]string{}
	o.OnAction = func(id string) { *clicked = append(*clicked, id) }
	tt := ui.NewTester(func() {
		core.Use(func() core.Settings { return core.Settings{Density: density.Get()} }, func() { StatusBar(o) })
	}, w, h)
	t.Cleanup(tt.Close)
	return tt, density, clicked
}

func TestStatusBarKeepsFocusAcrossDensity(t *testing.T) {
	// At 155 DIP the secondary item fits at Default and folds into "+1" at Comfortable.
	tt, density, clicked := densityBar(t, StatusBarOptions{
		Left:  items(StatusItem{ID: "main", Text: "main"}, StatusItem{ID: "enc", Text: "UTF-8", Secondary: true}),
		Right: items(StatusItem{ID: "bell", Label: "Notifications", Icon: icons.Must("bell"), Action: true}),
	}, 155, 100)
	if !tt.HasText("UTF-8") {
		t.Fatal("secondary item folded at Default density")
	}
	for range 4 {
		if tt.Focused("Notifications") {
			break
		}
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("Notifications") {
		t.Fatal("Tab never reached Notifications")
	}
	density.Set(theme.Comfortable)
	tt.Frame()
	if tt.HasText("UTF-8") || !tt.HasText("1 more items") {
		t.Fatalf("Comfortable did not fold the secondary item: %q", tt.Texts())
	}
	if !tt.Focused("Notifications") {
		t.Fatal("density switch lost the focus")
	}
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(*clicked, []string{"bell"}) {
		t.Fatalf("Enter after the switch activated %v, want [bell]", *clicked)
	}
}

func TestStatusBarFocusMovesToMoreWhenFocusedItemFolds(t *testing.T) {
	tt, density, clicked := densityBar(t, StatusBarOptions{
		Left:  items(StatusItem{ID: "main", Text: "main"}, StatusItem{ID: "fmt", Text: "Format", Action: true, Secondary: true}),
		Right: items(StatusItem{ID: "bell", Label: "Notifications", Icon: icons.Must("bell"), Action: true}),
	}, 152, 300)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Format") {
		t.Fatal("Tab did not focus Format at Default density")
	}
	density.Set(theme.Comfortable)
	tt.Frame()
	if tt.HasText("Format") {
		t.Fatal("Format did not fold at Comfortable density")
	}
	// The remade view has the focus back only after its first frame.
	tt.Frame()
	if !tt.Focused("1 more items") {
		t.Fatal("focus did not move to the +N button that holds Format")
	}
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("Format") {
		t.Fatal("Enter on +N did not open the list with Format")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(*clicked, []string{"fmt"}) {
		t.Fatalf("clicked %v, want [fmt]", *clicked)
	}
}

// TestStatusBarFocusMovesToMoreOnResize folds the focused item without a new view.
func TestStatusBarFocusMovesToMoreOnResize(t *testing.T) {
	tt, _ := statusBarTester(t, StatusBarOptions{
		Left: items(StatusItem{ID: "main", Text: "main"}, StatusItem{ID: "fmt", Text: "Format", Action: true, Secondary: true}),
	}, 300, 300)
	must(t, tt.Focus("Format"))
	tt.Resize(90, 300)
	tt.Frame()
	if tt.HasText("Format") || !tt.Focused("1 more items") {
		t.Fatalf("focus did not move to the +N button: %q", tt.Texts())
	}
}
