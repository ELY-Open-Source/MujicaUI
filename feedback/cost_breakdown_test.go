package feedback

import (
	"bytes"
	"math"
	"strconv"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func costSample() []CostItem {
	return []CostItem{
		{Model: "opus", Tool: "search", Step: "plan", InputTokens: 1000, OutputTokens: 200, Cost: 0.30},
		{Model: "haiku", Tool: "search", Step: "gather", InputTokens: 4000, OutputTokens: 500, Cost: 0.05},
		{Model: "opus", Tool: "write", Step: "write", InputTokens: 2000, OutputTokens: 3000, Cost: 1.15},
	}
}

func TestCostSum(t *testing.T) {
	rows, total := costSum(costSample(), CostByModel, "?")
	if len(rows) != 2 || rows[0].name != "opus" || rows[0].calls != 2 || rows[0].input != 3000 || total.calls != 3 {
		t.Fatalf("rows %+v total %+v", rows, total)
	}
	if d := total.cost - 1.5; d > 1e-9 || d < -1e-9 {
		t.Fatalf("total cost %v", total.cost)
	}
	rows, _ = costSum([]CostItem{{Cost: 1}}, CostByTool, "(none)")
	if rows[0].name != "(none)" {
		t.Fatalf("unnamed group %q", rows[0].name)
	}
}

func TestCostBreakdownGroupsAndTotal(t *testing.T) {
	by := ui.NewSignal(CostByModel)
	sort := ui.NewSignal(ui.SortOrder{})
	items, reads := costSample(), 0
	tt := motionFrames(t, func() {
		ui.Column().Style(s.Height(400)).Children(func() {
			CostBreakdown(ui.NewSignal(""), func() []CostItem { reads++; return items }, CostBreakdownOptions{GroupBy: by.Get, Sort: sort}).Style(s.Grow(1))
		})
	}, 800, 420)
	for _, want := range []string{"opus", "haiku", "$1.45", "$0.05", "97%", "Total", "$1.50", "7000 in · 3700 out"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %q", want, tt.Texts())
		}
	}
	if _, ok := tt.Find("Total $1.50 over 3 calls"); !ok {
		t.Error("total not named")
	}
	n := reads
	tt.Frame()
	if reads != n {
		t.Fatal("sums recomputed without a change")
	}
	by.Set(CostByStep)
	tt.Frame()
	if !tt.HasText("gather") || tt.HasText("haiku") {
		t.Fatalf("group by step: %q", tt.Texts())
	}
	click(t, tt, "Cost")
	if sort.Peek().Column != "cost" {
		t.Fatalf("sort %+v", sort.Peek())
	}
}

func TestCostBreakdownSelection(t *testing.T) {
	selected, changes := ui.NewSignal(""), 0
	tt := motionFrames(t, func() {
		CostBreakdown(selected, costSample(), CostBreakdownOptions{}).Style(s.Height(300)).OnChange(func() { changes++ })
	}, 800, 400)
	click(t, tt, "haiku")
	if selected.Peek() != "haiku" || changes != 1 {
		t.Fatalf("selected %q changes %d", selected.Peek(), changes)
	}
	a := encode(t, tt.Image())
	selected.Set("opus")
	tt.Frame()
	if bytes.Equal(a, encode(t, tt.Image())) || changes != 1 {
		t.Fatalf("app's set not shown, changes %d", changes)
	}
}

func TestCostBreakdownInvalid(t *testing.T) {
	for _, tc := range []struct {
		items []CostItem
		opts  CostBreakdownOptions
	}{{[]CostItem{{Cost: -1}}, CostBreakdownOptions{}}, {nil, CostBreakdownOptions{GroupBy: func() CostGroup { return 7 }}}, {nil, CostBreakdownOptions{Decimals: -1}}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%+v did not panic", tc)
				}
			}()
			ui.Render(used(func() { CostBreakdown(ui.NewSignal(""), tc.items, tc.opts) }), 300, 200, 1)
		}()
	}
}

func TestCostBreakdownSnapshot(t *testing.T) {
	items, selected := costSample(), ui.NewSignal("")
	snapshot(t, "cost_breakdown", 760, 300, func() {
		ui.Column().Style(s.Padding(16), s.Height(300)).Children(func() {
			CostBreakdown(selected, items, CostBreakdownOptions{}).Style(s.Grow(1))
		})
	})
}

func TestCostBreakdownVersionAndToolGroups(t *testing.T) {
	items := costSample()
	version := ui.NewSignal(0)
	tt := motionFrames(t, func() {
		CostBreakdown(ui.NewSignal(""), items, CostBreakdownOptions{GroupBy: func() CostGroup { return CostByTool }, Version: version.Get}).Style(s.Height(300))
	}, 800, 400)
	texts := tt.Texts()
	if !strings.Contains(strings.Join(texts, "|"), "|search|2|") || !tt.HasText("write") {
		t.Fatalf("tool groups %q", texts)
	}
	items[0].Cost = 1.30
	version.Set(1)
	tt.Frame()
	if !tt.HasText("$2.50") {
		t.Fatalf("stale total: %q", tt.Texts())
	}
}

func TestCostBreakdownLargeData(t *testing.T) {
	items := make([]CostItem, 100000)
	for i := range items {
		items[i] = CostItem{Model: strconv.Itoa(i), Cost: 1}
	}
	tt := motionFrames(t, func() {
		CostBreakdown(ui.NewSignal(""), items, CostBreakdownOptions{}).Style(s.Height(300))
	}, 800, 400)
	built := 0
	for _, x := range tt.Texts() {
		if x == "$1.00" {
			built++
		}
	}
	if _, ok := tt.Find("Total $100000.00 over 100000 calls"); !ok || len(tt.Texts()) > 300 || built == 0 || built > 30 {
		t.Fatalf("rows %d texts %d total found %v", built, len(tt.Texts()), ok)
	}
}

func TestCostSumOverflowPanics(t *testing.T) {
	for _, items := range [][]CostItem{
		{{InputTokens: math.MaxInt}, {InputTokens: 1}},
		{{OutputTokens: math.MaxInt}, {OutputTokens: 1}},
		{{Cost: math.MaxFloat64}, {Cost: math.MaxFloat64}},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("unrepresentable cost total accepted")
				}
			}()
			costSum(items, CostByModel, "unnamed")
		}()
	}
}
