package git

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func stashSample() []Stash {
	return []Stash{
		{Ref: "stash@{0}", Message: "WIP on main: graph lanes", Branch: "main"},
		{Ref: "stash@{1}", Message: "Experiment with blame colors", Branch: "fix/blame"},
	}
}

func TestStashListActions(t *testing.T) {
	var acted [][2]string
	selected, changed := ui.NewSignal(""), 0
	tt := show(t, 700, 240, func() {
		StashList(selected, stashSample(), StashListOptions{OnAction: func(a, item string) {
			acted = append(acted, [2]string{a, item})
		}}).Style(s.Height(200)).OnChange(func() { changed++ })
	})
	r, _ := tt.Find("Experiment with blame colors")
	y := r.Y + r.H/2
	// Apply, Pop and Drop sit at the right end, 28 DIPs each.
	for _, x := range []float32{700 - 90, 700 - 60, 700 - 30} {
		tt.ClickAt(ui.Point{X: x, Y: y})
	}
	_ = tt.Click("Experiment with blame colors")
	if selected.Peek() != "stash@{1}" || changed == 0 {
		t.Fatalf("selected %q changed %d", selected.Peek(), changed)
	}
	want := [][2]string{{"apply", "stash@{1}"}, {"pop", "stash@{1}"}, {"drop", "stash@{1}"}}
	if len(acted) != 3 || acted[0] != want[0] || acted[1] != want[1] || acted[2] != want[2] {
		t.Fatalf("actions %q", acted)
	}
	for _, name := range []string{"Apply", "Pop", "Drop"} {
		if _, ok := tt.Find(name); !ok {
			t.Errorf("no %s button", name)
		}
	}
}

func TestStashListEmptyAndInvalid(t *testing.T) {
	tt := snaptest.Open(t, 400, 200, core.Settings{Locale: core.ZhCN}, ui.TesterOptions{}, func() {
		StashList(ui.NewSignal(""), []Stash(nil), StashListOptions{})
	})
	if !tt.HasText("没有贮藏") {
		t.Fatalf("empty: %q", tt.Texts())
	}
	defer func() {
		if recover() == nil {
			t.Fatal("no panic")
		}
	}()
	render(func() {
		StashList(ui.NewSignal(""), []Stash{{Message: "x"}}, StashListOptions{}).Style(s.Height(100))
	})
}

func TestStashListSnapshot(t *testing.T) {
	snapshot(t, "stash_list", 640, 140, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			StashList(ui.NewSignal(""), stashSample(), StashListOptions{}).Style(s.Height(100))
		})
	})
}
