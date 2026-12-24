package chart

import (
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDrawingToolbarShortcutsLockAndDisabled(t *testing.T) {
	d := DrawingTools{}
	disabled := ui.NewSignal(false)
	changes := 0
	tt := ui.NewTester(used(func() {
		ui.Row().Disabled(disabled.Get).Children(func() {
			DrawingToolbar(&d, DrawingToolbarOptions{Horizontal: true}).OnChange(func() { changes++ })
		})
	}), 550, 90)
	tt.Key(ui.Alt, ui.Key4)
	if d.Tool != ToolFibonacci || changes != 1 {
		t.Fatalf("tool %v", d.Tool)
	}
	if err := tt.Click("Lock drawings"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Alt, ui.Key3)
	if !d.Locked || d.Tool != ToolSelect {
		t.Fatal("locked tool changed")
	}
	if err := tt.Click("Unlock drawings"); err != nil {
		t.Fatal(err)
	}
	disabled.Set(true)
	tt.Frame()
	tt.Key(ui.Alt, ui.Key2)
	if d.Tool != ToolSelect {
		t.Fatal("disabled tool changed")
	}
}
func TestDrawingToolbarSnapshot(t *testing.T) {
	d := DrawingTools{Tool: ToolTrendLine}
	snapshot(t, "drawing_toolbar", 440, 90, func() {
		ui.Row().Style(st.Padding(12)).Children(func() { DrawingToolbar(&d, DrawingToolbarOptions{Horizontal: true}) })
	})
}
