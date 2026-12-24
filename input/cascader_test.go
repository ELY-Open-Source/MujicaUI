package input

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// cascaderFake is a caller's store: roots are known, children load on request.
type cascaderFake struct {
	levels *ui.Signal[map[string]CascaderLevel]
	loads  []string
}

func newCascaderFake() *cascaderFake {
	return &cascaderFake{levels: ui.NewSignalFunc(map[string]CascaderLevel{
		"": {Nodes: []CascaderNode{{Value: "eu", Label: "Europe"}, {Value: "as", Label: "Asia"}, {Value: "aq", Label: "Antarctica", Disabled: true}}},
	}, nil)}
}

func (f *cascaderFake) level(path []string) CascaderLevel {
	if lv, ok := f.levels.Get()[strings.Join(path, "/")]; ok {
		return lv
	}
	return CascaderLevel{Status: CascaderIdle}
}

func (f *cascaderFake) load(path []string) {
	key := strings.Join(path, "/")
	f.loads = append(f.loads, key)
	f.finish(key, CascaderLevel{Status: CascaderLoading})
}

func (f *cascaderFake) finish(key string, lv CascaderLevel) {
	levels := maps.Clone(f.levels.Peek())
	levels[key] = lv
	f.levels.Set(levels)
}

func cascaderPath(path ...string) *ui.Signal[[]string] {
	return ui.NewSignalFunc(path, slices.Equal[[]string])
}

func cascaderTester(t *testing.T, path *ui.Signal[[]string], f *cascaderFake, anyLevel bool, changes *int) *ui.Tester {
	t.Helper()
	return open(t, 700, 500, func() {
		ui.Column().Style(s.Padding(10)).Children(func() {
			Cascader(path, CascaderOptions{Level: f.level, Load: f.load, AnyLevel: anyLevel, Label: "Place"}).
				OnChange(func() { *changes++ })
		})
	})
}

func TestCascaderLoadsAndChoosesLeaf(t *testing.T) {
	path, changes, f := cascaderPath(), 0, newCascaderFake()
	tt := cascaderTester(t, path, f, false, &changes)
	must(t, tt.Click("Select…"))
	must(t, tt.Click("Europe"))
	if !slices.Equal(f.loads, []string{"eu"}) || !tt.HasText("Loading…") {
		t.Fatalf("loads %v, texts %v", f.loads, tt.Texts())
	}
	if len(path.Peek()) != 0 || changes != 0 {
		t.Fatalf("branch chosen without AnyLevel: %v, %d changes", path.Peek(), changes)
	}
	f.finish("eu", CascaderLevel{Nodes: []CascaderNode{{Value: "fr", Label: "France"}}})
	tt.Frame()
	must(t, tt.Click("France"))
	f.finish("eu/fr", CascaderLevel{Nodes: []CascaderNode{{Value: "paris", Label: "Paris", Leaf: true}}})
	tt.Frame()
	must(t, tt.Click("Paris"))
	if !slices.Equal(path.Peek(), []string{"eu", "fr", "paris"}) || changes != 1 {
		t.Fatalf("path %v changes %d", path.Peek(), changes)
	}
	if !tt.HasText("Europe / France / Paris") || tt.HasText("Asia") {
		t.Fatalf("field shows %v", tt.Texts())
	}
	if !slices.Equal(f.loads, []string{"eu", "eu/fr"}) {
		t.Fatalf("loads %v", f.loads)
	}
	must(t, tt.Click("Place"))
	must(t, tt.Click("Paris"))
	if changes != 1 || tt.HasText("Asia") {
		t.Fatalf("the chosen leaf again: %d changes, texts %v", changes, tt.Texts())
	}
}

func TestCascaderRetryAfterFailure(t *testing.T) {
	path, changes, f := cascaderPath(), 0, newCascaderFake()
	tt := cascaderTester(t, path, f, false, &changes)
	must(t, tt.Click("Select…"))
	must(t, tt.Click("Asia"))
	f.finish("as", CascaderLevel{Status: CascaderFailed, Err: errors.New("timeout")})
	tt.Frame()
	if !tt.HasText("Couldn't load: timeout") {
		t.Fatalf("texts %v", tt.Texts())
	}
	must(t, tt.Click("Retry"))
	if !slices.Equal(f.loads, []string{"as", "as"}) || !tt.HasText("Loading…") {
		t.Fatalf("loads %v", f.loads)
	}
	f.finish("as", CascaderLevel{Nodes: []CascaderNode{{Value: "jp", Label: "Japan", Leaf: true}}})
	tt.Frame()
	if !tt.HasText("Japan") {
		t.Fatalf("after the load: %v", tt.Texts())
	}
	// Retry went with the focus; the popup still hears keys.
	if tt.Key(0, ui.KeyEscape); tt.HasText("Japan") || !tt.Focused("Place") {
		t.Fatalf("Escape: focus back %v, texts %v", tt.Focused("Place"), tt.Texts())
	}
}

