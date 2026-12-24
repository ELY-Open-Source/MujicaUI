package chart

import (
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestIndicatorSelectorSearchAddRemoveAndDisabled(t *testing.T) {
	overlays := ui.NewSignalFunc[[]IndicatorOverlay](nil, nil)
	panes := ui.NewSignalFunc(IndicatorPanes{}, nil)
	disabled := ui.NewSignal(false)
	changes := 0
	tt := ui.NewTester(used(func() {
		IndicatorSelector(overlays, panes).Disabled(disabled.Get).OnChange(func() { changes++ })
	}), 640, 740)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	if err := tt.Click("Indicators (0)"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Search indicators"); err != nil {
		t.Fatal(err)
	}
	tt.Type("RSI")
	if tt.HasText("Add MA") || !tt.HasText("RSI") {
		t.Fatalf("search %q", tt.Texts())
	}
	if err := tt.Click("Add RSI"); err != nil {
		t.Fatal(err)
	}
	if len(panes.Peek().Panes) != 1 || panes.Peek().Panes[0].Kind != IndicatorRSI || changes != 1 {
		t.Fatalf("panes %+v %d", panes.Peek().Panes, changes)
	}
	if err := tt.Click("Remove RSI(14)"); err != nil {
		t.Fatal(err)
	}
	if len(panes.Peek().Panes) != 0 || changes != 2 {
		t.Fatal("pane not removed")
	}
	disabled.Set(true)
	tt.Frame()
	if tt.HasText("Search indicators") {
		t.Fatal("disabled panel remained open")
	}
}
func TestIndicatorSelectorSnapshot(t *testing.T) {
	overlays := ui.NewSignalFunc([]IndicatorOverlay{{Kind: IndicatorMA}}, nil)
	panes := ui.NewSignalFunc(IndicatorPanes{Panes: []IndicatorPaneSpec{{Kind: IndicatorRSI}}}, nil)
	snapshot(t, "indicator_selector", 360, 100, func() {
		ui.Row().Style(st.Padding(12)).Children(func() { IndicatorSelector(overlays, panes) })
	})
}

func TestIndicatorSelectorOverlayParams(t *testing.T) {
	overlays := ui.NewSignalFunc[[]IndicatorOverlay](nil, nil)
	panes := ui.NewSignalFunc(IndicatorPanes{}, nil)
	tt := ui.NewTester(used(func() {
		IndicatorSelector(overlays, panes)
	}), 640, 740)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	if err := tt.Click("Indicators (0)"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Add MA"); err != nil {
		t.Fatal(err)
	}
	if len(overlays.Peek()) != 1 || overlays.Peek()[0].Kind != IndicatorMA || overlays.Peek()[0].Params[0] != 20 {
		t.Fatalf("overlay %+v", overlays.Peek())
	}
	if err := tt.Click("MA 1"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyUp)
	if overlays.Peek()[0].Params[0] != 21 {
		t.Fatalf("params %v", overlays.Peek()[0].Params)
	}
}
