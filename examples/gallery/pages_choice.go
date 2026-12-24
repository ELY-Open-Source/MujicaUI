package main

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

const choiceCategory = "Choices"

var choicePages = []page{
	{ID: "031", Name: "Switch", ZhName: "开关", Category: choiceCategory, Demo: switchDemo, Code: `wifi := ui.NewSignal(true)
view := func() {
	core.Use(nil, func() {
		input.Switch(wifi, "Wi-Fi", input.SwitchOptions{}).OnChange(func() {
			log.Println("Wi-Fi:", wifi.Peek())
		})
	})
}`, Keys: "Tab focuses the switch; Space turns it over."},
	{ID: "032", Name: "Toggle", ZhName: "切换按钮", Category: choiceCategory, Demo: toggleDemo, Code: `bold := ui.NewSignal(false)
view := func() {
	core.Use(nil, func() {
		input.Toggle(bold, "", input.ToggleOptions{Icon: icons.Must("bold"), Label: "Bold"})
	})
}`, Keys: "Tab focuses the toggle; Space or Enter presses or releases it."},
	{ID: "033", Name: "ToggleGroup", ZhName: "切换按钮组", Category: choiceCategory, Demo: toggleGroupDemo, Code: `align := ui.NewSignalFunc([]string{"left"}, slices.Equal[[]string])
items := []input.ToggleItem[string]{
	{Value: "left", Label: "Left"},
	{Value: "center", Label: "Center"},
	{Value: "right", Label: "Right"},
}
view := func() {
	core.Use(nil, func() {
		input.ToggleGroup(align, items, input.ToggleGroupOptions{Label: "Align"})
	})
}`, Keys: "Tab enters the group at the first enabled item, later at the last focused one; Left/Right (Up/Down when vertical), Home and End move; Space presses."},
	{ID: "034", Name: "Slider", ZhName: "滑块", Category: choiceCategory, Demo: sliderDemo, Code: `volume := ui.NewSignal(40.0)
view := func() {
	core.Use(nil, func() {
		input.Slider(volume, input.SliderOptions{Step: 5, ShowValue: true, Label: "Volume"})
	})
}`, Keys: "Arrows move one step, Home and End go to the ends; the move applies when the key is released."},
	{ID: "035", Name: "RangeSlider", ZhName: "范围滑块", Category: choiceCategory, Demo: rangeSliderDemo, Code: `low, high := ui.NewSignal(20.0), ui.NewSignal(80.0)
view := func() {
	core.Use(nil, func() {
		input.RangeSlider(low, high, input.RangeSliderOptions{Step: 10, Label: "Price"})
	})
}`, Keys: "Tab moves between the two thumbs; arrows move one step; Home and End go as far as the other thumb allows."},
	{ID: "036", Name: "Select", ZhName: "选择器", Category: choiceCategory, Demo: selectDemo, Code: `plan := ui.NewSignal("")
options := []input.SelectOption[string]{
	{Value: "free", Label: "Free"},
	{Value: "pro", Label: "Pro"},
	{Value: "team", Label: "Team", Disabled: true},
}
view := func() {
	core.Use(nil, func() {
		input.Select(plan, options, input.SelectOptions{Clearable: true, Label: "Plan"})
	})
}`, Keys: "Enter, Space, Up or Down open; arrows, Home, End move; Enter chooses; Escape closes; typing letters on the closed select jumps to a match; Backspace/Delete clear when Clearable."},
	{ID: "037", Name: "MultiSelect", ZhName: "多选选择器", Category: choiceCategory, Demo: multiSelectDemo, Code: `tags := ui.NewSignalFunc([]int{1}, slices.Equal[[]int])
options := []input.SelectOption[int]{
	{Value: 1, Label: "Rose"},
	{Value: 2, Label: "Lily"},
	{Value: 3, Label: "Iris"},
}
view := func() {
	core.Use(nil, func() {
		input.MultiSelect(tags, options, input.MultiSelectOptions{Max: 2, Label: "Flowers"})
	})
}`, Keys: "Enter, Space or Down open with the search focused; Down enters the list; Up/Down move; Space checks; Escape closes; Backspace on the field removes the last tag."},
	{ID: "038", Name: "Combobox", ZhName: "组合框", Category: choiceCategory, Demo: comboboxDemo, Code: `font := ui.NewSignal("")
fonts := []string{"Garamond", "Georgia", "Didot"}
view := func() {
	core.Use(nil, func() {
		input.Combobox(font, fonts, input.ComboboxOptions{AllowCustom: true, Label: "Font",
			OnQuery: func(query string) { log.Println("search:", query) }})
	})
}`, Keys: "Typing filters; Down opens or moves; Up moves; Enter chooses; Escape closes; Tab leaves (keeping typed text with AllowCustom)."},
	{ID: "039", Name: "Cascader", ZhName: "级联选择", Category: choiceCategory, Demo: cascaderDemo, Code: `path := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
level := func(p []string) input.CascaderLevel {
	if len(p) == 0 {
		return input.CascaderLevel{Nodes: []input.CascaderNode{{Value: "fr", Label: "France"}}}
	}
	return input.CascaderLevel{Nodes: []input.CascaderNode{{Value: "paris", Label: "Paris", Leaf: true}}}
}
view := func() {
	core.Use(nil, func() {
		input.Cascader(path, input.CascaderOptions{Level: level, Label: "City"})
	})
}`, Keys: "Enter, Space or Down open; Up/Down move in a column; Right opens a branch; Left goes back; Enter chooses; Escape closes."},
	{ID: "040", Name: "TreeSelect", ZhName: "树选择", Category: choiceCategory, Demo: treeSelectDemo, Code: `roles := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
nodes := []input.TreeSelectNode{
	{ID: "court", Label: "Court", Children: []input.TreeSelectNode{
		{ID: "king", Label: "King"},
		{ID: "queen", Label: "Queen"},
	}},
}
view := func() {
	core.Use(nil, func() {
		input.TreeSelect(roles, nodes, input.TreeSelectOptions{Multiple: true, Label: "Roles"})
	})
}`, Keys: "Enter, Space or Down open with the search focused; Down enters the tree; Up/Down move; Right expands or enters; Left collapses or goes to the parent; Space checks; Escape closes."},
}