// TestCascaderLoadsOnce opens a level twice whose Load marks nothing: v0.8.3 asked for it once.
func TestCascaderLoadsOnce(t *testing.T) {
	loads := 0
	tt := open(t, 500, 400, func() {
		Cascader(cascaderPath(), CascaderOptions{Label: "Place", Load: func([]string) { loads++ },
			Level: func([]string) CascaderLevel { return CascaderLevel{Status: CascaderIdle} }})
	})
	for range 2 {
		must(t, tt.Click("Place"))
		if !tt.HasText("Loading…") {
			t.Fatalf("popup shows %q", tt.Texts())
		}
		tt.Key(0, ui.KeyEscape)
	}
	if loads != 1 {
		t.Fatalf("%d loads, want 1", loads)
	}
}

func TestCascaderAnyLevelAndDisabled(t *testing.T) {
	path, changes, f := cascaderPath(), 0, newCascaderFake()
	tt := cascaderTester(t, path, f, true, &changes)
	must(t, tt.Click("Select…"))
	must(t, tt.Click("Antarctica"))
	if len(path.Peek()) != 0 {
		t.Fatalf("disabled node chosen: %v", path.Peek())
	}
	must(t, tt.Click("Asia"))
	if !slices.Equal(path.Peek(), []string{"as"}) || changes != 1 || !tt.HasText("Europe") {
		t.Fatalf("AnyLevel path %v, %d changes, texts %v", path.Peek(), changes, tt.Texts())
	}
}

func TestCascaderKeyboard(t *testing.T) {
	path, changes, f := cascaderPath(), 0, newCascaderFake()
	f.finish("eu", CascaderLevel{Nodes: []CascaderNode{{Value: "fr", Label: "France", Leaf: true}, {Value: "it", Label: "Italy", Leaf: true}}})
	tt := cascaderTester(t, path, f, false, &changes)
	keys(tt, ui.KeyTab, ui.KeyDown)
	if !tt.Focused("Europe") {
		t.Fatal("first row not focused on open")
	}
	if keys(tt, ui.KeyRight); !tt.Focused("France") {
		t.Fatal("Right did not move into the children")
	}
	if keys(tt, ui.KeyLeft); !tt.Focused("Europe") {
		t.Fatal("Left did not go back")
	}
	keys(tt, ui.KeyRight, ui.KeyDown, ui.KeyEnter)
	if !slices.Equal(path.Peek(), []string{"eu", "it"}) || changes != 1 {
		t.Fatalf("path %v, %d changes", path.Peek(), changes)
	}
	if !tt.Focused("Place") {
		t.Fatal("focus did not return to the field")
	}
	if keys(tt, ui.KeyDown); !tt.Focused("Italy") {
		t.Fatal("opened again, the chosen row has no focus")
	}
}

// TestCascaderFocusWaitsForTheLoad enters a branch by Right before its children are there.
func TestCascaderFocusWaitsForTheLoad(t *testing.T) {
	path, changes, f := cascaderPath(), 0, newCascaderFake()
	tt := cascaderTester(t, path, f, false, &changes)
	keys(tt, ui.KeyTab, ui.KeyDown, ui.KeyRight)
	if !tt.Focused("Europe") {
		t.Fatal("Right left the branch before its children came")
	}
	f.finish("eu", CascaderLevel{Nodes: []CascaderNode{{Value: "mc", Label: "Monaco", Disabled: true}, {Value: "fr", Label: "France"}}})
	if tt.Frame(); !tt.Focused("France") {
		t.Fatal("the first enabled child did not take the focus")
	}
}

