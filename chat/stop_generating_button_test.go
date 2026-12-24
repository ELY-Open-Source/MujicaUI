package chat

import (
	"runtime"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func chatMod() ui.Modifiers {
	if runtime.GOOS == "darwin" {
		return ui.Cmd
	}
	return ui.Ctrl
}

func TestStopGeneratingButtonClickAndShortcut(t *testing.T) {
	generating, stops := ui.NewSignal(true), 0
	tt := open(t, 400, 120, func() {
		StopGeneratingButton(func() {
			stops++
			generating.Set(false)
		}, StopGeneratingButtonOptions{Generating: generating.Get})
	})
	if err := tt.Click("Stop generating"); err != nil {
		t.Fatal(err)
	}
	if stops != 1 || tt.HasText("Stop generating") {
		t.Fatalf("stops %d, still shown %v", stops, tt.HasText("Stop generating"))
	}
	generating.Set(true)
	tt.Frame()
	tt.Key(chatMod(), ui.KeyPeriod)
	if stops != 2 {
		t.Fatalf("shortcut stops %d", stops)
	}
	tt.Key(chatMod(), ui.KeyPeriod)
	if stops != 2 {
		t.Fatal("shortcut acted while hidden")
	}
}

func TestStopGeneratingButtonDisabled(t *testing.T) {
	stops := 0
	tt := open(t, 400, 120, func() {
		StopGeneratingButton(func() { stops++ }, StopGeneratingButtonOptions{Generating: func() bool { return true }}).Disabled(true)
	})
	_ = tt.Click("Stop generating")
	tt.Key(chatMod(), ui.KeyPeriod)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if stops != 0 {
		t.Fatalf("disabled button stopped %d times", stops)
	}
}

func TestStopGeneratingButtonSnapshot(t *testing.T) {
	snapshot(t, "stop_generating_button", 300, 70, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			StopGeneratingButton(func() {}, StopGeneratingButtonOptions{Generating: func() bool { return true }})
		})
	})
}
