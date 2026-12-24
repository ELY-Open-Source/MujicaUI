package chat

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCapabilityCardsExample(t *testing.T) {
	got := ""
	tt := open(t, 900, 400, func() { CapabilityCards(chatCards(), func(ex string) { got = ex }, CapabilityCardsOptions{}) })
	if !tt.HasText("Banquets, seating and schedules.") {
		t.Fatal("description missing")
	}
	if err := tt.Click("“Plan a ball for 200 guests”"); err != nil {
		t.Fatal(err)
	}
	if got != "Plan a ball for 200 guests" {
		t.Fatalf("example %q", got)
	}
	// Tab moves from the clicked example to the next card's.
	got = ""
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if got != "Explain the minuet" {
		t.Fatalf("keys chose %q", got)
	}
}

func TestCapabilityCardsColumnsAndDisabled(t *testing.T) {
	got := ""
	var cards ui.Element
	tt := open(t, 900, 600, func() {
		cards = CapabilityCards(chatCards(), func(ex string) { got = ex }, CapabilityCardsOptions{Columns: 1}).Disabled(true)
	})
	_ = tt.Click("“Explain the minuet”")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if got != "" {
		t.Fatalf("disabled cards chose %q", got)
	}
	a, _ := tt.Find("Write")
	b, _ := tt.Find("Plan")
	if b.Y <= a.Y || !cards.Valid() {
		t.Fatalf("one column should stack cards: %v %v", a, b)
	}
}

func TestCapabilityCardsNeedTitles(t *testing.T) {
	mustPanic(t, "mujica: CapabilityCard needs a Title", func() {
		render(func() { CapabilityCards([]CapabilityCard{{}}, func(string) {}, CapabilityCardsOptions{}) })
	})
}

func TestCapabilityCardsSnapshot(t *testing.T) {
	snapshot(t, "capability_cards", 860, 200, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { CapabilityCards(chatCards(), func(string) {}, CapabilityCardsOptions{}) })
	})
}
