package core

import (
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/icons"
)

// TestChecksComeFirst holds the messages of required inputs that are missing, gone or out of their domain.
func TestChecksComeFirst(t *testing.T) {
	none, inf, nan := func() {}, float32(math.Inf(1)), float32(math.NaN())
	mark, shown := icons.Must("x"), ui.NewSignal(false)
	gone := func() ui.Element {
		el := ui.Row()
		el.Remove()
		return el
	}
	for want, views := range map[string][]func(){
		"mujica: IconAction Close requires non-nil icon": {
			func() { IconAction((*ui.SVG)(nil), "Close", none) },
			func() { IconAction((func() *ui.SVG)(nil), "Close", none) },
			func() { IconAction((*ui.Signal[*ui.SVG])(nil), "Close", none) },
			func() { IconAction((*ui.Memo[*ui.SVG])(nil), func() string { return "Close" }, none) },
			func() { IconAction((*ui.Async[*ui.SVG])(nil), ui.NewSignal("Close"), none) },
		},
		"mujica: IconAction requires non-empty label": {
			func() { IconAction(mark, (func() string)(nil), none) },
			func() { IconAction(mark, (*ui.Signal[string])(nil), none) },
			func() { IconAction(mark, (*ui.Memo[string])(nil), none) },
			func() { IconAction(mark, (*ui.Async[string])(nil), none) },
			func() { IconAction(mark, "", none) },
		},
		"mujica: DatetimeDayLabel invalid date 2026-02-30 (must be a real day)": {func() { DatetimeDayLabel(Date{2026, time.February, 30}) }},
		"mujica: DatetimeDayLabel invalid date  (must be a real day)":           {func() { DatetimeDayLabel(Date{}) }},
		"mujica: DatetimeField requires live row element": {
			func() { DatetimeField(ui.Element{}, nil, nil) }, func() { DatetimeField(gone(), nil, nil) },
		},
		"mujica: DatetimeTrigger Due requires non-nil text": {
			func() { DatetimeTrigger((func() string)(nil), "Due", "calendar", none) },
			func() { DatetimeTrigger((*ui.Signal[string])(nil), "Due", "calendar", none) },
			func() { DatetimeTrigger((*ui.Memo[string])(nil), "Due", "calendar", none) },
			func() { DatetimeTrigger((*ui.Async[string])(nil), "Due", "calendar", none) },
		},
		`mujica: DatetimeTrigger Due unknown icon "nope"`: {func() { DatetimeTrigger("", "Due", "nope", none) }},
		"mujica: DatetimePopup requires live anchor element": {
			func() { DatetimePopup(ui.Element{}, shown, nil, none) }, func() { DatetimePopup(gone(), shown, nil, none) },
		},
		"mujica: DatetimeError requires non-nil text": {
			func() { DatetimeError((func() string)(nil)) },
			func() { DatetimeError((*ui.Signal[string])(nil)) },
			func() { DatetimeError((*ui.Memo[string])(nil)) },
			func() { DatetimeError((*ui.Async[string])(nil)) },
		},
		"mujica: DatetimeFooter requires non-nil fn":                 {func() { DatetimeFooter(nil) }},
		"mujica: ProgressArc invalid turns NaN..1 (must be finite)":  {func() { ProgressArc(0, 0, 1, nan, 1) }},
		"mujica: ProgressArc invalid turns 0..+Inf (must be finite)": {func() { ProgressArc(0, 0, 1, 0, inf) }},
		"mujica: PriceUngrouped invalid decimals -1 (>=0)":           {func() { PriceUngrouped(1.5, -1) }},
	} {
		for _, view := range views {
			panics(t, want, func() { ui.NewTester(func() { Use(nil, view) }, 100, 100) })
		}
	}
}

// TestIconActionFollowedInputs gives a bad icon or label at first and later, then a good one again.
func TestIconActionFollowedInputs(t *testing.T) {
	for want, c := range map[string]struct {
		icon *ui.SVG
		name string
	}{
		"mujica: IconAction Close requires non-nil icon": {nil, "Close"},
		"mujica: IconAction requires non-empty label":    {MediaPlay, ""},
	} {
		view := func(icon *ui.Signal[*ui.SVG], name *ui.Signal[string]) func() {
			return func() { Use(nil, func() { IconAction(icon, name, func() {}) }) }
		}
		panics(t, want, func() { ui.NewTester(view(ui.NewSignal(c.icon), ui.NewSignal(c.name)), 100, 100) })
		icon, name := ui.NewSignal(MediaPlay), ui.NewSignal("Close")
		tt := open(t, 100, 100, view(icon, name))
		panics(t, want, func() {
			icon.Set(c.icon)
			name.Set(c.name)
		})
		icon.Set(MediaPause)
		name.Set("Pause")
		tt.Frame()
		if _, ok := tt.Find("Pause"); !ok {
			t.Errorf("after %q good values do not show: %q", want, tt.Texts())
		}
	}
}

// TestProgressArcEndsWhereAsked holds that many turns keep their end and stay cheap.
func TestProgressArcEndsWhereAsked(t *testing.T) {
	for _, to := range []float32{0.25, 1, -1, 1.25, -1.25, 100.25, 1e6, 1e30} {
		pts := reflect.ValueOf(ProgressArc(0, 0, 1, 0, to)).Elem().FieldByName("pts")
		last, turn := pts.Index(pts.Len()-1), 2*math.Pi*math.Mod(float64(to), 1)
		if math.Hypot(last.Index(0).Float()-math.Sin(turn), last.Index(1).Float()+math.Cos(turn)) > 1e-5 {
			t.Errorf("an arc to turn %v ends at %v", to, last)
		}
		if want := 64 * min(Abs32(to), 1); float32(pts.Len()) < want || pts.Len() > 130 {
			t.Errorf("an arc to turn %v has %d points", to, pts.Len())
		}
	}
}

func TestPriceUngroupedTakesAnyPrecision(t *testing.T) {
	if got := PriceUngrouped(-1.5, 1000001); len(got) != len("−1.")+1000001 || strings.Contains(got, "!") {
		t.Errorf("%d bytes, starting %q", len(got), got[:20])
	}
	if got := PriceUngrouped(-0.001, 2); got != "0.00" {
		t.Errorf("a loss rounded away = %q", got)
	}

}