// choiceDemo lays out a demo: parameter controls, then the samples.
func choiceDemo(controls, samples func()) {
	k := core.Tokens()
	ui.Column().Style(s.Gap(20), s.Align(s.Start)).Children(func() {
		heading := s.Of(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.TextColor(k.Text))
		ui.Text("Parameters").Style(heading)
		ui.Row().Style(s.Gap(20), s.Wrap(true), s.Align(s.Center)).Children(controls)
		ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(k.Ornament))
		ui.Text("States").Style(heading)
		ui.Column().Style(s.Gap(16), s.Align(s.Start)).Children(samples)
	})
}

// choiceFlag is a parameter switch that logs its change.
func choiceFlag(on *ui.Signal[bool], label string, log func(string)) {
	input.Switch(on, label, input.SwitchOptions{}).OnChange(func() { log(fmt.Sprintf("%s = %v", label, on.Peek())) })
}

// choiceLabeled shows a caption above a sample.
func choiceLabeled[L ui.StringValue](caption L, fn func()) {
	ui.Column().Style(s.Gap(6)).Children(func() {
		ui.Text(caption).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(core.Tokens().TextMuted))
		fn()
	})
}

// choiceDelay is how long the demos' pretend server takes.
const choiceDelay = 700 * time.Millisecond

// choiceDue runs done once, d after the time in at, while the view that asked lasts; a zero time is no request.
func choiceDue(at *ui.Signal[time.Time], d time.Duration, done func()) {
	c := ui.Current()
	ui.Effect(func() {
		if t := at.Get(); !t.IsZero() {
			ui.OnCleanup(c.After(d-c.Now().Sub(t), done))
		}
	})
}
