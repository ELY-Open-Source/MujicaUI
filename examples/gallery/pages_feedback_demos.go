package main

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/feedback"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// feedbackSection titles a part of a demo.
func feedbackSection(title string, fn func()) {
	ui.Column().Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
		ui.Text(title).Style(s.FontSize(theme.CaptionSize), s.TextColor(core.Tokens().TextMuted))
		fn()
	})
}

var feedbackSeverities = []core.Severity{core.SeverityInfo, core.SeveritySuccess, core.SeverityWarning, core.SeverityError}

// feedbackColumn is the column of a whole demo.
func feedbackColumn(fn func()) {
	ui.Column().Style(s.Gap(16), s.Width(s.Fill)).Children(fn)
}

// feedbackRow is a centered row of parameters.
func feedbackRow(gap float32, fn func()) {
	ui.Row().Style(s.Gap(gap), s.Align(s.Center)).Children(fn)
}

// feedbackSecondary is the secondary button variant.
func feedbackSecondary() input.ButtonVariant { return input.Secondary }

func alertDemo(log func(string)) {
	sev := ui.NewSignal(3)
	title, action, closable, open := ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(true)
	type shape struct {
		sev                     int
		title, action, closable bool
	}
	feedbackColumn(func() {
		feedbackSection("Parameters", func() {
			ui.Segmented(sev, "Info", "Success", "Warning", "Error")
			ui.Row().Style(s.Gap(16)).Children(func() {
				ui.Checkbox(title, "Title")
				ui.Checkbox(action, "Action")
				ui.Checkbox(closable, "Closable")
			})
		})
		feedbackSection("Live", func() {
			ui.DynamicOn(func() shape { return shape{sev.Get(), title.Get(), action.Get(), closable.Get()} }, func(sh shape) {
				opts := feedback.AlertOptions{Severity: feedbackSeverities[sh.sev], OnAction: func() { log("alert: action Retry") }}
				if sh.title {
					opts.Title = "Import failed"
				}
				if sh.action {
					opts.Action = "Retry"
				}
				var shown *ui.Signal[bool]
				if sh.closable {
					shown = open
				}
				feedback.Alert(shown, "The archive could not be read.", opts).OnChange(func() { log("alert: closed") })
			})
			ui.Show(func() bool { return closable.Get() && !open.Get() }, func() {
				input.Button("Show again", func() {
					open.Set(true)
					log("alert: reopened")
				}, input.ButtonOptions{Variant: feedbackSecondary})
			})
		})
		feedbackSection("Severities", func() {
			for _, sv := range feedbackSeverities {
				feedback.Alert(nil, "Severity "+sv.String()+" uses its own icon, bar and name.", feedback.AlertOptions{Severity: sv})
			}
		})
	})
}

func toastDemo(log func(string)) {
	sev, action, seconds, note := ui.NewSignal(0), ui.NewSignal(false), ui.NewSignal(5.0), ui.NewSignal("")
	n := 0
	feedbackColumn(func() {
		feedbackSection("Parameters", func() {
			ui.Segmented(sev, "Info", "Success", "Warning", "Error")
			ui.Checkbox(action, "Undo action")
			feedbackRow(12, func() {
				ui.Text(func() string { return fmt.Sprintf("Duration %.0f s (errors stay until closed)", seconds.Get()) })
				ui.Slider(seconds, 1, 10).Style(s.Width(200))
			})
		})
		feedbackSection("Actions", func() {
			ui.Row().Style(s.Gap(12), s.Wrap(true)).Children(func() {
				input.Button("Show toast", func() {
					n++
					m := feedback.ToastMessage{ID: fmt.Sprint(n), Severity: feedbackSeverities[sev.Peek()], Message: fmt.Sprintf("Message %d", n)}
					if action.Peek() {
						m.Action = "Undo"
					}
					if m.Severity != core.SeverityError {
						m.Duration = time.Duration(seconds.Peek() * float64(time.Second))
					}
					feedback.ShowToast(m)
					log("toast: show " + m.ID)
				}, input.ButtonOptions{})
				input.Button("Show five at once", func() {
					for range 5 {
						n++
						feedback.ShowToast(feedback.ToastMessage{ID: fmt.Sprint(n), Message: fmt.Sprintf("Queued %d", n)})
					}
					log("toast: five queued, three visible")
				}, input.ButtonOptions{Variant: feedbackSecondary})
				input.Button("Repeat same ID", func() {
					n++
					feedback.ShowToast(feedback.ToastMessage{ID: "sync", Message: fmt.Sprintf("Synced %d times", n)})
					log("toast: dedupe id sync")
				}, input.ButtonOptions{Variant: feedbackSecondary})
			})
			ui.Text("Type here while toasts appear; the focus stays:")
			ui.TextInput(note).Style(s.Width(320))
		})
	})
	feedback.Toaster(feedback.ToasterOptions{
		OnAction: func(id string) { log("toast: action " + id) },
		OnClose:  func(id string) { log("toast: closed " + id) },
	})
}

