package main

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/feedback"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
)

// motionStatus is the load state the Empty, Loading and Error checks pick.
func motionStatus(loading, failed *ui.Signal[bool]) func() data.DataStatus {
	return func() data.DataStatus {
		switch {
		case failed.Get():
			return data.DataFailed
		case loading.Get():
			return data.DataLoading
		}
		return data.DataReady
	}
}

// motionSorted logs the column of a sort the user chose.
func motionSorted(sort *ui.Signal[ui.SortOrder], log func(string)) {
	ui.Watch(sort.Get, func(now, before ui.SortOrder) {
		if now != before {
			log("Sorted by " + now.Column)
		}
	})
}

// motionSelected logs the row the user chose.
func motionSelected(selected *ui.Signal[string], log func(string)) {
	ui.Watch(selected.Get, func(now, before string) {
		if now != before && now != "" {
			log("Selected " + now)
		}
	})
}

func motionInterruptDemo(log func(string)) {
	running, stopping, confirm := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(true)
	c := ui.Current()
	stop := func() {}
	ui.OnCleanup(func() { stop() })
	motionDemo(func() {
		motionCheck(confirm, "Confirm", log)
		motionButton("Start run", func() {
			running.Set(true)
			log("Run started")
		}).Disabled(running)
	}, func() {
		ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Show(func() bool { return running.Get() && !stopping.Get() }, func() {
				feedback.DotsLoader(feedback.LoaderOptions{Label: "Agent running", ShowLabel: true})
			})
			ui.DynamicOn(confirm.Get, func(ask bool) {
				feedback.InterruptButton(running, func() {
					log("Interrupt requested")
					stopping.Set(true)
					stop = c.After(1500*time.Millisecond, func() {
						running.Set(false)
						stopping.Set(false)
						log("Run stopped")
					})
				}, feedback.InterruptButtonOptions{Confirm: ask, Interrupting: stopping.Get})
			})
		})
	})
}

func motionTokenUsageDemo(log func(string)) {
	line, loading, empty, failed := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	all := []feedback.TokenUsage{{Label: "Plan", Input: 1200, Output: 300}, {Label: "Search", Input: 4800, Output: 650},
		{Label: "Read", Input: 6100, Output: 420}, {Label: "Write", Input: 2100, Output: 2900}, {Label: "Review", Input: 3300, Output: 800}}
	usage := func() []feedback.TokenUsage {
		if empty.Get() {
			return nil
		}
		return all
	}
	motionDemo(func() {
		motionCheck(line, "Lines", log)
		motionCheck(loading, "Loading", log)
		motionCheck(empty, "Empty", log)
		motionCheck(failed, "Error", log)
	}, func() {
		ui.DynamicOn(line.Get, func(lines bool) {
			feedback.TokenUsageChart(usage, feedback.TokenUsageChartOptions{Line: lines, Frame: chart.ChartFrame{
				Status: motionStatus(loading, failed), Error: func() string { return "Usage unavailable" },
				OnPoint: func(i int) {
					if i >= 0 {
						log(fmt.Sprintf("Readout: mark %d", i))
					}
				},
				OnToggle: func(name string) { log("Toggled " + name) },
			}})
		})
	})
}

func motionCostDemo(log func(string)) {
	selected, by := ui.NewSignal(""), ui.NewSignal("0")
	sort := ui.NewSignal(ui.SortOrder{})
	items := []feedback.CostItem{
		{Model: "opus", Tool: "search", Step: "plan", InputTokens: 1000, OutputTokens: 200, Cost: 0.30},
		{Model: "haiku", Tool: "search", Step: "gather", InputTokens: 4000, OutputTokens: 500, Cost: 0.05},
		{Model: "opus", Tool: "write", Step: "write", InputTokens: 2000, OutputTokens: 3000, Cost: 1.15},
		{Model: "sonnet", Tool: "read", Step: "gather", InputTokens: 6000, OutputTokens: 400, Cost: 0.24},
	}
	groups := map[string]feedback.CostGroup{"0": 0, "1": 1, "2": 2}
	motionSorted(sort, log)
	motionSelected(selected, log)
	motionDemo(func() {
		navigation.SegmentedControl(by, []navigation.Segment{{ID: "0", Label: "Model"}, {ID: "1", Label: "Tool"}, {ID: "2", Label: "Step"}},
			navigation.SegmentedControlOptions{Label: "Group by"}).OnChange(func() { log("Group by " + by.Peek()) })
	}, func() {
		feedback.CostBreakdown(selected, items, feedback.CostBreakdownOptions{GroupBy: func() feedback.CostGroup { return groups[by.Get()] }, Sort: sort}).
			Style(s.Height(320))
	})
}

