package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/layout"
)

func layoutSplitPaneDemo(log func(string)) {
	split := ui.NewSignal(layout.SplitPaneState{Size: 180})
	vertical, collapsible := ui.NewSignal(false), ui.NewSignal("First")
	minFirst := ui.NewSignal(120.0)
	sides := map[string]layout.SplitPaneSide{"Neither": layout.SplitPaneNeither, "First": layout.SplitPaneFirst, "Second": layout.SplitPaneSecond}
	layoutControls(func() {
		layoutCheck(vertical, "Vertical", log)
		layoutChoice(collapsible, "Collapsible", []string{"Neither", "First", "Second"}, log).OnChange(func() {
			st := split.Peek()
			st.Collapsed = st.Collapsed && collapsible.Peek() != "Neither"
			split.Set(st)
		})
		layoutSlider(minFirst, "Min first", 40, 200, log)
	})
	k := core.Tokens()
	pane := func(title, body string, bg s.Color) func() {
		return func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(6), s.Background(bg)).Children(func() {
				ui.Text(title).Style(s.FontSize(16))
				ui.Text(body).Style(s.TextColor(k.TextMuted))
			})
		}
	}
	ui.Column().Style(s.Margin(16, 0, 0, 0), s.Width(560)).Children(func() {
		layoutFrame(280, func() {
			type shape struct {
				vertical    bool
				collapsible string
				minFirst    float64
			}
			ui.DynamicOn(func() shape { return shape{vertical.Get(), collapsible.Get(), minFirst.Get()} }, func(f shape) {
				was := split.Peek()
				ui.Watch(split.Get, func(v, _ layout.SplitPaneState) { was = v })
				layout.SplitPane(split, layout.SplitPaneOptions{Vertical: f.vertical, MinFirst: float32(f.minFirst), Collapsible: sides[f.collapsible]},
					pane("Files", "Drag the divider, or focus it and use the arrows.", k.Surface),
					pane("Editor", "Enter on the divider folds the collapsible pane.", k.Background),
				).Style(s.Width(s.Fill), s.Height(s.Fill)).OnChange(func() {
					now := split.Peek()
					if now.Size != was.Size {
						log(fmt.Sprintf("resized to %.0f", now.Size))
					}
					if now.Collapsed != was.Collapsed {
						log(fmt.Sprintf("collapsed: %v", now.Collapsed))
					}
				})
			})
		})
	})
}

func layoutAspectRatioDemo(log func(string)) {
	ratio := ui.NewSignal("16 : 9")
	width, height := ui.NewSignal(360.0), ui.NewSignal(220.0)
	ratios := map[string]float32{"1 : 1": 1, "4 : 3": 4.0 / 3, "16 : 9": 16.0 / 9, "3 : 4": 3.0 / 4, "21 : 9": 21.0 / 9}
	layoutControls(func() {
		layoutChoice(ratio, "Ratio", []string{"1 : 1", "4 : 3", "16 : 9", "3 : 4", "21 : 9"}, log)
		layoutSlider(width, "Parent width", 120, 560, log)
		layoutSlider(height, "Parent height", 80, 320, log)
	})
	k := core.Tokens()
	ui.Box().Style(s.Margin(16, 0, 0, 0), s.Width(func() float32 { return float32(width.Get()) }),
		s.Height(func() float32 { return float32(height.Get()) }), s.BorderWidth(1), s.BorderColor(k.Border)).Children(func() {
		ui.DynamicOn(ratio.Get, func(name string) {
			layout.AspectRatio(layout.AspectRatioOptions{Ratio: ratios[name]}, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
					s.Background(k.Surface), s.BorderWidth(1), s.BorderColor(k.Ornament)).Children(func() {
					ui.Text(name).Style(s.TextColor(k.TextMuted))
				})
			})
		})
	})
}

func layoutDividerDemo(log func(string)) {
	vertical, ornament, label := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal("None")
	layoutControls(func() {
		layoutCheck(vertical, "Vertical", log)
		layoutCheck(ornament, "Ornament", log)
		ui.Show(func() bool { return !vertical.Get() }, func() {
			layoutChoice(label, "Label", []string{"None", "Chapter II", "第二章"}, log)
		})
	})
	ui.Column().Style(s.Margin(16, 0, 0, 0), s.Width(480)).Children(func() {
		type line struct {
			vertical, ornament bool
			label              string
		}
		ui.DynamicOn(func() line { return line{vertical.Get(), ornament.Get(), label.Get()} }, func(f line) {
			text := f.label
			if text == "None" || f.vertical {
				text = ""
			}
			opts := layout.DividerOptions{Vertical: f.vertical, Ornament: f.ornament, Label: text}
			sample := func() {
				ui.Text("Overture")
				layout.Divider(opts)
				ui.Text("Aria")
			}
			if f.vertical {
				ui.Row().Style(s.Height(80), s.Gap(16)).Children(sample)
				return
			}
			ui.Column().Style(s.Gap(16)).Children(sample)
		})
	})
}
