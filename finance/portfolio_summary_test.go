package finance

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func portfolioSample() []PortfolioAccount {
	return []PortfolioAccount{{ID: "a", Name: "Brokerage", Total: 120000, DayPnL: 1250, TotalReturn: 20000, Cost: 100000},
		{ID: "b", Name: "Retirement", Total: 80000, DayPnL: -300, TotalReturn: 5000, Cost: 75000}}
}

func TestPortfolioSummaryAccountsAndTotals(t *testing.T) {
	account := ui.NewSignal("")
	disabled := ui.NewSignal(false)
	changed := 0
	rows := portfolioSample()
	tt := chatTester(t, 960, 300, func() {
		ui.Column().Disabled(disabled.Get).Children(func() {
			PortfolioSummary(account, rows, PortfolioSummaryOptions{}).OnChange(func() { changed++ })
		})
	})
	if !tt.HasText("$200,000.00") || !tt.HasText("+$950.00") || !tt.HasText("+$25,000.00") {
		t.Fatalf("totals %q", tt.Texts())
	}
	_ = tt.Click("Retirement")
	tt.Frame()
	if account.Peek() != "b" || changed != 1 || !tt.HasText("$80,000.00") {
		t.Fatalf("account %s changes %d texts %q", account.Peek(), changed, tt.Texts())
	}
	account.Set("a")
	tt.Frame()
	if !tt.HasText("$120,000.00") || changed != 1 {
		t.Fatalf("set from outside: %q changes %d", tt.Texts(), changed)
	}
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("Retirement")
	if account.Peek() != "a" {
		t.Fatal("disabled changed")
	}
	if !math.IsNaN(portfolioPercent(2, 0)) {
		t.Fatal("zero base")
	}
}

func TestPortfolioSummarySnapshot(t *testing.T) {
	acct := ui.NewSignal("")
	snapshot(t, "portfolio_summary", 760, 260, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			PortfolioSummary(acct, portfolioSample(), PortfolioSummaryOptions{})
		})
	})
}