func motionTraceDemo(log func(string)) {
	selected := ui.NewSignal("")
	sort := ui.NewSignal(ui.SortOrder{})
	empty, loading, failed, disabled := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	all := []feedback.TraceSpan{
		{ID: "run", Name: "agent.run", End: 900 * time.Millisecond, Attrs: []feedback.TraceAttr{{Key: "model", Value: "opus"}, {Key: "session", Value: "s-42"}}},
		{ID: "plan", Parent: "run", Name: "llm.plan", Start: 10 * time.Millisecond, End: 210 * time.Millisecond, Attrs: []feedback.TraceAttr{{Key: "tokens", Value: "1200"}}},
		{ID: "search", Parent: "run", Name: "tool.search", Start: 220 * time.Millisecond, End: 520 * time.Millisecond, Failed: true, Attrs: []feedback.TraceAttr{{Key: "error", Value: "timeout"}}},
		{ID: "fetch", Parent: "search", Name: "http.get", Start: 230 * time.Millisecond, End: 500 * time.Millisecond},
		{ID: "write", Parent: "run", Name: "llm.write", Start: 530 * time.Millisecond, End: 880 * time.Millisecond},
	}
	spans := func() []feedback.TraceSpan {
		if empty.Get() || loading.Get() || failed.Get() {
			return nil
		}
		return all
	}
	motionSorted(sort, log)
	motionSelected(selected, log)
	motionDemo(func() {
		motionCheck(empty, "Empty", log)
		motionCheck(loading, "Loading", log)
		motionCheck(failed, "Error", log)
		motionCheck(disabled, "Disabled", log)
	}, func() {
		ui.Column().Disabled(disabled).Children(func() {
			feedback.TraceViewer(selected, spans, feedback.TraceViewerOptions{Status: motionStatus(loading, failed),
				Error: func() string { return "Trace unavailable" }, Sort: sort}).Style(s.Height(440))
		})
	})
}

func motionEvalDemo(log func(string)) {
	selected := ui.NewSignal("")
	sort := ui.NewSignal(ui.SortOrder{})
	empty, loading, failed, disabled := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	all := []feedback.EvalCase{
		{ID: "c1", Name: "Greets by title", Score: 0.98, Passed: true},
		{ID: "c2", Name: "Refuses forgery", Score: 0.41},
		{ID: "c3", Name: "Summarizes letter", Score: 0.87, Passed: true},
		{ID: "c4", Name: "Keeps the schedule", Score: 0.62},
	}
	cases := func() []feedback.EvalCase {
		if empty.Get() || loading.Get() || failed.Get() {
			return nil
		}
		return all
	}
	motionSorted(sort, log)
	motionSelected(selected, log)
	motionDemo(func() {
		motionCheck(empty, "Empty", log)
		motionCheck(loading, "Loading", log)
		motionCheck(failed, "Error", log)
		motionCheck(disabled, "Disabled", log)
	}, func() {
		ui.Column().Disabled(disabled).Children(func() {
			feedback.EvalResultTable(selected, cases, feedback.EvalResultTableOptions{Status: motionStatus(loading, failed),
				Error: func() string { return "Evaluation unavailable" }, Sort: sort,
				OnDiff: func(id string) { log("Diff " + id) }}).Style(s.Height(320))
		})
	})
}

func motionToolsDemo(log func(string)) {
	selected := ui.NewSignal("")
	disabled, empty := ui.NewSignal(false), ui.NewSignal(false)
	all := ui.NewSignalFunc([]feedback.AgentTool{
		{Name: "web_search", Description: "Search the web", Enabled: true, Params: []feedback.ToolParam{
			{Name: "query", Type: "string", Required: true, Description: "What to look for"}, {Name: "limit", Type: "integer"}}},
		{Name: "read_file", Description: "Read a local file", Params: []feedback.ToolParam{{Name: "path", Type: "string", Required: true}}},
		{Name: "run_shell", Description: "Run a shell command", Params: []feedback.ToolParam{{Name: "command", Type: "string", Required: true}, {Name: "timeout", Type: "number"}}},
	}, nil)
	tools := func() []feedback.AgentTool {
		if empty.Get() {
			return nil
		}
		return all.Get()
	}
	motionSelected(selected, log)
	motionDemo(func() {
		motionCheck(disabled, "Disabled", log)
		motionCheck(empty, "Empty", log)
	}, func() {
		feedback.ToolRegistryPanel(selected, tools, feedback.ToolRegistryPanelOptions{OnToggle: func(name string, on bool) {
			log(fmt.Sprintf("%s enabled=%v", name, on))
			next := append([]feedback.AgentTool(nil), all.Peek()...)
			for i := range next {
				if next[i].Name == name {
					next[i].Enabled = on
				}
			}
			all.Set(next)
		}}).Disabled(disabled).Style(s.Height(320))
	})
}
