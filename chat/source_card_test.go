package chat

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSourceCardOpensAndLights(t *testing.T) {
	var st CitationState
	opened, off := 0, ui.NewSignal(false)
	var bg []byte
	tt := open(t, 400, 200, func() {
		ui.Column().Style(s.Padding(16), s.Width(360)).Disabled(off).Children(func() {
			SourceCard(1, sourcesSample[0], &st, func() { opened++ })
		})
	})
	for _, want := range []string{"[1]", "example.com", "2025-05-04", "The Palace of Versailles", "Seat of the court from 1682."} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %q", want, tt.Texts())
		}
	}
	bg = encode(t, tt.Image())
	_ = tt.Click("Open The Palace of Versailles")
	tt.Key(0, ui.KeyEnter)
	if opened != 2 {
		t.Fatalf("opened %d", opened)
	}
	st.Active.Set(1)
	tt.MoveTo(ui.Point{X: 390, Y: 190})
	tt.Frame()
	if string(encode(t, tt.Image())) == string(bg) {
		t.Fatal("active card does not light up")
	}
	off.Set(true)
	tt.Frame()
	_ = tt.Click("Open The Palace of Versailles")
	if opened != 2 {
		t.Fatal("disabled card opened")
	}
}

func TestSourceCardNeedsURL(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic without a URL")
		}
	}()
	var st CitationState
	render(func() { SourceCard(1, Source{Title: "x"}, &st, func() {}) })
}

func TestSourceCardSnapshot(t *testing.T) {
	var st CitationState
	st.Active.Set(2)
	snapshot(t, "source_card", 400, 260, func() {
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			SourceCard(1, sourcesSample[0], &st, func() {})
			SourceCard(2, sourcesSample[1], &st, func() {})
		})
	})
}