func TestCascaderFollowsTheCaller(t *testing.T) {
	path, changes, f := cascaderPath(), 0, newCascaderFake()
	f.finish("eu", CascaderLevel{Nodes: []CascaderNode{{Value: "fr", Label: "France", Leaf: true}}})
	tt := cascaderTester(t, path, f, false, &changes)
	path.Set([]string{"eu", "fr"})
	tt.Frame()
	if !tt.HasText("Europe / France") || tt.HasText("Select…") {
		t.Fatalf("after the caller's path: %q", tt.Texts())
	}
	must(t, tt.Click("Place"))
	if !access(t, tt, "Europe").Selected || access(t, tt, "Asia").Selected {
		t.Fatal("the rows do not tell the chosen path")
	}
	path.Set([]string{"as"})
	tt.Frame()
	if access(t, tt, "Europe").Selected || !access(t, tt, "Asia").Selected || changes != 0 {
		t.Fatalf("rows do not follow the path, or %d changes", changes)
	}
	// A changed label keeps the row and its focus.
	must(t, tt.Focus("Asia"))
	f.finish("", CascaderLevel{Nodes: []CascaderNode{{Value: "aq", Label: "Antarctica"}, {Value: "as", Label: "Asia Minor"}}})
	tt.Frame()
	if !tt.Focused("Asia Minor") || tt.HasText("Europe") {
		t.Fatalf("after the new roots: focus kept %v, texts %q", tt.Focused("Asia Minor"), tt.Texts())
	}
}

func TestCascaderRowsTurnOffUnderTheFocus(t *testing.T) {
	path, changes, f := cascaderPath(), 0, newCascaderFake()
	tt := cascaderTester(t, path, f, true, &changes)
	keys(tt, ui.KeyTab, ui.KeyDown)
	f.finish("", CascaderLevel{Nodes: []CascaderNode{{Value: "eu", Label: "Europe", Disabled: true}, {Value: "as", Label: "Asia"}}})
	keys(tt, ui.KeyRight, ui.KeyEnter)
	if len(path.Peek()) != 0 || len(f.loads) != 0 {
		t.Fatalf("a disabled row chose %v, loaded %v", path.Peek(), f.loads)
	}
	if keys(tt, ui.KeyEscape); tt.HasText("Asia") || !tt.Focused("Place") {
		t.Fatal("the popup lost its keys with the row's focus")
	}
}

func TestCascaderChecks(t *testing.T) {
	level := func([]string) CascaderLevel { return CascaderLevel{} }
	panics(t, "mujica: Cascader needs Level", func() { Cascader(cascaderPath(), CascaderOptions{}) })
	panics(t, `mujica: Cascader "Place" requires non-nil value signal`, func() { Cascader(nil, CascaderOptions{Level: level, Label: "Place"}) })
	show := func(lv CascaderLevel) *ui.Tester {
		return open(t, 400, 300, func() {
			Cascader(cascaderPath(), CascaderOptions{Level: func([]string) CascaderLevel { return lv }, Label: "Place"})
		})
	}
	tt := show(CascaderLevel{Status: CascaderIdle})
	panicsLater(t, tt, "mujica: Cascader level is Idle but Load is nil", func() { _ = tt.Click("Place") })
	tt = show(CascaderLevel{Nodes: []CascaderNode{{Value: "a", Label: "A"}, {Value: "a", Label: "B"}}})
	panicsLater(t, tt, `mujica: Cascader "Place" duplicate key a (keys must be unique)`, func() { _ = tt.Click("Place") })
}

func TestCascaderEmptyLevel(t *testing.T) {
	tt := open(t, 400, 300, func() {
		Cascader(cascaderPath(), CascaderOptions{Level: func([]string) CascaderLevel { return CascaderLevel{} }, Label: "Place"})
	})
	if must(t, tt.Click("Place")); !tt.HasText("Nothing here") {
		t.Fatalf("empty level shows %q", tt.Texts())
	}
}

func TestCascaderSnapshot(t *testing.T) {
	f := newCascaderFake()
	f.finish("eu", CascaderLevel{Nodes: []CascaderNode{{Value: "fr", Label: "France"}}})
	f.finish("eu/fr", CascaderLevel{Nodes: []CascaderNode{{Value: "paris", Label: "Paris", Leaf: true}}})
	snapshot(t, "cascader", 460, 110, func() {
		ui.Row().Style(s.Padding(20), s.Gap(16)).Children(func() {
			Cascader(cascaderPath(), CascaderOptions{Level: f.level, Load: f.load})
			Cascader(cascaderPath("eu", "fr", "paris"), CascaderOptions{Level: f.level, Load: f.load})
		})
	})
}
