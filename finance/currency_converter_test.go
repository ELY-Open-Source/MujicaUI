package finance

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func currencyPairSignals(amount float64) (*ui.Signal[float64], *ui.Signal[string], *ui.Signal[string]) {
	return ui.NewSignal(amount), ui.NewSignal("USD"), ui.NewSignal("JPY")
}

func TestCurrencyConverterPrecisionAmountAndNoRate(t *testing.T) {
	amount, from, to := currencyPairSignals(1.23)
	rate := ui.NewSignal(149.37)
	disabled := ui.NewSignal(false)
	result := 0.0
	currencies := []Currency{{"USD", "Dollar", 2}, {"JPY", "Yen", 0}}
	tt := chatTester(t, 960, 300, func() {
		CurrencyConverter(amount, from, to, currencies, CurrencyConverterOptions{Rate: rate.Get,
			OnResult: func(v float64) { result = v }}).Disabled(disabled)
	})
	if result != 184 || !tt.HasText("184 JPY") {
		t.Fatalf("result %v text %q", result, tt.Texts())
	}
	amount.Set(2)
	tt.Frame()
	if result != 299 || !tt.HasText("299 JPY") {
		t.Fatalf("set amount: %v %q", result, tt.Texts())
	}
	rate.Set(0)
	tt.Frame()
	if !math.IsNaN(result) || !tt.HasText("Rate unavailable") {
		t.Fatal("missing rate")
	}
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("Swap currencies")
	if from.Peek() != "USD" {
		t.Fatal("disabled swapped")
	}
	marketsPanic(t, func() {
		CurrencyConverter(amount, from, to, currencies, CurrencyConverterOptions{Rate: func() float64 { return -1 }})
	})
}

func TestCurrencyConverterSwapInvalidatesRate(t *testing.T) {
	amount, from, to := currencyPairSignals(100)
	result, changes := 0.0, 0
	var pair []string
	tt := chatTester(t, 760, 300, func() {
		CurrencyConverter(amount, from, to, []Currency{{"USD", "Dollar", 2}, {"JPY", "Yen", 0}}, CurrencyConverterOptions{
			Rate: func() float64 { return 150 }, OnResult: func(v float64) { result = v },
			OnPairChange: func(f, t string) { pair = []string{f, t} }}).OnChange(func() { changes++ })
	})
	_ = tt.Click("Swap currencies")
	tt.Frame()
	if from.Peek() != "JPY" || to.Peek() != "USD" || !math.IsNaN(result) || changes != 1 || len(pair) != 2 || pair[0] != "JPY" {
		t.Fatalf("swapped pair %s/%s result %v changes %d told %v", from.Peek(), to.Peek(), result, changes, pair)
	}
}

func TestCurrencyConverterSnapshot(t *testing.T) {
	amount, from, to := currencyPairSignals(100)
	snapshot(t, "currency_converter", 760, 260, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			CurrencyConverter(amount, from, to, []Currency{{"USD", "US Dollar", 2}, {"JPY", "Yen", 0}, {"EUR", "Euro", 2}},
				CurrencyConverterOptions{Rate: func() float64 { return 149.37 }, RateTime: func() time.Time { return mktNow }})
		})
	})
}
