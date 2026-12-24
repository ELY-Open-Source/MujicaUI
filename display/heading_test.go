package display

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestHeadingLevels(t *testing.T) {
	var h [3]ui.Element
	tt := open(t, 400, 400, func() {
		ui.Column().Style(s.Align(s.Start)).Children(func() {
			for i := range h {
				h[i] = Heading("Court", HeadingOptions{Level: i + 1})
			}
		})
	})
	tt.Frame()
	h1, h2, h3 := h[0].LayoutBounds().H, h[1].LayoutBounds().H, h[2].LayoutBounds().H
	if !(h1 > h2 && h2 > h3 && h3 > 0) {
		t.Fatalf("heights %v %v %v not decreasing", h1, h2, h3)
	}
}

func TestHeadingTextScale(t *testing.T) {
	h1, big := scaled(t, func() ui.Element { return Heading("Court", HeadingOptions{}) })
	if h1.H <= 0 || big.H < h1.H*1.8 {
		t.Fatalf("scaled height %v, base %v", big.H, h1.H)
	}
}

func TestHeadingSubtitleAndDivider(t *testing.T) {
	var plain, full ui.Element
	tt := open(t, 400, 300, func() {
		ui.Column().Style(s.Align(s.Start)).Children(func() {
			plain = Heading("Archive", HeadingOptions{Level: 2})
			full = Heading("Ledger", HeadingOptions{Level: 2, Subtitle: fixed("Entries since 1802"), Divider: true})
		})
	})
	tt.Frame()
	if !tt.HasText("Entries since 1802") {
		t.Fatal("subtitle missing")
	}
	if p, f := plain.LayoutBounds().H, full.LayoutBounds().H; f < p+20 {
		t.Fatalf("subtitle and divider add %v DIPs", f-p)
	}
}

func TestHeadingFollowsSignals(t *testing.T) {
	title, sub := ui.NewSignal("Archive"), ui.NewSignal("")
	var e ui.Element
	tt := open(t, 400, 300, func() { e = Heading(title, HeadingOptions{Level: 2, Subtitle: sub.Get}) })
	tt.Frame()
	bare := e.LayoutBounds().H
	title.Set("Ledger")
	sub.Set("Entries since 1802")
	tt.Frame()
	if !tt.HasText("Ledger") || !tt.HasText("Entries since 1802") || tt.HasText("Archive") {
		t.Fatalf("texts %v", tt.Texts())
	}
	sub.Set("")
	tt.Frame()
	if h := e.LayoutBounds().H; h != bare {
		t.Fatalf("an empty subtitle keeps room: %v, want %v", h, bare)
	}
}

func TestHeadingBadLevelPanics(t *testing.T) {
	panics(t, "mujica: Heading Level must be 1, 2 or 3", func() { Heading("x", HeadingOptions{Level: 4}) })
}

func TestHeadingNilTitlePanics(t *testing.T) {
	panics(t, "mujica: Heading requires non-nil title", func() { Heading((*ui.Signal[string])(nil), HeadingOptions{}) })
}

func TestHeadingSnapshot(t *testing.T) {
	snapshot(t, "heading", 420, 260, func() {
		ui.Column().Style(s.Padding(20), s.Gap(16), s.Width(380)).Children(func() {
			Heading("The Grand Hall", HeadingOptions{Subtitle: fixed("Ceremonies of the winter season"), Divider: true})
			Heading("Guest Ledger", HeadingOptions{Level: 2})
			Heading("宫廷礼仪", HeadingOptions{Level: 3, Subtitle: fixed("第三章")})
		})
	})
}
