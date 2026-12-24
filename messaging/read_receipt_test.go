package messaging

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/display"
)

func TestReadReceiptStates(t *testing.T) {
	readers := []display.AvatarItem{{ID: "u", Name: "Uika"}, {ID: "m", Name: "Mutsumi"}, {ID: "r", Name: "Umiri"}, {ID: "n", Name: "Nyamu"}}
	state := ui.NewSignal(ReceiptSent)
	tt := mediaOpen(t, 400, 160, func() {
		ui.Column().Style(s.Gap(8), s.Align(s.Start)).Children(func() {
			ReadReceipt(func() ReceiptState { return ReceiptSent }, ReadReceiptOptions{})
			ReadReceipt(func() ReceiptState { return ReceiptDelivered }, ReadReceiptOptions{})
			ReadReceipt(state.Get, ReadReceiptOptions{Readers: func() []display.AvatarItem { return readers }, Max: func() int { return 2 }})
		})
	})
	if _, ok := tt.Find("Read by Uika, Mutsumi, Umiri, Nyamu"); ok || tt.HasText("+2") {
		t.Fatalf("readers before read: %v", tt.Texts())
	}
	state.Set(ReceiptRead)
	tt.Frame()
	for _, text := range []string{"Sent", "Delivered", "Read", "+2"} {
		if !tt.HasText(text) {
			t.Fatalf("no %q in %v", text, tt.Texts())
		}
	}
	if _, ok := tt.Find("Read by Uika, Mutsumi, Umiri, Nyamu"); !ok {
		t.Fatal("readers not named in full")
	}
	mediaPanics(t, "mujica: bad ReadReceipt state 5 or Max 0", func() {
		ReadReceipt(func() ReceiptState { return 5 }, ReadReceiptOptions{})
	})
	mediaPanics(t, "mujica: ReadReceipt requires non-nil state", func() { ReadReceipt(nil, ReadReceiptOptions{}) })
}

func TestReadReceiptSnapshot(t *testing.T) {
	readers := []display.AvatarItem{{ID: "u", Name: "Uika Misumi"}, {ID: "m", Name: "Mutsumi Wakaba"}, {ID: "r", Name: "Umiri Yahata"}, {ID: "n", Name: "Nyamu"}}
	fixed := func(st ReceiptState) func() ReceiptState { return func() ReceiptState { return st } }
	snapshot(t, "read_receipt", 360, 130, func() {
		ui.Column().Style(s.Padding(20), s.Gap(10), s.Align(s.Start)).Children(func() {
			ReadReceipt(fixed(ReceiptSent), ReadReceiptOptions{})
			ReadReceipt(fixed(ReceiptDelivered), ReadReceiptOptions{})
			ReadReceipt(fixed(ReceiptRead), ReadReceiptOptions{Readers: func() []display.AvatarItem { return readers }})
		})
	})
}
