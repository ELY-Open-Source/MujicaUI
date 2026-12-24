package chat

import (
	"fmt"
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CostEstimatorOptions configure a CostEstimator; prices are per million tokens.
type CostEstimatorOptions struct {
	// InputTokens and OutputTokens follow; nil is zero.
	InputTokens, OutputTokens func() int
	InputPrice, OutputPrice   float64
	// Currency prefixes amounts; empty is "$".
	Currency string
	// Digits is the decimals shown for amounts; zero is 4.
	Digits int
}

// CostEstimate is the input, output and total cost.
type CostEstimate struct{ Input, Output, Total float64 }

// EstimateCost prices token counts at per-million rates.
func EstimateCost(inputTokens, outputTokens int, inputPrice, outputPrice float64) CostEstimate {
	in := float64(inputTokens) * inputPrice / 1e6
	out := float64(outputTokens) * outputPrice / 1e6
	return CostEstimate{in, out, in + out}
}

// costCount reads a token count; nil is zero.
func costCount(fn func() int) func() int {
	return func() int {
		n := 0
		if fn != nil {
			n = fn()
		}
		if n < 0 {
			panic("mujica: CostEstimator token counts must not be negative")
		}
		return n
	}
}

// CostEstimator shows token counts and cost at caller prices.
func CostEstimator(opts CostEstimatorOptions) ui.Element {
	for _, p := range []float64{opts.InputPrice, opts.OutputPrice} {
		if p < 0 || math.IsNaN(p) || math.IsInf(p, 0) {
			panic("mujica: CostEstimator prices must be finite and not negative")
		}
	}
	if opts.Digits < 0 {
		panic("mujica: CostEstimator Digits is negative")
	}
	digits := opts.Digits
	if digits == 0 {
		digits = 4
	}
	cur := opts.Currency
	if cur == "" {
		cur = "$"
	}
	money := func(v float64) string { return cur + strconv.FormatFloat(v, 'f', digits, 64) }
	in, out := costCount(opts.InputTokens), costCount(opts.OutputTokens)
	est := func() CostEstimate { return EstimateCost(in(), out(), opts.InputPrice, opts.OutputPrice) }
	k := core.Tokens()
	d := core.Density()
	total := func() string { return fmt.Sprintf(core.Msg("cost_estimator.total_label"), money(est().Total)) }
	g := ui.Box().Style(s.Columns(s.Tracks(s.Fr(1), s.FitContent(), s.FitContent())), s.GapX(d.Unit()*4), s.GapY(d.Unit()),
		s.Padding(d.Unit()*3), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Radius(theme.CardRadius)).
		Role(ui.RoleGroup).Label(total)
	cell := func(text func() string, ink s.Color, right bool) {
		t := ui.Text(text).Style(s.TextColor(ink), s.SingleLine(true), s.FontFeatures("tnum"))
		if right {
			t.Style(s.JustifySelf(s.End))
		}
	}
	msg := func(key string) func() string { return func() string { return core.Msg(key) } }
	count := func(n func() int) func() string { return func() string { return strconv.Itoa(n()) } }
	return g.Children(func() {
		cell(msg("cost_estimator.kind"), k.TextMuted, false)
		cell(msg("cost_estimator.tokens"), k.TextMuted, true)
		cell(msg("cost_estimator.cost"), k.TextMuted, true)
		cell(msg("cost_estimator.input"), k.Text, false)
		cell(count(in), k.Text, true)
		cell(func() string { return money(est().Input) }, k.Text, true)
		cell(msg("cost_estimator.output"), k.Text, false)
		cell(count(out), k.Text, true)
		cell(func() string { return money(est().Output) }, k.Text, true)
		ui.Box().Style(s.ColumnSpan(3), s.Height(theme.BorderWidth), s.MarginY(d.Unit()), s.Background(k.Ornament))
		ui.Text(core.Msg("cost_estimator.total")).Style(s.Font(theme.SerifFont), s.TextColor(k.Text))
		cell(count(func() int { return in() + out() }), k.Text, true)
		ui.Text(func() string { return money(est().Total) }).Style(s.FontWeight(700), s.TextColor(k.AccentText), s.JustifySelf(s.End), s.FontFeatures("tnum"))
		ui.Text(fmt.Sprintf(core.Msg("cost_estimator.rates"), cur+strconv.FormatFloat(opts.InputPrice, 'f', -1, 64),
			cur+strconv.FormatFloat(opts.OutputPrice, 'f', -1, 64))).
			Style(s.ColumnSpan(3), s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
	})
}
