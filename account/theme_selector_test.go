package account

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func TestThemeSelectorPicksByPointerAndKeys(t *testing.T) {
	mode, n := ui.NewSignal(core.System), 0
	disabled := ui.NewSignal(false)
	tt := accountTester(t, 600, 220, func() {
		ThemeSelector(mode).Disabled(disabled.Get).OnChange(func() { n++ })
	})
	if err := tt.Click("Dark"); err != nil {
		t.Fatal(err)
	}
	if mode.Peek() != core.Dark || n != 1 {
		t.Fatalf("click: %v %d", mode.Peek(), n)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeySpace)
	if mode.Peek() != core.Light || n != 2 {
		t.Fatalf("keys: %v %d", mode.Peek(), n)
	}
	mode.Set(core.Dark)
	tt.Frame()
	if err := tt.Click("Dark"); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatal("outside set not shown as chosen")
	}
	mode.Set(core.Light)
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("System")
	if mode.Peek() != core.Light {
		t.Fatal("disabled selector changed")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("unknown mode accepted")
		}
	}()
	bad := ui.NewSignal(core.Mode(9))
	accountTester(t, 100, 100, func() { ThemeSelector(bad) })
}

func TestThemeSelectorSnapshot(t *testing.T) {
	snapshot(t, "theme_selector", 520, 170, func() {
		m := ui.NewSignal(core.Dark)
		padded(func() { ThemeSelector(m) })
	})
}
