package main

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
)

func splitButtonDemo(log func(string)) {
	variant, disabled := ui.NewSignal(false), ui.NewSignal(false)
	feedbackColumn(func() {
		feedbackSection("Parameters", func() {
			ui.Row().Style(s.Gap(16)).Children(func() {
				ui.Checkbox(variant, "Secondary")
				ui.Checkbox(disabled, "Disabled")
			})
		})
		feedbackSection("Live", func() {
			ui.Row().Children(func() {
				ui.DynamicOn(variant.Get, func(secondary bool) {
					v := input.Primary
					if secondary {
						v = input.Secondary
					}
					overlay.SplitButton("Save", func() { log("split button: main action") }, overlay.SplitButtonOptions{Variant: v}, func(m *overlay.PopupMenu) {
						for _, it := range []string{"Save as…", "Save a copy", "Save all"} {
							m.Item(it, overlay.PopupMenuItemOptions{}, func() { log("split button: menu " + it) })
						}
					}).Disabled(disabled)
				})
			})
		})
	})
}

func copyButtonDemo(log func(string)) {
	text, disabled := ui.NewSignal("https://example.com/invite/42"), ui.NewSignal(false)
	feedbackColumn(func() {
		feedbackSection("Parameters", func() {
			ui.TextInput(text).Style(s.Width(320))
			ui.Checkbox(disabled, "Disabled")
		})
		feedbackSection("Live", func() {
			ui.Row().Style(s.Gap(12)).Children(func() {
				input.CopyButton(text, input.CopyButtonOptions{OnCopy: func() {
					log(fmt.Sprintf("copy button: copied %d characters", len([]rune(text.Peek()))))
				}}).Disabled(disabled)
				input.CopyButton(text, input.CopyButtonOptions{Label: "Copy link", OnCopy: func() { log("copy button: copied with label") }}).
					Disabled(disabled)
			})
		})
	})
}

func holdToConfirmDemo(log func(string)) {
	seconds, disabled, deleted := ui.NewSignal(1.5), ui.NewSignal(false), ui.NewSignal(0)
	feedbackColumn(func() {
		feedbackSection("Parameters", func() {
			feedbackRow(12, func() {
				ui.Text(func() string { return fmt.Sprintf("Hold %.1f s", seconds.Get()) })
				ui.Slider(seconds, 0.5, 4).Style(s.Width(200))
			})
			ui.Checkbox(disabled, "Disabled")
		})
		feedbackSection("Live (turn on reduced motion to see the countdown text)", func() {
			ui.Row().Children(func() {
				input.HoldToConfirm("Delete project", func() {
					deleted.Set(deleted.Peek() + 1)
					log("hold to confirm: confirmed")
				}, input.HoldToConfirmOptions{Duration: func() time.Duration { return time.Duration(seconds.Get() * float64(time.Second)) }}).
					Disabled(disabled)
			})
			ui.Text(func() string { return fmt.Sprintf("Confirmed %d times", deleted.Get()) })
		})
	})
}

func bulkActionBarDemo(log func(string)) {
	var picked [6]*ui.Signal[bool]
	for i := range picked {
		picked[i] = ui.NewSignal(i == 0 || i == 2)
	}
	disabled := ui.NewSignal(false)
	count := func() int {
		n := 0
		for _, p := range picked {
			if p.Get() {
				n++
			}
		}
		return n
	}
	feedbackColumn(func() {
		feedbackSection("Rows", func() {
			for i, p := range picked {
				ui.Checkbox(p, fmt.Sprintf("Invoice %d", 1001+i)).OnChange(func() { log(fmt.Sprintf("bulk bar: row %d %v", i, p.Peek())) })
			}
			ui.Checkbox(disabled, "Disable the bar")
		})
		input.BulkActionBar(count, func() {
			input.Button("Archive", func() { log(fmt.Sprintf("bulk bar: archive %d", count())) }, input.ButtonOptions{Variant: feedbackSecondary})
			input.Button("Delete", func() { log(fmt.Sprintf("bulk bar: delete %d", count())) },
				input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Danger }})
		}).Disabled(disabled).OnChange(func() {
			for _, p := range picked {
				p.Set(false)
			}
			log("bulk bar: cleared")
		})
	})
}

func scrubInputDemo(log func(string)) {
	opacity, size, disabled := ui.NewSignal(0.6), ui.NewSignal(14.0), ui.NewSignal(false)
	feedbackColumn(func() {
		ui.Checkbox(disabled, "Disabled")
		feedbackSection("Drag a label sideways, or type", func() {
			root, _ := input.ScrubInput("Opacity", opacity, input.ScrubInputOptions{Max: 1, Step: 0.05})
			root.Disabled(disabled).OnChange(func() { log(fmt.Sprintf("scrub: opacity %.2f", opacity.Peek())) })
			root, _ = input.ScrubInput("Size", size, input.ScrubInputOptions{Min: 8, Max: 72})
			root.Disabled(disabled).OnChange(func() { log(fmt.Sprintf("scrub: size %.0f", size.Peek())) })
		})
	})
}

