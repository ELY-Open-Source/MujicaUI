package finance

import (
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func bullSpread() []OptionLeg {
	return []OptionLeg{{Kind: LegCall, Strike: 100, Premium: 3, Quantity: 1}, {Kind: LegCall, Strike: 110, Premium: 1, Quantity: -1}}
}

func TestPayoffMath(t *testing.T) {
	legs := bullSpread()
	for _, tc := range []struct{ price, want float64 }{{90, -2}, {100, -2}, {102, 0}, {110, 8}, {130, 8}} {
		if got := PayoffAt(legs, tc.price); got != tc.want {
			t.Errorf("payoff at %v = %v, want %v", tc.price, got, tc.want)
		}
	}
	if got := Breakevens(legs, 70, 140); !slices.Equal(got, []float64{102}) {
		t.Fatalf("breakevens %v", got)
	}
	straddle := []OptionLeg{{Kind: LegCall, Strike: 100, Premium: 4, Quantity: 1}, {Kind: LegPut, Strike: 100, Premium: 3, Quantity: 1}}
	if got := Breakevens(straddle, 50, 150); !slices.Equal(got, []float64{93, 107}) {
		t.Fatalf("straddle breakevens %v", got)
	}
	covered := []OptionLeg{{Kind: LegStock, Premium: 50, Quantity: 100}, {Kind: LegCall, Strike: 55, Premium: 2, Quantity: -100}}
	if got := PayoffAt(covered, 60); got != 700 {
		t.Fatalf("covered call at 60 = %v", got)
	}
}

func TestPayoffDiagramKeysAndText(t *testing.T) {
	point := -1
	tt := chatTester(t, 640, 380, func() {
		PayoffDiagram(bullSpread(), PayoffDiagramOptions{Frame: chart.ChartFrame{Label: "Spread", OnPoint: func(i int) { point = i }},
			Spot: func() float64 { return 103 }, Low: 90, High: 120, Points: 31})
	})
	if !tt.HasText("Breakeven: 102") {
		t.Fatalf("texts %q", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	if point != 30 || !tt.HasText("Price 120 · profit 8") {
		t.Fatalf("End: point %d texts %q", point, tt.Texts())
	}
	tt.Key(0, ui.KeyHome)
	if !tt.HasText("Price 90 · loss -2") {
		t.Fatalf("Home: %q", tt.Texts())
	}
	ann := strings.Join(tt.Announcements(), "|")
	if !strings.Contains(ann, "Price 90") {
		t.Fatalf("announcements %q", ann)
	}
}

func TestPayoffDiagramFollowsLegs(t *testing.T) {
	legs := ui.NewSignalFunc(bullSpread(), nil)
	tt := chatTester(t, 640, 380, func() {
		PayoffDiagram(legs.Get, PayoffDiagramOptions{Frame: chart.ChartFrame{Label: "Spread"}, Low: 90, High: 120})
	})
	legs.Set([]OptionLeg{{Kind: LegCall, Strike: 100, Premium: 5, Quantity: 1}})
	tt.Frame()
	if !tt.HasText("Breakeven: 105") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestPayoffDiagramEmptyAndBadRange(t *testing.T) {
	tt := chatTester(t, 640, 380, func() {
		PayoffDiagram([]OptionLeg(nil), PayoffDiagramOptions{Frame: chart.ChartFrame{Label: "Empty"}})
	})
	if !tt.HasText("No data") {
		t.Fatalf("texts %q", tt.Texts())
	}
	marketsPanic(t, func() {
		PayoffDiagram(bullSpread(), PayoffDiagramOptions{Frame: chart.ChartFrame{Label: "x"}, Low: 10, High: 5})
	})
}

func TestPayoffDiagramSnapshot(t *testing.T) {
	snapshot(t, "payoff_diagram", 640, 360, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			PayoffDiagram(bullSpread(), PayoffDiagramOptions{Frame: chart.ChartFrame{Label: "Bull call spread"}, Spot: func() float64 { return 103 }})
		})
	})
}

func TestPayoffDiagramSparseGridKeepsPeak(t *testing.T) {
	legs := []OptionLeg{{Kind: LegCall, Strike: 90, Premium: 1, Quantity: 1}, {Kind: LegCall, Strike: 100, Quantity: -2}, {Kind: LegCall, Strike: 110, Quantity: 1}}
	ink := theme.Light().AccentText
	tt := chatTester(t, 640, 380, func() {
		PayoffDiagram(legs, PayoffDiagramOptions{Frame: chart.ChartFrame{Label: "Butterfly"}, Low: 80, High: 120, Points: 2})
	})
	r, ok := tt.Find("Butterfly")
	if !ok {
		t.Fatal("plot missing")
	}
	x := int(r.X + 56 + (r.W-68)/2)
	found := false
	for y := int(r.Y + 8); y < int(r.Y+r.H/2); y++ {
		for dx := -2; dx <= 2; dx++ {
			pixel := tt.Image().RGBAAt(x+dx, y)
			if pixel.R == ink.R && pixel.G == ink.G && pixel.B == ink.B {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("profit peak falls outside the plot")
	}
}

func TestPayoffDiagramLoadingAndRetry(t *testing.T) {
	for _, status := range []data.DataStatus{data.DataLoading, data.DataFailed} {
		retried := false
		frame := chart.ChartFrame{Label: "Chart", Height: 180, Status: func() data.DataStatus { return status },
			Error: func() string { return "Caller failed" }, OnRetry: func() { retried = true }}
		tt := chatTester(t, 960, 420, func() { PayoffDiagram(bullSpread(), PayoffDiagramOptions{Frame: frame}) })
		if status == data.DataFailed {
			_ = tt.Click("Retry")
			if !retried {
				t.Fatal("retry missing")
			}
		} else if !strings.Contains(strings.Join(tt.Texts(), "|"), "Loading") {
			t.Fatalf("loading %q", tt.Texts())
		}
	}
}
