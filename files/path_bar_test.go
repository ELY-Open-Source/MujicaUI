package files

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func pathBarTester(t *testing.T, p *ui.Signal[string], opts PathBarOptions, disabled bool, w int, went *[]string) *ui.Tester {
	return show(t, float32(w+20), 300, func() {
		ui.Row().Style(s.Width(float32(w))).Children(func() {
			PathBar(p, func(to string) {
				*went = append(*went, to)
				p.Set(to)
			}, opts).Disabled(disabled)
		})
	})
}

func TestPathSegments(t *testing.T) {
	segs := pathSegments("/Users/ada/court", "/", "Disk")
	want := []pathSegment{{"Disk", "/"}, {"Users", "/Users"}, {"ada", "/Users/ada"}, {"court", "/Users/ada/court"}}
	if len(segs) != 4 || segs[0] != want[0] || segs[3] != want[3] {
		t.Fatalf("segments %v", segs)
	}
	if s := pathSegments(`C:\Court\Seals`, `\`, ""); len(s) != 3 || s[2].path != `C:\Court\Seals` {
		t.Fatalf("windows segments %v", s)
	}
}

func TestPathBarClickNavigates(t *testing.T) {
	p := ui.NewSignal("/Users/ada/court/seals")
	var went []string
	tt := pathBarTester(t, p, PathBarOptions{}, false, 600, &went)
	if err := tt.Click("ada"); err != nil {
		t.Fatal(err)
	}
	if len(went) != 1 || went[0] != "/Users/ada" || tt.HasText("seals") {
		t.Fatalf("went %v", went)
	}
	if err := tt.Click("/"); err != nil {
		t.Fatal(err)
	}
	if went[1] != "/" {
		t.Fatalf("root went %v", went)
	}
}

func TestPathBarFoldsMiddle(t *testing.T) {
	p := ui.NewSignal("/Users/ada/chronicles/of/the/royal/court/seals")
	var went []string
	tt := pathBarTester(t, p, PathBarOptions{RootLabel: "Disk"}, false, 300, &went)
	if !tt.HasText("Disk") || !tt.HasText("seals") || tt.HasText("chronicles") {
		t.Fatalf("narrow bar shows %q", tt.Texts())
	}
	// The fold follows the width of the first layout.
	tt.Frame()
	if err := tt.Click("Hidden folders"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("chronicles"); err != nil {
		t.Fatal(err)
	}
	if len(went) != 1 || went[0] != "/Users/ada/chronicles" {
		t.Fatalf("went %v", went)
	}
	if !tt.HasText("chronicles") {
		t.Fatal("shorter path still folded")
	}
}

func TestPathBarKeyboardAndDisabled(t *testing.T) {
	p := ui.NewSignal("/a/b/c")
	var went []string
	tt := pathBarTester(t, p, PathBarOptions{}, false, 600, &went)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if len(went) != 1 || went[0] != "/a" {
		t.Fatalf("keyboard went %v", went)
	}
	p.Set("/a/b/c")
	went = nil
	tt = pathBarTester(t, p, PathBarOptions{}, true, 600, &went)
	_ = tt.Click("a")
	if len(went) != 0 {
		t.Fatal("disabled bar navigated")
	}
}

func TestPathBarSnapshot(t *testing.T) {
	snapshot(t, "path_bar", 460, 110, func() {
		none := func(string) {}
		ui.Column().Style(s.Padding(12), s.Gap(12)).Children(func() {
			PathBar("/Users/ada/court/seals", none, PathBarOptions{RootLabel: "Disk"})
			ui.Row().Style(s.Width(300)).Children(func() {
				PathBar("/Users/ada/chronicles/of/the/royal/court/seals", none, PathBarOptions{RootLabel: "Disk"})
			})
		})
	})
}
