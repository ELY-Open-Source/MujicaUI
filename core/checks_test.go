package core

import (
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal"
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

// TestProgressArcKeepsItsEnds holds start, end, direction and turns of any arc.
func TestProgressArcKeepsItsEnds(t *testing.T) {
	near := func(p [2]float64, turns float32) bool {
		x, y := internal.Polar(0, 0, 1, 2*math.Pi*math.Mod(float64(turns), 1))
		return math.Hypot(p[0]-float64(x), p[1]-float64(y)) < 1e-6
	}
	for _, from := range []float32{0, -0.25, 0.7, 1<<20 + 0.25, 1 << 60, -(1 << 60), 1e38, -3e38} {
		for _, to := range []float32{from, from + 0.25, from - 0.25, from + 1, from - 1, from + 1.25, from - 1.25, 0.25, -0.25, 100.25, 1e6, 1e30, -1e30, 3e38} {
			path := ProgressArc(0, 0, 1, from, to)
			list, turned := reflect.ValueOf(path).Elem().FieldByName("pts"), 0.0
			var pts [][2]float64
			for i := range list.Len() {
				pts = append(pts, [2]float64{list.Index(i).Index(0).Float(), list.Index(i).Index(1).Float()})
				if i > 0 {
					a, b := pts[i-1], pts[i]
					turned += math.Atan2(a[0]*b[1]-a[1]*b[0], a[0]*b[0]+a[1]*b[1]) / (2 * math.Pi)
				}
			}
			if !near(pts[0], from) || !near(pts[len(pts)-1], to) {
				t.Errorf("arc %v..%v goes from %v to %v", from, to, pts[0], pts[len(pts)-1])
			}
			sweep := float64(to) - float64(from)
			if len(pts) > 130 || float64(len(pts)) < 64*min(math.Abs(sweep), 1) {
				t.Errorf("arc %v..%v has %d points", from, to, len(pts))
			}
			if math.Abs(sweep) <= 1 {
				if math.Abs(turned-sweep) > 1e-5 {
					t.Errorf("arc %v..%v turns %v", from, to, turned)
				}
				continue
			}
			if turned*math.Copysign(1, sweep) < 1-1e-5 {
				t.Errorf("arc %v..%v turns %v, want a full turn or more its way", from, to, turned)
			}
			if b := path.Bounds(); math.Abs(float64(b.W)-2) > 0.01 || math.Abs(float64(b.H)-2) > 0.01 {
				t.Errorf("arc %v..%v spans %v, want a ring of 2", from, to, b)
			}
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
