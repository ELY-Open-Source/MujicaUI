package core

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/internal/reports"
)

// open shows view in a window, whose reports must be empty as the test ends.
func open(t *testing.T, w, h float32, view func()) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(view, w, h)
	t.Cleanup(func() {
		clean(t, tt)
		tt.Close()
	})
	return tt
}

// clean fails t on what MyGo reported of tt's view.
func clean(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if err := reports.Of(tt); err != nil {
		t.Error(err)
	}
}

// panics fails t unless fn panics with want.
func panics(t *testing.T, want string, fn func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if got := recover(); got != want {
			t.Errorf("panic %v, want %q", got, want)
		}
	}()
	fn()
}

// apart runs the test in a process of its own, ended after half a minute, and reports whether this is that process.
func apart(t *testing.T) bool {
	t.Helper()
	const child = "MUJICA_APART"
	if os.Getenv(child) != "" {
		return true
	}
	cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v", "-test.timeout=30s")
	cmd.Env = append(os.Environ(), child+"=1")
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "--- PASS: "+t.Name()) {
		t.Fatalf("%v\n%s", err, out)
	}
	return false
}

func click(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}

func focus(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Focus(label); err != nil {
		t.Fatal(err)
	}
}
