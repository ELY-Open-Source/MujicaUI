package core

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// pairLimit is how many s.LightDark pairs MyGo tells apart in a process.
const pairLimit = 224

// pairsUsed counts the pairs made so far, and uses up the rest.
func pairsUsed() int {
	left := 0
	for left <= pairLimit && s.LightDark(s.RGB(1, 254, uint8(left)), s.RGB(254, 1, uint8(left))).Themed() {
		left++
	}
	return pairLimit - left
}

// TestPairs counts in a process of its own, as counting uses the pairs up.
func TestPairs(t *testing.T) {
	if !apart(t) {
		return
	}
	now := ui.NewSignalFunc(Settings{}, nil)
	tt := ui.NewTester(func() { Use(now.Get, func() { swatches(Tokens().Ornament.Alpha(0.5)) }) }, 100, 100)
	defer tt.Close()
	show := func(v Settings) {
		now.Set(v)
		tt.Frame()
	}
	own := theme.Light()
	own.Accent, own.Ornament = s.Hex("#102030"), s.Hex("#405060")
	tt.SetPreferences(ui.Preferences{HighContrast: true})
	for _, v := range []Settings{{Mode: Dark}, {Density: theme.Compact}, {Light: &own}, {}} {
		show(v)
	}
	// 16 ANSI colors of internal, Border, AccentText and Ornament (Info is the ANSI blue), and the one own token without a name in ui.Theme.
	if n := pairsUsed(); n != 16+3+1 {
		t.Errorf("%d pairs, want 20", n)
	}
	snaptest.Clean(t, tt)
	own.Ornament = s.Hex("#506070")
	panics(t, "mujica: light/dark color pair limit reached for token Ornament", func() { show(Settings{Light: &own}) })
}