func currencyInputDemo(log func(string)) {
	cents, yen, disabled := ui.NewSignal(int64(123450)), ui.NewSignal(int64(98000)), ui.NewSignal(false)
	feedbackColumn(func() {
		ui.Checkbox(disabled, "Disabled")
		feedbackSection("Live", func() {
			ui.Row().Style(s.Gap(12)).Children(func() {
				root, _ := input.CurrencyInput(cents, input.CurrencyInputOptions{Symbol: "$", Label: "Price"})
				root.Disabled(disabled).OnChange(func() { log(fmt.Sprintf("currency: %d cents", cents.Peek())) })
				root, _ = input.CurrencyInput(yen, input.CurrencyInputOptions{Symbol: "¥", NoFraction: true, Label: "Yen"})
				root.Disabled(disabled).OnChange(func() { log(fmt.Sprintf("currency: %d yen", yen.Peek())) })
			})
			ui.Text(func() string {
				return "Stored as " + input.CurrencyFormat(cents.Get(), 2, true) + " and " + input.CurrencyFormat(yen.Get(), 0, true)
			})
		})
	})
}

func maskedInputDemo(log func(string)) {
	masks := []string{"(999) 999-9999", "9999 9999 9999 9999", "99/99/9999", "aa-9999"}
	mask, value, disabled := ui.NewSignal(0), ui.NewSignal(""), ui.NewSignal(false)
	feedbackColumn(func() {
		feedbackSection("Parameters", func() {
			ui.Segmented(mask, masks...).OnChange(func() {
				value.Set("")
				log("masked: mask " + masks[mask.Peek()])
			})
			ui.Checkbox(disabled, "Disabled")
		})
		feedbackSection("Live (try an input method: nothing commits until it does)", func() {
			root, _ := input.MaskedInput(value, input.MaskedInputOptions{Mask: func() string { return masks[mask.Get()] }, Label: "Masked field",
				OnSubmit: func() { log("masked: submitted") }})
			root.Disabled(disabled).Style(s.Width(260)).OnChange(func() {
				log(fmt.Sprintf("masked: %d characters filled", len([]rune(value.Peek()))))
			})
		})
	})
}

func choiceChipsDemo(log func(string)) {
	value := ui.NewSignalFunc([]string{"open"}, nil)
	multiple, disabled := ui.NewSignal(true), ui.NewSignal(false)
	items := []input.ToggleItem[string]{{Value: "open", Label: "Open"}, {Value: "draft", Label: "Draft"}, {Value: "review", Label: "In review"}, {Value: "closed", Label: "Closed", Disabled: true}, {Value: "merged", Label: "Merged"}}
	feedbackColumn(func() {
		feedbackSection("Parameters", func() {
			ui.Row().Style(s.Gap(16)).Children(func() {
				ui.Checkbox(multiple, "Multiple").OnChange(func() {
					if v := value.Peek(); !multiple.Peek() && len(v) > 1 {
						value.Set(v[:1:1])
					}
				})
				ui.Checkbox(disabled, "Disabled")
			})
		})
		feedbackSection("Live", func() {
			ui.DynamicOn(multiple.Get, func(many bool) {
				input.ChoiceChips(value, items, input.ChoiceChipsOptions{Multiple: many, Label: "Status"}).Disabled(disabled).OnChange(func() {
					log(fmt.Sprintf("chips: %v", value.Peek()))
				})
			})
		})
	})
}

func knobDemo(log func(string)) {
	gain, mix, disabled := ui.NewSignal(35.0), ui.NewSignal(0.5), ui.NewSignal(false)
	feedbackColumn(func() {
		ui.Checkbox(disabled, "Disabled")
		ui.Row().Style(s.Gap(32)).Children(func() {
			input.Knob(gain, input.KnobOptions{Label: "Gain", Ticks: 11}).Disabled(disabled).OnChange(func() {
				log(fmt.Sprintf("knob: gain %.1f", gain.Peek()))
			})
			input.Knob(mix, input.KnobOptions{Max: 1, Step: 0.1, Size: 72, Label: "Mix"}).Disabled(disabled).OnChange(func() {
				log(fmt.Sprintf("knob: mix %.1f", mix.Peek()))
			})
		})
	})
}

func verticalSliderDemo(log func(string)) {
	var levels [4]*ui.Signal[float64]
	for i, v := range [4]float64{40, 70, 20, 90} {
		levels[i] = ui.NewSignal(v)
	}
	showValue, disabled := ui.NewSignal(true), ui.NewSignal(false)
	feedbackColumn(func() {
		ui.Row().Style(s.Gap(16)).Children(func() {
			ui.Checkbox(showValue, "Show value")
			ui.Checkbox(disabled, "Disabled")
		})
		ui.Row().Style(s.Gap(16)).Children(func() {
			ui.DynamicOn(showValue.Get, func(show bool) {
				for i, level := range levels {
					opts := input.VerticalSliderOptions{Step: 10, ShowValue: show, Label: fmt.Sprintf("Band %d", i+1)}
					if i == 0 {
						opts.Marks = []input.SliderMark{{Value: 0, Label: "0"}, {Value: 50, Label: "50"}, {Value: 100, Label: "100"}}
					}
					input.VerticalSlider(level, opts).Disabled(disabled).OnChange(func() {
						log(fmt.Sprintf("vertical slider: band %d = %.0f", i+1, level.Peek()))
					})
				}
			})
		})
	})
}
