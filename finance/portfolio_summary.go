package finance

import (
	"cmp"
	"fmt"
	"log/slog"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// PortfolioAccount is one account's value and profit.
type PortfolioAccount struct {
	ID, Name string
	Total    float64
	// DayPnL is today's profit; TotalReturn the profit since inception.
	DayPnL, TotalReturn float64
	Cost                float64
}

// PortfolioSummaryOptions configure a PortfolioSummary.
type PortfolioSummaryOptions struct {
	// Currency prefixes amounts; empty is "$".
	Currency string
	// Decimals of amounts; zero means 2.
	Decimals int
}

// PortfolioSummary shows the value and profit of one account, or of all.
func PortfolioSummary[V ui.ListValue[PortfolioAccount]](account *ui.Signal[string], accounts V, opts PortfolioSummaryOptions) ui.Element {
	if account == nil {
		panic("mujica: PortfolioSummary needs an account")
	}
	dec := core.PriceDecimals("PortfolioSummary", opts.Decimals)
	cur := cmp.Or(opts.Currency, "$")
	k := core.Tokens()
	u := core.Density().Unit()
	read := core.List[PortfolioAccount](accounts)
	list := func() []PortfolioAccount {
		var all []PortfolioAccount
		if read != nil {
			all = read()
		}
		for _, a := range all {
			if a.ID == "" {
				panic("mujica: PortfolioAccount needs an ID")
			}
		}
		core.Unique(all, func(a PortfolioAccount) string { return a.ID }, "mujica: PortfolioSummary")
		return all
	}
	sum := func() (sum PortfolioAccount) {
		id := account.Get()
		found := id == ""
		for _, a := range list() {
			if id == "" || a.ID == id {
				found = found || a.ID == id
				sum.Total += a.Total
				sum.DayPnL += a.DayPnL
				sum.TotalReturn += a.TotalReturn
				sum.Cost += a.Cost
			}
		}
		if !found {
			panic("mujica: PortfolioSummary account " + id + " is not listed")
		}
		return sum
	}
	all := core.Msg("portfolio_summary.all")
	root := ui.Column().Style(s.Gap(u*3), s.Padding(u*4), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Radius(theme.CardRadius))
	return root.Children(func() {
		ui.Show(func() bool { return len(list()) > 1 }, func() {
			items := func() []input.RadioItem[string] {
				out := []input.RadioItem[string]{{Value: "", Label: all}}
				for _, a := range list() {
					out = append(out, input.RadioItem[string]{Value: a.ID, Label: a.Name})
				}
				return out
			}
			g := input.RadioGroup(account, items, input.RadioGroupOptions{Horizontal: true, Label: core.Msg("portfolio_summary.accounts")})
			g.OnChange(func() {
				slog.Debug("mujica: portfolio_summary account", "id", account.Peek())
				root.SetChanged()
			})
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Length(9))).Draw(func(p *ui.Painter, r ui.Rect) { internal.RuleDiamond(p, r, 6, 5, k.Ornament) })
		ui.Row().Style(s.Wrap(true), s.Gap(u*8)).Children(func() {
			portfolioFigure(core.Msg("portfolio_summary.total"), func() {
				ui.Text(func() string { return cur + data.StatisticFormat(sum().Total, dec) }).
					Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H1Size)), s.FontFeatures("tnum"))
			})
			portfolioFigure(core.Msg("portfolio_summary.day"), func() {
				portfolioSigned(func() (float64, float64) {
					t := sum()
					return t.DayPnL, portfolioPercent(t.DayPnL, t.Total-t.DayPnL)
				}, cur, dec)
			})
			portfolioFigure(core.Msg("portfolio_summary.return"), func() {
				portfolioSigned(func() (float64, float64) {
					t := sum()
					return t.TotalReturn, portfolioPercent(t.TotalReturn, t.Cost)
				}, cur, dec)
			})
		})
	})
}

func portfolioFigure(title string, value func()) {
	ui.Column().Style(s.Gap(2)).Role(ui.RoleGroup).Label(title).Children(func() {
		ui.Text(title).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(core.Tokens().TextMuted))
		value()
	})
}

func portfolioSigned(value func() (v, pct float64), cur string, dec int) {
	sign := func() int {
		v, _ := value()
		return core.TrendSign(v)
	}
	text := func() string {
		v, _ := value()
		t := cur + data.StatisticFormat(math.Abs(v), dec)
		if n := core.TrendSign(v); n > 0 {
			return "+" + t
		} else if n < 0 {
			return "−" + t
		}
		return t
	}
	up, flat, down := core.TrendColor(1), core.TrendColor(0), core.TrendColor(-1)
	words := [3]string{core.TrendWord(-1), core.TrendWord(0), core.TrendWord(1)}
	col := func() s.Color {
		switch n := sign(); {
		case n > 0:
			return up
		case n < 0:
			return down
		}
		return flat
	}
	ui.Row().Style(s.Gap(4), s.Align(s.Center), s.TextColor(col)).Label(func() string { return words[sign()+1] + " " + text() }).Children(func() {
		ui.Icon(func() *ui.SVG { return core.TrendIcon(sign()) }).Style(s.Size(s.Length(16), s.Length(16)))
		ui.Text(text).Style(s.FontSize(core.FontSize(theme.H3Size)), s.FontWeight(600), s.FontFeatures("tnum"))
		ui.Show(func() bool { _, p := value(); return !math.IsNaN(p) }, func() {
			ui.Text(func() string {
				_, p := value()
				return fmt.Sprintf("(%s%%)", data.StatisticSigned(p, 2))
			}).Style(s.FontFeatures("tnum"))
		})
	})
}

func portfolioPercent(part, base float64) float64 {
	if base == 0 {
		return math.NaN()
	}
	return part / base * 100
}
