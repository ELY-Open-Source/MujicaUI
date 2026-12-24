//go:build mujica_old

package feedback_test

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/feedback"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func ExampleUndoToast() {
	open := true
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		feedback.UndoToast(c, &open, "Note deleted", feedback.UndoToastOptions{
			OnUndo: func() {
				// restore the note
			},
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleActivityFeed() {
	events := []feedback.Activity{
		{ID: "1", Actor: "Lin", Action: "commented on", Object: "Quarterly report", Time: time.Now()},
	}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		feedback.ActivityFeed(c, events, feedback.ActivityFeedOptions{}).Size(380, 280)
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleAlert() {
	open := true
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := feedback.Alert(c, &open, "The archive could not be read.", feedback.AlertOptions{
			Severity: core.SeverityError,
			Title:    "Import failed",
			Action:   "Retry",
		})
		if r.Action {
			// retry the import
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleEmptyState() {
	query := "quarterly"
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := feedback.EmptyState(c, feedback.EmptyStateOptions{
			Kind:   feedback.EmptyNoResults,
			Query:  query,
			Action: "Clear search",
		})
		if r.Action {
			query = ""
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleResult() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := feedback.Result(c, feedback.ResultOptions{
			Kind:        feedback.ResultForbidden,
			Description: "You need the Editor role to change billing.",
			Actions:     []string{"Request access", "Go back"},
		})
		switch r.Action {
		case 0: // send the request
		case 1: // navigate back
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleStatusIndicator() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		ui.Row(c).Gap(16).Children(func() {
			feedback.StatusIndicator(c, feedback.StatusSuccess, feedback.StatusIndicatorOptions{Label: "API online"})
			feedback.StatusIndicator(c, feedback.StatusOffline, feedback.StatusIndicatorOptions{})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleNotificationCenter() {
	items := []feedback.Notification{
		{ID: "a", Title: "Build failed", Body: "3 tests failing", Time: "2 min ago", Action: "View log"},
		{ID: "b", Title: "Backup complete", Time: "Yesterday", Read: true},
	}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := feedback.NotificationCenter(c, &items, feedback.NotificationCenterOptions{})
		if r.Action == "a" {
			// open the build log
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleLoadingOverlay() {
	loading := true
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := feedback.LoadingOverlay(c, loading, feedback.LoadingOverlayOptions{Cancel: "Cancel"}, func() {
			ui.Text(c, "Quarterly report")
			input.Button(c, "Export", input.ButtonOptions{})
		})
		if r.Canceled {
			loading = false
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTokenUsageChart() {
	usage := []feedback.TokenUsage{{Label: "Plan", Input: 1200, Output: 300}, {Label: "Write", Input: 2100, Output: 2900}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		feedback.TokenUsageChart(c, usage, feedback.TokenUsageChartOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTraceViewer() {
	var state feedback.TraceViewerState
	spans := []feedback.TraceSpan{
		{ID: "run", Name: "agent.run", End: 900 * time.Millisecond},
		{ID: "plan", Parent: "run", Name: "llm.plan", Start: 10 * time.Millisecond, End: 210 * time.Millisecond,
			Attrs: []feedback.TraceAttr{{Key: "model", Value: "opus"}}},
	}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		feedback.TraceViewer(c, &state, spans, feedback.TraceViewerOptions{}).Element.Height(260)
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleEvalResultTable() {
	var state data.DataTableState[string]
	cases := []feedback.EvalCase{{ID: "c1", Name: "Greets by title", Score: 0.98, Passed: true}, {ID: "c2", Name: "Refuses forgery", Score: 0.41}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := feedback.EvalResultTable(c, &state, cases, feedback.EvalResultTableOptions{})
		r.Table.Element.Height(260)
		if id, ok := r.Diff(); ok {
			_ = id // open expected and actual output side by side
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleShimmer() {
	loading := true
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		feedback.Shimmer(c, loading, feedback.ShimmerOptions{Height: 48}, func() {
			ui.Text(c, "Report ready")
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleReorderTransition() {
	order := []string{"Sakiko", "Uika", "Mutsumi"}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		feedback.ReorderTransition(c, order, feedback.ReorderTransitionOptions{Gap: 4}, func(name string) {
			ui.Text(c, name)
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExamplePresence() {
	show := true
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		feedback.Presence(c, show, feedback.PresenceOptions{Kind: feedback.PresenceSlide}, func() {
			ui.Text(c, "Saved")
		})
	}
	ui.Render(view, 400, 300, 1)
}
