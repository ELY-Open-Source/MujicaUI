package snaptest

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// useDir points the goldens at a folder of the test.
func useDir(t *testing.T) {
	old := dir
	dir = t.TempDir()
	t.Cleanup(func() { dir, *update = old, false })
}

func TestRunWritesAndComparesBothAppearances(t *testing.T) {
	useDir(t)
	on := ui.NewSignal(false)
	view := func() {
		ui.Box().Style(s.Size(40, 40), s.Background(s.Palette.Background))
		ui.Button("Go").OnClick(func() { on.Set(true) })
	}
	click := func(tt *ui.Tester) {
		if err := tt.Click("Go"); err != nil {
			t.Fatal(err)
		}
	}
	*update = true
	Run(t, "box", 80, 90, view, click)
	*update = false
	if !on.Peek() {
		t.Fatal("drive did not run")
	}
	Run(t, "box", 80, 90, view, click)
	light, err := os.ReadFile(filepath.Join(dir, "box-light.png"))
	if err != nil {
		t.Fatal(err)
	}
	dark, err := os.ReadFile(filepath.Join(dir, "box-dark.png"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(light, dark) {
		t.Fatal("light and dark are one picture")
	}
}

func TestCompareRefusesAMissingAndAnotherPicture(t *testing.T) {
	useDir(t)
	path := filepath.Join(dir, "a.png")
	if err := compare(path, []byte("a")); err == nil || !strings.Contains(err.Error(), "run go test -update") {
		t.Fatalf("missing golden: %v", err)
	}
	*update = true
	if err := compare(path, []byte("a")); err != nil {
		t.Fatal(err)
	}
	*update = false
	if err := compare(path, []byte("a")); err != nil {
		t.Fatalf("same picture: %v", err)
	}
	if err := compare(path, []byte("b")); err == nil || !strings.Contains(err.Error(), "differs") {
		t.Fatalf("another picture: %v", err)
	}
	if got, err := os.ReadFile(path + ".got.png"); err != nil || string(got) != "b" {
		t.Fatalf("got.png holds %q, %v", got, err)
	}
}

func TestCaptureReportsWhatMyGoCannotFollow(t *testing.T) {
	n := ui.NewSignal(0)
	list := ui.NewStore([]int{1, 2})
	for want, view := range map[string]func(){
		"Untracked":     func() { n.Get() },
		"OwnedWrites":   func() { n.Set(n.Peek() + 1) },
		"StaticEffects": func() { ui.Effect(func() {}) },
		"StoreWrites": func() {
			first := list.Field(func(l *[]int) *int { return &(*l)[0] })
			ui.Text(func() string { return strings.Repeat("x", first.Get()) })
			ui.Button("Go").OnClick(func() {
				list.Peek()[0]++
				list.Update(func(*[]int) {})
			})
		},
	} {
		var drive func(*ui.Tester)
		if want == "StoreWrites" {
			drive = func(tt *ui.Tester) {
				if err := tt.Click("Go"); err != nil {
					t.Fatal(err)
				}
			}
		}
		_, err := capture(80, 80, false, view, drive)
		if err == nil || !strings.HasPrefix(err.Error(), want+": ") || !strings.Contains(err.Error(), "snaptest_test.go") {
			t.Errorf("%s: got %v", want, err)
		}
	}
	if _, err := capture(80, 80, false, func() { ui.Text("still") }, nil); err != nil {
		t.Errorf("a clean view: %v", err)
	}
}

func TestCaptureHasNoMotionFromTheFirstFrame(t *testing.T) {
	var reduce []bool
	if _, err := capture(40, 40, false, func() {
		ui.Box().Style(s.Size(10, 10)).Draw(func(p *ui.Painter, _ ui.Rect) { reduce = append(reduce, p.ReduceMotion()) })
	}, nil); err != nil {
		t.Fatal(err)
	}
	if len(reduce) == 0 || !reduce[0] {
		t.Fatalf("reduced motion by frame: %v", reduce)
	}
}
