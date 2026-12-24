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

func ExampleToaster() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if input.Button(c, "Delete note", input.ButtonOptions{Variant: input.Danger}).Clicked() {
			feedback.ShowToast(c, feedback.ToastMessage{ID: "note-1", Message: "Note deleted", Action: "Undo"})
		}
		if r := feedback.Toaster(c); r.Action == "note-1" {
			// restore the note
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleProgress() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		ui.Column(c).Padding(16).Gap(16).Children(func() {
			feedback.Progress(c, 0.62, feedback.ProgressOptions{Label: "Uploading", ShowValue: true})
			feedback.Progress(c, 0, feedback.ProgressOptions{Shape: feedback.ProgressRing, Indeterminate: true, Label: "Connecting"})
			feedback.Meter(c, 93, feedback.MeterOptions{
				Max: 100, Label: "Disk", ShowValue: true,
				Levels: &ui.MeterLevels{Warning: 70, Critical: 90},
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleSkeleton() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		ui.Row(c).Padding(16).Gap(12).Children(func() {
			feedback.Skeleton(c, feedback.SkeletonOptions{Shape: feedback.SkeletonCircle})
			ui.Column(c).Grow(1).Children(func() {
				feedback.Skeleton(c, feedback.SkeletonOptions{Lines: 2})
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleInterruptButton() {
	running, stopping := true, false
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := feedback.InterruptButton(c, running, feedback.InterruptButtonOptions{Confirm: true, Interrupting: stopping})
		if r.Changed() {
			stopping = true // cancel the run, then clear running and stopping
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCostBreakdown() {
	var state feedback.CostBreakdownState
	items := []feedback.CostItem{
		{Model: "opus", Tool: "search", InputTokens: 1000, OutputTokens: 200, Cost: 0.30},
		{Model: "haiku", Tool: "search", InputTokens: 4000, OutputTokens: 500, Cost: 0.05},
	}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		feedback.CostBreakdown(c, &state, items, feedback.CostBreakdownOptions{GroupBy: feedback.CostByModel}).Element.Height(260)
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleToolRegistryPanel() {
	var state data.ListState[string]
	tools := []feedback.AgentTool{{Name: "web_search", Description: "Search the web", Enabled: true,
		Params: []feedback.ToolParam{{Name: "query", Type: "string", Required: true}}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := feedback.ToolRegistryPanel(c, &state, tools, feedback.ToolRegistryPanelOptions{})
		r.Element.Height(260)
		if name, on, ok := r.Toggled(); ok && name == tools[0].Name {
			tools[0].Enabled = on
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleDotsLoader() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		feedback.DotsLoader(c, feedback.LoaderOptions{Label: "Thinking", ShowLabel: true})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleBarsLoader() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		feedback.BarsLoader(c, feedback.LoaderOptions{Size: 20, Label: "Indexing"})
	}
	ui.Render(view, 400, 300, 1)
}

func ExamplePulseLoader() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		feedback.PulseLoader(c, feedback.LoaderOptions{Label: "Listening", ShowLabel: true})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleOrbitLoader() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		feedback.OrbitLoader(c, feedback.LoaderOptions{Size: 24, Label: "Connecting"})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleWaveLoader() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		feedback.WaveLoader(c, feedback.LoaderOptions{Label: "Speaking", ShowLabel: true})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCountUp() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		feedback.CountUp(c, 12840, feedback.CountUpOptions{Duration: 800 * time.Millisecond})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTypewriter() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := feedback.Typewriter(c, "The court assembles at dusk.", feedback.TypewriterOptions{Speed: 30, Skippable: true})
		if r.Changed() {
			// show the next message
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleShimmerText() {
	thinking := true
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		feedback.ShimmerText(c, "Thinking…", feedback.ShimmerTextOptions{Active: thinking})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleStagger() {
	guests := []string{"Sakiko", "Uika", "Mutsumi"}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		feedback.Stagger(c, len(guests), feedback.StaggerOptions{}, func(i int) {
			ui.Text(c, guests[i])
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleLayoutTransition() {
	open := false
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		feedback.LayoutTransition(c, feedback.LayoutTransitionOptions{Clip: true}, func() {
			ui.Text(c, "Program")
			if open {
				ui.Text(c, "Overture · Masquerade · Finale")
			}
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleBlinkHighlight() {
	price := 101.5
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		feedback.BlinkHighlight(c, price, feedback.BlinkHighlightOptions{})
	}
	ui.Render(view, 400, 300, 1)
}
