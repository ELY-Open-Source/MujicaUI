package devtools

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type jsonEditorSeen struct {
	Changed, Valid bool
	Line, Column   int
}

func jsonEditorTester(t *testing.T, text *ui.Signal[string], opts JsonEditorOptions, off bool, last *jsonEditorSeen) *ui.Tester {
	opts.OnCheck = func(valid bool, line, column int) { last.Valid, last.Line, last.Column = valid, line, column }
	return devtoolsTester(t, func() {
		JsonEditor(text, opts).OnChange(func() { last.Changed = true }).Disabled(off)
	}, 600, 460)
}

func TestJsonEditorFormatAndValid(t *testing.T) {
	text := ui.NewSignal(`{"hall":"east","guests":[1,2]}`)
	var r jsonEditorSeen
	tt := jsonEditorTester(t, text, JsonEditorOptions{}, false, &r)
	if !r.Valid || !tt.HasText("Valid JSON") {
		t.Fatalf("valid: %+v", r)
	}
	_ = tt.Click("Format")
	if !r.Changed || text.Peek() != "{\n  \"hall\": \"east\",\n  \"guests\": [\n    1,\n    2\n  ]\n}" {
		t.Fatalf("formatted %q", text.Peek())
	}
}

func TestJsonEditorErrorLocation(t *testing.T) {
	text := ui.NewSignal("{\n  \"hall\": \"east\",\n  \"guests\": [1, 2,]\n}")
	var r jsonEditorSeen
	tt := jsonEditorTester(t, text, JsonEditorOptions{}, false, &r)
	if r.Valid || r.Line != 3 || r.Column != 19 {
		t.Fatalf("location %+v", r)
	}
	if !tt.HasText("   3 | ") || !tt.HasText("                         ^") {
		t.Fatalf("excerpt: %q", tt.Texts())
	}
	_ = tt.Click("Format") // disabled while invalid
	if r.Changed {
		t.Fatal("formatted invalid JSON")
	}
	text.Set("{} {}")
	tt.Frame()
	if r.Valid || r.Line != 1 {
		t.Fatalf("trailing value: %+v", r)
	}
}

func TestJsonEditorTypingAndDisabled(t *testing.T) {
	text := ui.NewSignal("")
	var r jsonEditorSeen
	tt := jsonEditorTester(t, text, JsonEditorOptions{}, false, &r)
	if r.Valid {
		t.Fatal("empty text is valid")
	}
	tt.Key(0, ui.KeyTab) // Format is disabled while invalid
	tt.Type(`[true]`)
	if !r.Valid || !r.Changed || text.Peek() != "[true]" {
		t.Fatalf("typed %q valid %v", text.Peek(), r.Valid)
	}
	tt = jsonEditorTester(t, text, JsonEditorOptions{}, true, &r)
	tt.Key(0, ui.KeyTab)
	tt.Type("x")
	if text.Peek() != "[true]" {
		t.Fatalf("disabled edited: %q", text.Peek())
	}
}

func TestJsonEditorSnapshot(t *testing.T) {
	snapshot(t, "json_editor", 560, 360, func() {
		text := ui.NewSignal("{\n  \"hall\": \"east wing\",\n  \"guests\": [1, 2,]\n}")
		ui.Column().Style(s.Padding(16)).Children(func() { JsonEditor(text, JsonEditorOptions{MinHeight: 120}) })
	})
}

func TestJsonEditorRejectsTrailingDelimiter(t *testing.T) {
	for _, src := range []string{"{} ]", "1 }", "true ]"} {
		text := ui.NewSignal(src)
		var r jsonEditorSeen
		jsonEditorTester(t, text, JsonEditorOptions{}, false, &r)
		if r.Valid {
			t.Fatalf("accepted trailing delimiter: %q", src)
		}
	}
}

func TestJsonEditorHeightBounds(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("reversed heights accepted")
		}
	}()
	text := ui.NewSignal("{}")
	var r jsonEditorSeen
	jsonEditorTester(t, text, JsonEditorOptions{MinHeight: 300, MaxHeight: 100}, false, &r)
}

func TestJsonEditorAncestorDisabledFormat(t *testing.T) {
	text := ui.NewSignal(`{"a":1}`)
	disabled := ui.NewSignal(false)
	tt := devtoolsTester(t, func() {
		ui.Column().Disabled(disabled.Get).Children(func() { JsonEditor(text, JsonEditorOptions{}) })
	}, 600, 460)
	tt.Key(0, ui.KeyTab)
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	_ = tt.Click("JSON")
	tt.Type("x")
	if text.Peek() != `{"a":1}` {
		t.Fatal("disabled editor changed")
	}
}

func TestJsonEditorTrailingValueLocation(t *testing.T) {
	text := ui.NewSignal("{}\n{}")
	var result jsonEditorSeen
	jsonEditorTester(t, text, JsonEditorOptions{}, false, &result)
	if result.Valid || result.Line != 2 || result.Column != 1 {
		t.Fatalf("trailing value at %d:%d", result.Line, result.Column)
	}
}

func TestJsonEditorPreservesLargeNumbers(t *testing.T) {
	text := ui.NewSignal(`{"value":1e309}`)
	var result jsonEditorSeen
	tt := jsonEditorTester(t, text, JsonEditorOptions{}, false, &result)
	if !result.Valid {
		t.Fatal("valid large JSON number rejected")
	}
	_ = tt.Click("Format")
	if text.Peek() != "{\n  \"value\": 1e309\n}" {
		t.Fatal("large number changed by formatting")
	}
}
