package feedback

import (
	"strconv"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
)

func tokenUsageSample() []TokenUsage {
	return []TokenUsage{{Label: "Plan", Input: 1200, Output: 300}, {Label: "Search", Input: 4800, Output: 650}, {Label: "Write", Input: 2100, Output: 2900}}
}

func TestTokenUsageChartBarsKeyboard(t *testing.T) {
	usage := tokenUsageSample()
	h := &chartHarness{build: func() ui.Element { return TokenUsageChart(usage, TokenUsageChartOptions{}) }}
	tt := ui.NewTester(h.view, 520, 420)
	tabTo(t, tt, "Token usage")
	want := []string{"Plan · Input 1200", "Plan · Output 300", "Search · Input 4800"}
	for i, w := range want {
		tt.Key(0, ui.KeyRight)
		if got := chartReadout(tt); got != w {
			t.Fatalf("mark %d readout %q, want %q", i, got, w)
		}
	}
	if !tt.HasText("Input") || !tt.HasText("Output") {
		t.Fatal("legend missing")
	}
}

func TestTokenUsageChartLineEmptyInvalid(t *testing.T) {
	usage := ui.NewSignalFunc(tokenUsageSample(), nil)
	h := &chartHarness{build: func() ui.Element {
		return TokenUsageChart(usage, TokenUsageChartOptions{Line: true, Frame: chart.ChartFrame{Label: "Tokens per step"}})
	}}
	tt := ui.NewTester(h.view, 520, 420)
	tabTo(t, tt, "Tokens per step")
	tt.Key(0, ui.KeyRight)
	if got := chartReadout(tt); !strings.Contains(got, "Input 1200") {
		t.Fatalf("line chart has no keyboard path: %q", got)
	}
	usage.Set(nil)
	tt.Frame()
	if !tt.HasText("No data") {
		t.Fatalf("empty: %q", tt.Texts())
	}
	mustPanic(t, "negative tokens", func() {
		TokenUsageChart([]TokenUsage{{Label: "x", Input: -1}}, TokenUsageChartOptions{})
	})
}

func TestTokenUsageChartSnapshot(t *testing.T) {
	usage := tokenUsageSample()
	snapshot(t, "token_usage_chart", 520, 360, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			TokenUsageChart(usage, TokenUsageChartOptions{})
		})
	})
}

func TestTokenUsageChartLocaleRefresh(t *testing.T) {
	locale := ui.NewSignal(core.EnUS)
	usage := tokenUsageSample()
	tt := ui.NewTester(func() {
		core.Use(func() core.Settings { return core.Settings{Locale: locale.Get()} }, func() {
			TokenUsageChart(usage, TokenUsageChartOptions{})
		})
	}, 520, 420)
	locale.Set(core.ZhCN)
	tt.Frame()
	if !tt.HasText("输入") || !tt.HasText("输出") {
		t.Fatalf("stale legend: %q", tt.Texts())
	}
}

func TestTokenUsageChartLargeDataBounded(t *testing.T) {
	usage := make([]TokenUsage, 100000)
	for i := range usage {
		usage[i] = TokenUsage{Label: strconv.Itoa(i), Input: 1, Output: 2}
	}
	reads := 0
	tt := motionFrames(t, func() {
		TokenUsageChart(func() []TokenUsage { reads++; return usage }, TokenUsageChartOptions{})
	}, 520, 420)
	tabTo(t, tt, "Token usage")
	categories := map[string]bool{}
	in, out, last := 0, 0, ""
	for range 600 {
		tt.Key(0, ui.KeyRight)
		got := chartReadout(tt)
		if got == last {
			break
		}
		last = got
		at := strings.LastIndex(got, " ")
		n, err := strconv.Atoi(got[at+1:])
		if err != nil {
			t.Fatalf("readout %q", got)
		}
		label, series, _ := strings.Cut(got[:at], " · ")
		categories[label] = true
		if series == "Input" {
			in += n
		} else {
			out += n
		}
	}
	if len(categories) > 256 {
		t.Fatalf("built %d categories", len(categories))
	}
	if in != 100000 || out != 200000 {
		t.Fatalf("aggregated totals %v %v", in, out)
	}
	first := reads
	tt.Frame()
	if reads != first {
		t.Fatal("unchanged data reaggregated")
	}
}
