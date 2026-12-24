package snaptest

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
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
	if _, err := capture(80, 80, false, func() { n.Get() }, nil); err == nil || !strings.HasPrefix(err.Error(), "Untracked: ") {
		t.Errorf("a dirty view: %v", err)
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

func TestOpenHandsOnSettingsAndOptions(t *testing.T) {
	closed := false
	t.Run("window", func(t *testing.T) {
		tt := Open(t, 200, 100, core.Settings{Locale: core.ZhCN}, ui.TesterOptions{Dark: true}, func() {
			ui.OnCleanup(func() { closed = true })
			ui.Text(core.Msg("loading"))
			ui.Text(func() string {
				if core.Resolved().Dark {
					return "dark"
				}
				return "light"
			})
		})
		if !tt.HasText("加载中") || !tt.HasExactText("dark") {
			t.Errorf("texts %q", tt.Texts())
		}
		if closed {
			t.Error("closed before the test ends")
		}
	})
	if !closed {
		t.Error("the window outlives its test")
	}
}

// TestOpenFailsOnAReport runs itself again, as that run must fail.
func TestOpenFailsOnAReport(t *testing.T) {
	const child = "MUJICA_DIRTY_VIEW"
	if os.Getenv(child) != "" {
		n := ui.NewSignal(0)
		Open(t, 100, 100, core.Settings{}, ui.TesterOptions{}, func() { n.Get() })
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
	cmd.Env = append(os.Environ(), child+"=1")
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "--- FAIL: "+t.Name()) || !strings.Contains(string(out), "Untracked: ") {
		t.Errorf("a dirty view: %v\n%s", err, out)
	}
}
