package input

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func TestTextAreaNewlinesAndSubmit(t *testing.T) {
	text, submits, changes := ui.NewSignal(""), 0, 0
	tt := open(t, 400, 300, func() {
		root, _ := TextArea(text, TextAreaOptions{Label: "Notes", OnSubmit: func() { submits++ }})
		root.OnChange(func() { changes++ })
	})
	must(t, tt.Click("Notes"))
	tt.Type("one")
	tt.Key(0, ui.KeyEnter)
	tt.Type("two")
	if text.Peek() != "one\ntwo" || submits != 0 || changes != 3 {
		t.Fatalf("value %q submits %d changes %d", text.Peek(), submits, changes)
	}
	tt.Key(ui.Cmd, ui.KeyEnter)
	if submits != 1 || text.Peek() != "one\ntwo" {
		t.Fatalf("Cmd+Enter: value %q submits %d", text.Peek(), submits)
	}
	text.Set("three")
	tt.Frame()
	if got := access(t, tt, "Notes").Value; got != "three" || changes != 3 {
		t.Fatalf("set from outside: shows %q, changes %d", got, changes)
	}
}

func TestTextAreaCustomSubmitKey(t *testing.T) {
	text, submits := ui.NewSignal(""), 0
	tt := open(t, 400, 300, func() {
		TextArea(text, TextAreaOptions{Label: "Chat", SubmitKey: ui.KeyEnter, SubmitMods: ui.Ctrl | ui.Shift, OnSubmit: func() { submits++ }})
	})
	must(t, tt.Click("Chat"))
	tt.Type("hi")
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyEnter)
	if submits != 1 {
		t.Fatalf("submits %d", submits)
	}
}

func TestTextAreaKeysComeFirst(t *testing.T) {
	text, submits, taken := ui.NewSignal(""), 0, false
	tt := open(t, 400, 300, func() {
		TextArea(text, TextAreaOptions{Label: "Chat", SubmitKey: ui.KeyEnter, OnSubmit: func() { submits++ },
			Keys: func(ui.TextKey) bool { return taken }})
	})
	must(t, tt.Click("Chat"))
	tt.Key(0, ui.KeyEnter)
	taken = true
	tt.Key(0, ui.KeyEnter)
	if submits != 1 || text.Peek() != "" {
		t.Fatalf("submits %d value %q", submits, text.Peek())
	}
}

func TestTextAreaHeightsAndCount(t *testing.T) {
	text, limit := ui.NewSignal(strings.Repeat("line\n", 40)+"end"), ui.NewSignal(100)
	tt := open(t, 400, 400, func() {
		ui.Column().Style(s.Align(s.Start), s.Width(300)).Children(func() {
			TextArea(text, TextAreaOptions{Label: "Log", MinHeight: 60, MaxHeight: 120, MaxLength: limit.Get})
		})
	})
	height := func() float32 { return access(t, tt, "Log").Bounds.H }
	if h := height(); h != 120 {
		t.Fatalf("height %v, want the 120 cap", h)
	}
	if !tt.HasText("203 of 100 characters") || !tt.HasText("103 characters over the limit") {
		t.Fatalf("count missing: %q", tt.Texts())
	}
	text.Set("ok")
	tt.Frame()
	if h := height(); h < 60 || h >= 120 || !tt.HasText("2 of 100 characters") {
		t.Fatalf("height %v texts %q", h, tt.Texts())
	}
	limit.Set(1)
	tt.Frame()
	if !tt.HasText("2 of 1 characters") || !tt.HasText("1 characters over the limit") {
		t.Fatalf("a new limit does not show: %q", tt.Texts())
	}
	limit.Set(0)
	tt.Frame()
	if tt.HasText("characters") {
		t.Fatalf("without a limit the count stays: %q", tt.Texts())
	}
}

func TestTextAreaBadOptionsPanic(t *testing.T) {
	area := func(opts TextAreaOptions) func() { return func() { TextArea(ui.NewSignal(""), opts) } }
	const heights, negative = "mujica: TextArea needs 0 <= MinHeight <= MaxHeight", "mujica: TextArea MaxLength is negative"
	panics(t, heights, area(TextAreaOptions{MinHeight: 100, MaxHeight: 50}))
	panics(t, heights, area(TextAreaOptions{MinHeight: -1}))
	panics(t, negative, area(TextAreaOptions{MaxLength: fixed(-1)}))
	limit := ui.NewSignal(5)
	tt := ui.NewTester(func() { core.Use(nil, area(TextAreaOptions{MaxLength: limit.Get})) }, 300, 200)
	panicsLater(t, tt, negative, func() { limit.Set(-1) })
}

func TestTextAreaSnapshot(t *testing.T) {
	snapshot(t, "text_area", 420, 360, func() {
		ui.Column().Style(s.Padding(24), s.Gap(12), s.Width(360)).Children(func() {
			TextArea(ui.NewSignal(""), TextAreaOptions{Label: "A", Placeholder: "Write a dedication…"})
			TextArea(ui.NewSignal("Les lys d’or sur fond d’azur.\nUne cour, un bal, un serment."), TextAreaOptions{Label: "B", MaxLength: fixed(120)})
			TextArea(ui.NewSignal("Trop long"), TextAreaOptions{Label: "E", MinHeight: 40, MaxLength: fixed(5)})
		})
	})
}
