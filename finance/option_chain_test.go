package finance

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

type optionChainProbe struct {
	state              *ui.Signal[OptionChainState]
	expiry             string
	submitted, changes int
}

func (p *optionChainProbe) tester(t *testing.T, strikes []OptionStrike, spot float64, disabled bool) *ui.Tester {
	t.Helper()
	tt := tradingTester(t, core.GreenUp, 780, 440, func() {
		ui.Column().Style(s.Height(s.Length(420)), s.Width(s.Fill)).Children(func() {
			OptionChain(p.state, []string{"Oct 17", "Nov 21"}, strikes, OptionChainOptions{Spot: func() float64 { return spot },
				OnExpiry: func(e string) { p.expiry = e }, OnSubmit: func() { p.submitted++ }}).
				Disabled(disabled).OnChange(func() { p.changes++ })
		})
	})
	// Rows show once the list has been laid out.
	tt.Frame()
	tt.Frame()
	return tt
}

func newOptionChainProbe() *optionChainProbe {
	return &optionChainProbe{state: ui.NewSignal(OptionChainState{})}
}

func TestOptionChainChooseByClickAndKeys(t *testing.T) {
	p := newOptionChainProbe()
	tt := p.tester(t, mktStrikes(), 100.4, false)
	optionChainClick(t, tt, "102.00", OptionPut)
	if st := p.state.Peek(); !st.Chosen || st.Strike != 102 || st.Side != OptionPut || p.changes == 0 {
		t.Fatalf("state %+v", st)
	}
	tt.Key(0, ui.KeyLeft)
	if st := p.state.Peek(); st.Side != OptionCall || st.Strike != 102 {
		t.Fatalf("Left kept side %+v", st)
	}
	tt.Key(0, ui.KeyDown)
	if p.state.Peek().Strike != 103 {
		t.Fatalf("Down chose %v", p.state.Peek().Strike)
	}
	tt.Key(0, ui.KeyEnter)
	if p.submitted != 1 {
		t.Fatalf("Enter submitted %d", p.submitted)
	}
	// A double click is two presses on one contract.
	optionChainClick(t, tt, "101.00", OptionCall)
	tt.ClickCount(optionChainPoint(t, tt, "101.00", OptionCall), 2)
	if p.submitted != 2 {
		t.Fatalf("double click submitted %d", p.submitted)
	}
	n := p.changes
	next := p.state.Peek()
	next.Strike = 99
	p.state.Set(next)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	if p.state.Peek().Strike != 100 || p.changes != n+1 {
		t.Fatalf("set from outside: %+v changes %d", p.state.Peek(), p.changes-n)
	}
}

func TestOptionChainMarksInTheMoneyAndCenters(t *testing.T) {
	var strikes []OptionStrike
	for i := range 300 {
		strikes = append(strikes, OptionStrike{Strike: float64(i) + 0.5})
	}
	tt := newOptionChainProbe().tester(t, strikes, 200, false)
	if !tt.HasText("200.50") || tt.HasText("Call 5.50") {
		t.Fatalf("not centered on the spot: %q", tt.Texts())
	}
	if n := len(tt.Texts()); n > 400 {
		t.Fatalf("built %d texts for 300 strikes", n)
	}
	if _, ok := tt.Find("Call 199.50: bid 0.00, ask 0.00, last 0.00, in the money"); !ok {
		t.Fatal("call not marked")
	}
	if _, ok := tt.Find("Put 199.50: bid 0.00, ask 0.00, last 0.00, in the money"); ok {
		t.Fatal("put marked")
	}
}

func TestOptionChainExpiryAndDisabled(t *testing.T) {
	p := newOptionChainProbe()
	tt := p.tester(t, mktStrikes(), 100, false)
	_ = tt.Click("Oct 17")
	_ = tt.Click("Nov 21")
	if p.state.Peek().Expiry != "Nov 21" || p.expiry != "Nov 21" {
		t.Fatalf("expiry %q", p.state.Peek().Expiry)
	}
	d := newOptionChainProbe()
	tt = d.tester(t, mktStrikes(), 100, true)
	optionChainClick(t, tt, "102.00", OptionPut)
	if d.state.Peek().Chosen || d.changes != 0 {
		t.Fatal("disabled chain chose")
	}
}

func TestOptionChainRejectsUnsortedStrikes(t *testing.T) {
	marketsPanic(t, func() {
		OptionChain(ui.NewSignal(OptionChainState{}), []string{"x"}, []OptionStrike{{Strike: 2}, {Strike: 1}}, OptionChainOptions{})
	})
}

func TestOptionChainSnapshot(t *testing.T) {
	state := ui.NewSignal(OptionChainState{Strike: 99, Side: OptionCall, Chosen: true})
	snapshot(t, "option_chain", 760, 400, func() {
		ui.Column().Style(s.Padding(16), s.Height(s.Length(400))).Children(func() {
			OptionChain(state, []string{"Oct 17", "Nov 21"}, mktStrikes(), OptionChainOptions{Spot: func() float64 { return 100.4 }})
		})
	})
}

// optionChainClick clicks the call or put half of the row for strike.
func optionChainClick(t *testing.T, tt *ui.Tester, strike string, side OptionSide) {
	t.Helper()
	tt.ClickAt(optionChainPoint(t, tt, strike, side))
}

func optionChainPoint(t *testing.T, tt *ui.Tester, strike string, side OptionSide) ui.Point {
	t.Helper()
	r, ok := tt.Find(strike)
	if !ok {
		t.Fatalf("%q not shown", strike)
	}
	// The strike column is in the middle of the row.
	x := r.X + r.W/2 - 200
	if side == OptionPut {
		x = r.X + r.W/2 + 200
	}
	return ui.Point{X: x, Y: r.Y + r.H/2}
}

func TestOptionChainSameStrikeOtherSide(t *testing.T) {
	p := newOptionChainProbe()
	tt := p.tester(t, mktStrikes(), 100, false)
	optionChainClick(t, tt, "102.00", OptionCall)
	optionChainClick(t, tt, "102.00", OptionPut)
	if st := p.state.Peek(); st.Strike != 102 || st.Side != OptionPut {
		t.Fatalf("contract %+v", st)
	}
}

func TestOptionChainLarge(t *testing.T) {
	strikes := make([]OptionStrike, 100_000)
	for i := range strikes {
		strikes[i] = OptionStrike{Strike: float64(i)}
	}
	tt := newOptionChainProbe().tester(t, strikes, 50000, false)
	if n := len(tt.Texts()); n > 300 {
		t.Fatalf("built %d texts", n)
	}
}

// An unchanged empty expiry must not be written back.
func TestOptionChainEmptyFirstExpiryWithNaNStrike(t *testing.T) {
	state := ui.NewSignal(OptionChainState{Strike: math.NaN()})
	tt := tradingTester(t, core.GreenUp, 780, 440, func() {
		OptionChain(state, []string{"", "Nov 21"}, mktStrikes(), OptionChainOptions{})
	})
	tt.Frame()
	if st := state.Peek(); st.Expiry != "" || !math.IsNaN(st.Strike) {
		t.Fatalf("state %+v", st)
	}
}
