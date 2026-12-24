package display

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestTextSelectAndCopy(t *testing.T) {
	tt := open(t, 300, 100, func() { Text("ID-4821", TextOptions{Selectable: true}) })
	must(t, tt.Click("ID-4821"))
	tt.Command("selectAll")
	tt.Command("copy")
	if got := tt.Clipboard(); got != "ID-4821" {
		t.Fatalf("clipboard %q", got)
	}
}

func TestTextSelectableTakesTab(t *testing.T) {
	tt := open(t, 300, 100, func() { Text("ID-4821", TextOptions{Selectable: true}) })
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("ID-4821") {
		t.Fatal("selectable text not in Tab order")
	}
	tt.Command("selectAll")
	tt.Command("copy")
	if got := tt.Clipboard(); got != "ID-4821" {
		t.Fatalf("clipboard %q", got)
	}
}

func TestTextNotSelectableByDefault(t *testing.T) {
	tt := open(t, 300, 100, func() { Text("plain", TextOptions{}) })
	_ = tt.Click("plain")
	tt.Command("selectAll")
	tt.Command("copy")
	if got := tt.Clipboard(); got != "" {
		t.Fatalf("clipboard %q, want empty", got)
	}
}

func TestTextMaxLinesCuts(t *testing.T) {
	long := "The court gathers in the hall of mirrors while candles burn low and the music fades away."
	var free, one, two ui.Element
	tt := open(t, 300, 400, func() {
		ui.Column().Style(s.Width(120)).Children(func() {
			free = Text(long, TextOptions{})
			one = Text(long, TextOptions{MaxLines: 1})
			two = Text(long, TextOptions{MaxLines: 2})
		})
	})
	tt.Frame()
	f, o, w := free.LayoutBounds().H, one.LayoutBounds().H, two.LayoutBounds().H
	if o <= 0 || f < o*3 || w != o*2 {
		t.Fatalf("free %v, one line %v, two %v", f, o, w)
	}
}

func TestTextFollowsSignal(t *testing.T) {
	text := ui.NewSignal("before")
	tt := open(t, 300, 100, func() { Text(text, TextOptions{}) })
	text.Set("after")
	tt.Frame()
	if !tt.HasExactText("after") || tt.HasText("before") {
		t.Fatalf("texts %v", tt.Texts())
	}
}

func TestTextPanics(t *testing.T) {
	panics(t, "mujica: Text MaxLines must not be negative", func() { Text("x", TextOptions{MaxLines: -1}) })
	panics(t, "mujica: Text requires non-nil text", func() { Text((func() string)(nil), TextOptions{}) })
}

func TestTextSnapshot(t *testing.T) {
	snapshot(t, "text", 420, 280, func() {
		name := ui.NewSignal("Coronation.md")
		ui.Column().Style(s.Padding(20), s.Gap(12), s.Width(380)).Children(func() {
			Text("Velvet curtains fall over the long gallery, and every candle leans toward the open door.", TextOptions{})
			Text("A single line that is far too long to fit and so ends in an ellipsis.", TextOptions{MaxLines: 1})
			Text("Selectable: ID-4821", TextOptions{Selectable: true})
			EditableText(name, EditableTextOptions{Error: fixed("The name is already taken.")})
			EditableText(name, EditableTextOptions{Saving: fixed(true)})
		})
	})
}
