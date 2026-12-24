package feedback_test

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/feedback"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func ExampleUndoToast() {
	open := ui.NewSignal(true)
	view := func() {
		feedback.UndoToast(open, "Note deleted", feedback.UndoToastOptions{
			OnUndo: func() {
				// restore the note
			},
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleActivityFeed() {
	events := []feedback.Activity{
		{ID: "1", Actor: "Lin", Action: "commented on", Object: "Quarterly report", Time: time.Now()},
	}
	view := func() {
		feedback.ActivityFeed(events, feedback.ActivityFeedOptions{}).Style(s.Size(380, 280))
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleAlert() {
	open := ui.NewSignal(true)
	view := func() {
		feedback.Alert(open, "The archive could not be read.", feedback.AlertOptions{
			Severity: core.SeverityError,
			Title:    "Import failed",
			Action:   "Retry",
			OnAction: func() {
				// retry the import
			},
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleEmptyState() {
	query := ui.NewSignal("quarterly")
	view := func() {
		feedback.EmptyState(feedback.EmptyStateOptions{
			Kind:     feedback.EmptyNoResults,
			Query:    query.Get,
			Action:   "Clear search",
			OnAction: func() { query.Set("") },
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleResult() {
	view := func() {
		feedback.Result(feedback.ResultOptions{
			Kind:        feedback.ResultForbidden,
			Description: "You need the Editor role to change billing.",
			Actions:     []feedback.ResultAction{{ID: "request", Label: "Request access"}, {ID: "back", Label: "Go back"}},
			OnAction: func(id string) {
				switch id {
				case "request": // send the request
				case "back": // navigate back
				}
			},
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleStatusIndicator() {
	view := func() {
		ui.Row().Style(s.Gap(16)).Children(func() {
			feedback.StatusIndicator(func() feedback.Status { return feedback.StatusSuccess }, feedback.StatusIndicatorOptions{Label: func() string { return "API online" }})
			feedback.StatusIndicator(func() feedback.Status { return feedback.StatusOffline }, feedback.StatusIndicatorOptions{})
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleNotificationCenter() {
	items := ui.NewSignalFunc([]feedback.Notification{
		{ID: "a", Title: "Build failed", Body: "3 tests failing", Time: "2 min ago", Action: "View log"},
		{ID: "b", Title: "Backup complete", Time: "Yesterday", Read: true},
	}, nil)
	view := func() {
		feedback.NotificationCenter(items, feedback.NotificationCenterOptions{OnAction: func(id string) {
			if id == "a" {
				// open the build log
			}
		}})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleLoadingOverlay() {
	loading := ui.NewSignal(true)
	view := func() {
		feedback.LoadingOverlay(loading, feedback.LoadingOverlayOptions{Cancel: "Cancel", OnCancel: func() { loading.Set(false) }}, func() {
			ui.Text("Quarterly report")
			input.Button("Export", func() {}, input.ButtonOptions{})
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleTokenUsageChart() {
	usage := []feedback.TokenUsage{{Label: "Plan", Input: 1200, Output: 300}, {Label: "Write", Input: 2100, Output: 2900}}
	view := func() {
		feedback.TokenUsageChart(usage, feedback.TokenUsageChartOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleTraceViewer() {
	selected := ui.NewSignal("")
	spans := []feedback.TraceSpan{
		{ID: "run", Name: "agent.run", End: 900 * time.Millisecond},
		{ID: "plan", Parent: "run", Name: "llm.plan", Start: 10 * time.Millisecond, End: 210 * time.Millisecond,
			Attrs: []feedback.TraceAttr{{Key: "model", Value: "opus"}}},
	}
	view := func() {
		feedback.TraceViewer(selected, spans, feedback.TraceViewerOptions{}).Style(s.Height(260))
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleEvalResultTable() {
	selected := ui.NewSignal("")
	cases := []feedback.EvalCase{{ID: "c1", Name: "Greets by title", Score: 0.98, Passed: true}, {ID: "c2", Name: "Refuses forgery", Score: 0.41}}
	view := func() {
		feedback.EvalResultTable(selected, cases, feedback.EvalResultTableOptions{OnDiff: func(id string) {
			// open expected and actual output side by side
		}}).Style(s.Height(260))
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleShimmer() {
	loading := ui.NewSignal(true)
	view := func() {
		feedback.Shimmer(loading, feedback.ShimmerOptions{Height: 48}, func() {
			ui.Text("Report ready")
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleReorderTransition() {
	order := ui.NewSignalFunc([]string{"Sakiko", "Uika", "Mutsumi"}, nil)
	view := func() {
		feedback.ReorderTransition(order, feedback.ReorderTransitionOptions{Gap: 4}, func(name string) {
			ui.Text(name)
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExamplePresence() {
	show := ui.NewSignal(true)
	view := func() {
		feedback.Presence(show, feedback.PresenceOptions{Kind: feedback.PresenceSlide}, func() {
			ui.Text("Saved")
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}
