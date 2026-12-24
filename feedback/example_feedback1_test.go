package feedback_test

import (
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/feedback"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func ExampleToaster() {
	view := func() {
		input.Button("Delete note", func() {
			feedback.ShowToast(feedback.ToastMessage{ID: "note-1", Message: "Note deleted", Action: "Undo"})
		}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Danger }})
		// Last in the view:
		feedback.Toaster(feedback.ToasterOptions{OnAction: func(id string) {
			if id == "note-1" {
				// restore the note
			}
		}})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleProgress() {
	view := func() {
		ui.Column().Style(s.Padding(16), s.Gap(16)).Children(func() {
			feedback.Progress(0.62, feedback.ProgressOptions{Label: "Uploading", ShowValue: true})
			feedback.Progress(0, feedback.ProgressOptions{Shape: feedback.ProgressRing, Indeterminate: func() bool { return true }, Label: "Connecting"})
			feedback.Meter(93, feedback.MeterOptions{
				Max: 100, Label: "Disk", ShowValue: true,
				Levels: &ui.MeterLevels{Warning: 70, Critical: 90},
			})
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleSkeleton() {
	view := func() {
		ui.Row().Style(s.Padding(16), s.Gap(12)).Children(func() {
			feedback.Skeleton(feedback.SkeletonOptions{Shape: feedback.SkeletonCircle})
			ui.Column().Style(s.Grow(1)).Children(func() {
				feedback.Skeleton(feedback.SkeletonOptions{Lines: 2})
			})
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleInterruptButton() {
	running, stopping := ui.NewSignal(true), ui.NewSignal(false)
	view := func() {
		feedback.InterruptButton(running, func() {
			stopping.Set(true) // cancel the run, then clear running and stopping
		}, feedback.InterruptButtonOptions{Confirm: true, Interrupting: stopping.Get})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleCostBreakdown() {
	selected := ui.NewSignal("")
	items := []feedback.CostItem{
		{Model: "opus", Tool: "search", InputTokens: 1000, OutputTokens: 200, Cost: 0.30},
		{Model: "haiku", Tool: "search", InputTokens: 4000, OutputTokens: 500, Cost: 0.05},
	}
	view := func() {
		feedback.CostBreakdown(selected, items, feedback.CostBreakdownOptions{GroupBy: func() feedback.CostGroup { return feedback.CostByModel }}).Style(s.Height(260))
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleToolRegistryPanel() {
	selected := ui.NewSignal("")
	tools := ui.NewSignalFunc([]feedback.AgentTool{{Name: "web_search", Description: "Search the web", Enabled: true,
		Params: []feedback.ToolParam{{Name: "query", Type: "string", Required: true}}}}, nil)
	view := func() {
		feedback.ToolRegistryPanel(selected, tools, feedback.ToolRegistryPanelOptions{OnToggle: func(name string, on bool) {
			next := slices.Clone(tools.Peek())
			for i := range next {
				if next[i].Name == name {
					next[i].Enabled = on
				}
			}
			tools.Set(next)
		}}).Style(s.Height(260))
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleDotsLoader() {
	view := func() {
		feedback.DotsLoader(feedback.LoaderOptions{Label: "Thinking", ShowLabel: true})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleBarsLoader() {
	view := func() {
		feedback.BarsLoader(feedback.LoaderOptions{Size: 20, Label: "Indexing"})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExamplePulseLoader() {
	view := func() {
		feedback.PulseLoader(feedback.LoaderOptions{Label: "Listening", ShowLabel: true})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleOrbitLoader() {
	view := func() {
		feedback.OrbitLoader(feedback.LoaderOptions{Size: 24, Label: "Connecting"})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleWaveLoader() {
	view := func() {
		feedback.WaveLoader(feedback.LoaderOptions{Label: "Speaking", ShowLabel: true})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleCountUp() {
	view := func() {
		feedback.CountUp(12840, feedback.CountUpOptions{Duration: 800 * time.Millisecond})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleTypewriter() {
	view := func() {
		feedback.Typewriter("The court assembles at dusk.", feedback.TypewriterOptions{Speed: 30, Skippable: true, OnDone: func() {
			// show the next message
		}})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleShimmerText() {
	thinking := ui.NewSignal(true)
	view := func() {
		feedback.ShimmerText("Thinking…", feedback.ShimmerTextOptions{Active: thinking.Get})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleStagger() {
	guests := []string{"Sakiko", "Uika", "Mutsumi"}
	view := func() {
		feedback.Stagger(guests, func(name string) string { return name }, feedback.StaggerOptions{}, func(name string) {
			ui.Text(name)
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleLayoutTransition() {
	open := ui.NewSignal(false)
	view := func() {
		feedback.LayoutTransition(feedback.LayoutTransitionOptions{Clip: true}, func() {
			ui.Text("Program")
			ui.Show(open.Get, func() {
				ui.Text("Overture · Masquerade · Finale")
			})
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}

func ExampleBlinkHighlight() {
	price := ui.NewSignal(101.5)
	view := func() {
		feedback.BlinkHighlight(price, feedback.BlinkHighlightOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
}
