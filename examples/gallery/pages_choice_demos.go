package main

import (
	"fmt"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func switchDemo(log func(string)) {
	wifi, pending := ui.NewSignal(true), ui.NewSignal(false)
	disabled, loading := ui.NewSignal(false), ui.NewSignal(false)
	at := ui.NewSignal(time.Time{})
	c := ui.Current()
	choiceDemo(func() {
		choiceFlag(disabled, "Disabled", log)
		choiceFlag(loading, "Loading", log)
	}, func() {
		input.Switch(wifi, "Wi-Fi", input.SwitchOptions{Loading: loading.Get}).Disabled(disabled).OnChange(func() {
			log(fmt.Sprintf("Wi-Fi changed: %v", wifi.Peek()))
		})
		// A caller applying the change: loading for a moment, then done.
		choiceDue(at, time.Second, func() {
			at.Set(time.Time{})
			log("Backup saved")
		})
		input.Switch(pending, "Backup (saves for 1 s)", input.SwitchOptions{Loading: func() bool { return !at.Get().IsZero() }}).OnChange(func() {
			at.Set(c.Now())
			log(fmt.Sprintf("Backup requested: %v", pending.Peek()))
		})
		ui.Row().Style(s.Gap(24)).Children(func() {
			input.Switch(ui.NewSignal(false), "Disabled off", input.SwitchOptions{}).Disabled(true)
			input.Switch(ui.NewSignal(true), "Disabled on", input.SwitchOptions{}).Disabled(true)
		})
	})
}

func toggleDemo(log func(string)) {
	bold, italic, underline, disabled := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	choiceDemo(func() {
		choiceFlag(disabled, "Disabled", log)
	}, func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			for _, t := range []struct {
				on         *ui.Signal[bool]
				label, ico string
			}{{bold, "Bold", "bold"}, {italic, "Italic", "italic"}, {underline, "Underline", "underline"}} {
				input.Toggle(t.on, "", input.ToggleOptions{Icon: icons.Must(t.ico), Label: t.label}).Disabled(disabled).OnChange(func() {
					log(fmt.Sprintf("%s: %v", t.label, t.on.Peek()))
				})
			}
		})
		input.Toggle(bold, "Bold text", input.ToggleOptions{}).Disabled(disabled).OnChange(func() {
			log(fmt.Sprintf("Bold: %v", bold.Peek()))
		})
	})
}

func toggleGroupDemo(log func(string)) {
	value := ui.NewSignalFunc([]string{"left"}, slices.Equal[[]string])
	multiple, allowEmpty := ui.NewSignal(false), ui.NewSignal(false)
	vertical, disabled := ui.NewSignal(false), ui.NewSignal(false)
	items := []input.ToggleItem[string]{
		{Value: "left", Label: "Left"}, {Value: "center", Label: "Center"},
		{Value: "right", Label: "Right"}, {Value: "justify", Label: "Justify", Disabled: true},
	}
	choiceDemo(func() {
		input.Switch(multiple, "Multiple", input.SwitchOptions{}).OnChange(func() {
			v := value.Peek()
			value.Set(v[:min(len(v), 1)])
			log(fmt.Sprintf("Multiple = %v", multiple.Peek()))
		})
		choiceFlag(allowEmpty, "AllowEmpty", log)
		choiceFlag(vertical, "Vertical", log)
		choiceFlag(disabled, "Disabled", log)
	}, func() {
		type flags struct{ multiple, allowEmpty, vertical bool }
		ui.DynamicOn(func() flags { return flags{multiple.Get(), allowEmpty.Get(), vertical.Get()} }, func(f flags) {
			opts := input.ToggleGroupOptions{Multiple: f.multiple, AllowEmpty: f.allowEmpty, Vertical: f.vertical, Label: "Align"}
			input.ToggleGroup(value, items, opts).Disabled(disabled).OnChange(func() { log(fmt.Sprintf("value: %v", value.Peek())) })
		})
		ui.Text(func() string { return fmt.Sprintf("Value: %v", value.Get()) }).Style(s.TextColor(core.Tokens().TextMuted))
	})
}

func sliderDemo(log func(string)) {
	value, step := ui.NewSignal(40.0), ui.NewSignal(5.0)
	marksOn, showValue, disabled := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(false)
	choiceDemo(func() {
		choiceFlag(marksOn, "Marks", log)
		choiceFlag(showValue, "ShowValue", log)
		choiceFlag(disabled, "Disabled", log)
		choiceLabeled(func() string { return fmt.Sprintf("Step %v", step.Get()) }, func() {
			input.Slider(step, input.SliderOptions{Max: 25, Step: 5, Label: "Step"}).OnChange(func() {
				log(fmt.Sprintf("Step = %v", step.Peek()))
			})
		})
	}, func() {
		ui.Column().Style(s.Width(360)).Children(func() {
			type flags struct {
				marks, showValue bool
				step             float64
			}
			ui.DynamicOn(func() flags { return flags{marksOn.Get(), showValue.Get(), step.Get()} }, func(f flags) {
				var marks []input.SliderMark
				if f.marks {
					for v := 0.0; v <= 100; v += 25 {
						marks = append(marks, input.SliderMark{Value: v, Label: fmt.Sprint(v)})
					}
				}
				opts := input.SliderOptions{Step: f.step, Marks: marks, ShowValue: f.showValue, Label: "Volume"}
				input.Slider(value, opts).Disabled(disabled).OnChange(func() { log(fmt.Sprintf("Volume: %v", value.Peek())) })
			})
		})
		ui.Text(func() string { return fmt.Sprintf("Value: %v", value.Get()) }).Style(s.TextColor(core.Tokens().TextMuted))
	})
}

func rangeSliderDemo(log func(string)) {
	low, high := ui.NewSignal(20.0), ui.NewSignal(80.0)
	showValue, disabled, marksOn := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
	choiceDemo(func() {
		choiceFlag(marksOn, "Marks", log)
		choiceFlag(showValue, "ShowValue", log)
		choiceFlag(disabled, "Disabled", log)
	}, func() {
		ui.Column().Style(s.Width(360)).Children(func() {
			type flags struct{ marks, showValue bool }
			ui.DynamicOn(func() flags { return flags{marksOn.Get(), showValue.Get()} }, func(f flags) {
				var marks []input.SliderMark
				if f.marks {
					marks = []input.SliderMark{{Value: 0, Label: "£0"}, {Value: 500, Label: "£500"}, {Value: 1000, Label: "£1000"}}
				}
				opts := input.RangeSliderOptions{Max: 1000, Step: 50, Marks: marks, ShowValue: f.showValue, Label: "Price",
					Format: func(v float64) string { return fmt.Sprintf("£%.0f", v) }}
				input.RangeSlider(low, high, opts).Disabled(disabled).OnChange(func() {
					log(fmt.Sprintf("Price: %v–%v", low.Peek(), high.Peek()))
				})
			})
		})
		ui.Text(func() string { return fmt.Sprintf("Range: £%.0f – £%.0f", low.Get(), high.Get()) }).Style(s.TextColor(core.Tokens().TextMuted))
	})
}
