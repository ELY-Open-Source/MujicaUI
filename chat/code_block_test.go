package chat

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const codeBlockSample = "// greet the court\nfunc greet(name string) int {\n\treturn len(\"hi \" + name) + 42\n}"

func codeBlockTester(t *testing.T, opts CodeBlockOptions, copies *int, disabled *ui.Signal[bool]) *ui.Tester {
	t.Helper()
	opts.OnCopy = func() { *copies++ }
	return open(t, 400, 300, func() {
		ui.Column().Style(s.Width(360)).Disabled(disabled).Children(func() {
			CodeBlock(codeBlockSample, opts)
		})
	})
}

func TestCodeBlockLabelNumbersAndCopy(t *testing.T) {
	copies, off := 0, ui.NewSignal(false)
	tt := codeBlockTester(t, CodeBlockOptions{Language: "go", LineNumbers: true}, &copies, off)
	for _, s := range []string{"go", "1", "4", "func", "greet", "42"} {
		if !tt.HasText(s) {
			t.Errorf("missing %q in %q", s, tt.Texts())
		}
	}
	if err := tt.Click("Copy code"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != codeBlockSample || copies != 1 {
		t.Fatalf("copied %d, clipboard matches %v", copies, tt.Clipboard() == codeBlockSample)
	}
	if _, ok := tt.Find("Copied"); !ok {
		t.Fatal("no copied confirmation")
	}
}

func TestCodeBlockCollapseAndWrapByKeyboard(t *testing.T) {
	copies, off := 0, ui.NewSignal(false)
	tt := codeBlockTester(t, CodeBlockOptions{Language: "go"}, &copies, off)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if !tt.Focused("Wrap lines") {
		t.Fatal("Tab did not reach the wrap toggle")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if tt.HasText("greet") {
		t.Fatal("collapse left the code built")
	}
	if err := tt.Click("Show 4 lines"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("greet") {
		t.Fatal("expand did not show the code")
	}
}

func TestCodeBlockDisabledBlocksActions(t *testing.T) {
	copies, off := 0, ui.NewSignal(true)
	tt := codeBlockTester(t, CodeBlockOptions{Collapsed: true}, &copies, off)
	_ = tt.Click("Copy code")
	_ = tt.Click("Show 4 lines")
	if copies != 0 || tt.Clipboard() != "" || tt.HasText("greet") {
		t.Fatalf("disabled block acted: copies %d", copies)
	}
}

func TestCodeBlockSnapshot(t *testing.T) {
	snapshot(t, "code_block", 440, 200, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			CodeBlock(codeBlockSample, CodeBlockOptions{Language: "go", LineNumbers: true})
		})
	})
}