func progressDemo(log func(string)) {
	value, meter := ui.NewSignal(0.62), ui.NewSignal(72.0)
	indet, showValue, ring := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(0)
	type shape struct {
		ring      int
		showValue bool
	}
	level := func() float64 { return float64(int(meter.Get())) }
	feedbackColumn(func() {
		feedbackSection("Parameters", func() {
			ui.Segmented(ring, "Linear", "Ring")
			ui.Row().Style(s.Gap(16)).Children(func() {
				ui.Checkbox(indet, "Indeterminate").OnChange(func() { log(fmt.Sprintf("progress: indeterminate %v", indet.Peek())) })
				ui.Checkbox(showValue, "Show value")
			})
			feedbackRow(12, func() {
				ui.Text("Value")
				ui.Slider(value, 0, 1).Style(s.Width(240)).OnChange(func() { log(fmt.Sprintf("progress: value %.2f", value.Peek())) })
			})
		})
		feedbackSection("Progress", func() {
			ui.DynamicOn(func() shape { return shape{ring.Get(), showValue.Get()} }, func(sh shape) {
				feedback.Progress(value, feedback.ProgressOptions{
					Shape: feedback.ProgressShape(sh.ring), Indeterminate: indet.Get, Label: "Uploading", ShowValue: sh.showValue,
				})
			})
		})
		feedbackSection("Meter with thresholds 70 and 90", func() {
			feedbackRow(12, func() {
				ui.Text("Level")
				ui.Slider(meter, 0, 100).Style(s.Width(240)).OnChange(func() { log(fmt.Sprintf("meter: value %.0f", meter.Peek())) })
			})
			feedback.Meter(level, feedback.MeterOptions{Max: 100, Label: "Disk", ShowValue: true, Levels: &ui.MeterLevels{Warning: 70, Critical: 90}})
			feedback.Meter(func() float64 { return 100 - level() }, feedback.MeterOptions{Max: 100, Label: "Battery (low is bad)", ShowValue: true, Levels: &ui.MeterLevels{Warning: 30, Critical: 10}})
		})
	})
}

func spinnerDemo(log func(string)) {
	size, showLabel, active := ui.NewSignal(20.0), ui.NewSignal(true), ui.NewSignal(true)
	type shape struct {
		size              float64
		showLabel, active bool
	}
	feedbackColumn(func() {
		feedbackSection("Parameters", func() {
			feedbackRow(12, func() {
				ui.Text(func() string { return fmt.Sprintf("Size %.0f", size.Get()) })
				ui.Slider(size, 12, 48).Style(s.Width(200))
			})
			ui.Row().Style(s.Gap(16)).Children(func() {
				ui.Checkbox(showLabel, "Show label")
				ui.Checkbox(active, "Loading (unchecked stops the animation)").OnChange(func() { log(fmt.Sprintf("spinner: loading %v", active.Peek())) })
			})
		})
		feedbackSection("Live", func() {
			ui.DynamicOn(func() shape { return shape{size.Get(), showLabel.Get(), active.Get()} }, func(sh shape) {
				if sh.active {
					core.Spinner(core.SpinnerOptions{Size: float32(sh.size), Label: func() string { return "Syncing" }, ShowLabel: sh.showLabel})
				} else {
					ui.Text("Done")
				}
			})
		})
		feedbackSection("In a button", func() {
			input.Button("Saving", func() {}, input.ButtonOptions{Loading: func() bool { return true }})
		})
	})
}

func skeletonDemo(log func(string)) {
	lines, loading := ui.NewSignal(3.0), ui.NewSignal(true)
	type shape struct {
		lines   int
		loading bool
	}
	feedbackColumn(func() {
		feedbackSection("Parameters", func() {
			feedbackRow(12, func() {
				ui.Text(func() string { return fmt.Sprintf("Lines %.0f", lines.Get()) })
				ui.Slider(lines, 1, 6).Style(s.Width(200))
			})
			ui.Checkbox(loading, "Loading").OnChange(func() { log(fmt.Sprintf("skeleton: loading %v", loading.Peek())) })
		})
		feedbackSection("Card (same size loading and loaded)", func() {
			ui.Row().Style(s.Gap(12), s.Padding(16), s.Width(420), s.Background(core.Tokens().Surface), s.Radius(theme.CardRadius)).Children(func() {
				ui.DynamicOn(func() shape { return shape{int(lines.Get()), loading.Get()} }, func(sh shape) {
					if sh.loading {
						feedback.Skeleton(feedback.SkeletonOptions{Shape: feedback.SkeletonCircle})
						ui.Column().Style(s.Grow(1)).Children(func() {
							feedback.Skeleton(feedback.SkeletonOptions{Lines: sh.lines})
						})
						return
					}
					ui.Box().Style(s.Size(40, 40), s.Radius(20), s.Background(core.Tokens().Selection))
					ui.Column().Style(s.Grow(1)).Children(func() {
						for i := range sh.lines {
							ui.Text(fmt.Sprintf("Loaded line %d", i+1)).Style(s.LineHeight(theme.LineHeight))
						}
					})
				})
			})
		})
		feedbackSection("Rect", func() {
			feedback.Skeleton(feedback.SkeletonOptions{Shape: feedback.SkeletonRect, Width: 420, Height: 96})
		})
	})
}
