package code

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
)

var codeViewerSample = []string{
	"package court",
	"",
	"// Seal stamps a decree.",
	"func Seal(d string) int {",
	"\tif d == \"\" {",
	"\t\treturn 0",
	"\t}",
	"\treturn 42",
	"}",
}

func codeViewerState() *ui.Signal[CodeViewerState] {
	return ui.NewSignalFunc(CodeViewerState{Line: -1}, nil)
}

func codeViewerTester(t *testing.T, lines []string, st *ui.Signal[CodeViewerState], disabled bool, changes ...*int) *ui.Tester {
	t.Helper()
	return open(t, 520, 420, func() {
		v := CodeViewer(lines, st, CodeViewerOptions{Language: func() string { return "go" }, Label: "Source"})
		v.Style(s.Height(400)).Disabled(disabled)
		for _, n := range changes {
			v.OnChange(func() { *n++ })
		}
	})
}

func TestCodeViewerFoldRanges(t *testing.T) {
	ends := codeViewerFolds(codeViewerSample, nil)
	if ends[3] != 7 || ends[4] != 5 || ends[0] != 0 || ends[8] != 8 {
		t.Fatalf("fold ends %v", ends)
	}
}

func TestCodeViewerFoldsAndNumbers(t *testing.T) {
	st := codeViewerState()
	tt := codeViewerTester(t, codeViewerSample, st, false)
	if !tt.HasText("9") || !tt.HasText("\treturn 42") {
		t.Fatalf("texts %q", tt.Texts())
	}
	if err := tt.Click("Fold line 4"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("\treturn 42") || !tt.HasText("}") || !slices.Equal(st.Peek().Folded, []int{3}) || tt.HasText("\treturn 0") {
		t.Fatalf("fold kept %v: %q", st.Peek().Folded, tt.Texts())
	}
	if err := tt.Click("Unfold line 4"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("\treturn 42") || !tt.HasText("\treturn 0") || len(st.Peek().Folded) != 0 {
		t.Fatalf("unfold shows %q", tt.Texts())
	}
}

func TestCodeViewerKeysCurrentLineAndCopy(t *testing.T) {
	st := codeViewerState()
	tt := codeViewerTester(t, codeViewerSample, st, false)
	for !tt.Focused("Source") {
		tt.Key(0, ui.KeyTab)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(ui.Shift, ui.KeyDown)
	tt.Key(ui.Shift, ui.KeyDown)
	tt.Key(ui.Cmd, ui.KeyC)
	if want := "package court\n\n// Seal stamps a decree."; tt.Clipboard() != want {
		t.Fatalf("copied %q", tt.Clipboard())
	}
	tt.Key(0, ui.KeyDown)
	if st.Peek().Line != 3 {
		t.Fatalf("current line %d, want 3", st.Peek().Line)
	}
	tt.Key(0, ui.KeyLeft)
	if !slices.Equal(st.Peek().Folded, []int{3}) || tt.HasText("\treturn 42") {
		t.Fatal("Left did not fold the block")
	}
	tt.Key(0, ui.KeyRight)
	if len(st.Peek().Folded) != 0 || !tt.HasText("\treturn 42") {
		t.Fatal("Right did not unfold the block")
	}
}

func TestCodeViewerGoToOpensFold(t *testing.T) {
	st := codeViewerState()
	tt := codeViewerTester(t, codeViewerSample, st, false)
	_ = tt.Click("Fold line 4")
	goTo(st, 7)
	tt.Frame()
	if got := st.Peek(); got.Line != 7 || len(got.Folded) != 0 || !slices.Equal(got.Selection, []int{7}) || !tt.HasText("\treturn 42") {
		t.Fatalf("going to line 7 gave %+v", got)
	}
}

func TestCodeViewerHighlightColors(t *testing.T) {
	open(t, 10, 10, func() {
		k := core.Tokens()
		kw, str := CodeTokenColor(k, internal.TokKeyword), CodeTokenColor(k, internal.TokString)
		if kw != k.AccentText || str != k.Success {
			t.Errorf("keyword %v string %v", kw, str)
		}
	})
}

func TestCodeViewerHundredThousandLines(t *testing.T) {
	lines := make([]string, 100_000)
	for i := range lines {
		lines[i] = fmt.Sprintf("x%d := %d // line", i, i)
	}
	st := codeViewerState()
	tt := codeViewerTester(t, lines, st, false)
	rows := 0
	for _, t := range tt.Texts() {
		if strings.HasPrefix(t, "x") {
			rows++
		}
	}
	if rows == 0 || rows > 40 {
		t.Fatalf("built %d rows of 100000", rows)
	}
	goTo(st, 99_998)
	tt.Frame()
	if !tt.HasText("x99998 := 99998 // line") {
		t.Fatal("GoTo did not scroll to the end")
	}
}

func TestCodeViewerDisabledFold(t *testing.T) {
	st := codeViewerState()
	tt := codeViewerTester(t, codeViewerSample, st, true)
	_ = tt.Click("Fold line 4")
	if len(st.Peek().Folded) != 0 || !tt.HasText("\treturn 42") {
		t.Fatal("disabled viewer folded")
	}
}

// goTo sets the current line as an app does.
func goTo(st *ui.Signal[CodeViewerState], line int) {
	v := st.Peek()
	v.Line = line
	st.Set(v)
}

func TestCodeViewerReportsUserChanges(t *testing.T) {
	st, n := codeViewerState(), 0
	tt := codeViewerTester(t, codeViewerSample, st, false, &n)
	goTo(st, 2)
	tt.Frame()
	if n != 0 {
		t.Fatalf("the app's Set reported %d changes", n)
	}
	if err := tt.Click("Fold line 4"); err != nil || n != 1 {
		t.Fatalf("fold reported %d changes (%v)", n, err)
	}
	for !tt.Focused("Source") {
		tt.Key(0, ui.KeyTab)
	}
	tt.Key(0, ui.KeyDown)
	if n != 2 || st.Peek().Line != 3 {
		t.Fatalf("Down reported %d changes, line %d", n, st.Peek().Line)
	}
}

func TestCodeViewerFollowsAndScrolls(t *testing.T) {
	lines := minimapLines(500)
	st := codeViewerState()
	tt := codeViewerTester(t, lines, st, false)
	tt.Frame()
	if got := st.Peek(); got.Top != 0 || got.Visible < 2 || got.Visible > 40 {
		t.Fatalf("in view %d from %d", got.Visible, got.Top)
	}
	v := st.Peek()
	v.Top = 200
	st.Set(v)
	tt.Frame()
	tt.Frame()
	if got := st.Peek(); got.Top != 200 || !tt.HasText("\tvalue200 := compute(200) // note") {
		t.Fatalf("Top scrolled to %d", got.Top)
	}
	tt.Scroll(ui.Point{X: 200, Y: 200}, 0, 400)
	tt.Frame()
	if got := st.Peek(); got.Top <= 200 {
		t.Fatalf("the user's scroll left Top at %d", got.Top)
	}
}

func TestCodeViewerSnapshot(t *testing.T) {
	st := codeViewerState()
	goTo(st, 5)
	snapshot(t, "code_viewer", 480, 300, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			CodeViewer(codeViewerSample, st, CodeViewerOptions{Language: func() string { return "go" }}).Style(s.Height(276))
		})
	})
}
