package main

import (
	"fmt"
	"math"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

const inputCategory = "Inputs"

// inputVariants lists the button variants for variant pickers.
var inputVariants = []input.RadioItem[input.ButtonVariant]{
	{Value: input.Primary, Label: "Primary"}, {Value: input.Secondary, Label: "Secondary"},
	{Value: input.Outline, Label: "Outline"}, {Value: input.Ghost, Label: "Ghost"}, {Value: input.Danger, Label: "Danger"},
}

// inputSection titles one part of a demo.
func inputSection(title string, fn func()) {
	ui.Column().Style(s.Gap(8)).Children(func() {
		ui.Text(title).Style(s.FontWeight(600), s.TextColor(core.Tokens().TextMuted))
		fn()
	})
}

// inputFlags builds one checkbox per named flag, logging each toggle.
func inputFlags(log func(string), flags map[string]*ui.Signal[bool], order ...string) {
	ui.Row().Style(s.Gap(16), s.Wrap(true)).Children(func() {
		for _, name := range order {
			flag := flags[name]
			input.Checkbox(flag, name, input.CheckboxOptions{}).
				OnChange(func() { log(fmt.Sprintf("option %s = %v", name, flag.Peek())) })
		}
	})
}

var inputPages = []page{
	{ID: "021", Name: "Button", ZhName: "按钮", Category: inputCategory, Keys: "Tab 聚焦；Enter 或 Space 触发。",
		Code: `input.Button("Save", func() { fmt.Println("saved") }, input.ButtonOptions{
	Icon: func() *ui.SVG { return icons.Must("check") },
})`,
		Demo: inputButtonDemo},
	{ID: "022", Name: "IconButton", ZhName: "图标按钮", Category: inputCategory, Keys: "Tab 聚焦；Enter 或 Space 触发；悬停显示提示。",
		Code: `open := func() { fmt.Println("open settings") }
input.IconButton(icons.Must("settings"), "Settings", open, input.IconButtonOptions{
	Variant: func() input.ButtonVariant { return input.Ghost },
})`,
		Demo: inputIconDemo},
	{ID: "023", Name: "ButtonGroup", ZhName: "按钮组", Category: inputCategory, Keys: "Tab 进入组；方向键在组内移动并跳过禁用项；Enter 或 Space 触发。",
		Code: `items := []input.ButtonGroupItem{{ID: "day", Label: "Day"}, {ID: "week", Label: "Week"}, {ID: "month", Label: "Month"}}
input.ButtonGroup(items, func(id string) { fmt.Println("chose", id) }, input.ButtonGroupOptions{Label: "Range"})`,
		Demo: inputButtonGroupDemo},
	{ID: "024", Name: "TextInput", ZhName: "文本输入框", Category: inputCategory, Keys: "Tab 聚焦；Enter 提交；Escape 清空（可清空时）；Cmd/Ctrl+Z 撤销、+C/X/V 剪贴板；支持输入法组合。",
		Code: `input.TextInput(name, input.TextInputOptions{Label: "Name", Placeholder: "Your name", Clearable: true,
	OnSubmit: func() { fmt.Println("hello", name.Peek()) }})`,
		Demo: inputTextDemo},
	{ID: "025", Name: "TextArea", ZhName: "多行文本框", Category: inputCategory, Keys: "Enter 换行；Cmd/Ctrl+Enter 提交（可配置）；滚轮与方向键滚动；撤销、剪贴板与输入法同 TextInput。",
		Code: `input.TextArea(notes, input.TextAreaOptions{Label: "Notes", MaxHeight: 160, MaxLength: func() int { return 200 },
	OnSubmit: func() { fmt.Println("send", notes.Peek()) }})`,
		Demo: inputAreaDemo},
	{ID: "026", Name: "NumberInput", ZhName: "数字输入框", Category: inputCategory, Keys: "Up/Down 按步长增减；步进模式下 Up/Down/Left/Right、Home、End。",
		Code: `field, _ := input.NumberInput(copies, input.NumberInputOptions{Min: 1, Max: 99, Label: "Copies"})
field.OnChange(func() { fmt.Println("copies", copies.Peek()) })`,
		Demo: inputNumberDemo},
	{ID: "027", Name: "PasswordInput", ZhName: "密码输入框", Category: inputCategory, Keys: "Tab 依次聚焦输入框与显隐按钮；Space 或 Enter 切换显隐；Enter 在输入框中提交；粘贴可用，遮蔽时不可复制。",
		Code: `input.PasswordInput(password, input.PasswordInputOptions{Label: "Password",
	OnSubmit: func() { fmt.Println("signing in") }})`,
		Demo: inputPasswordDemo},
	{ID: "028", Name: "SearchInput", ZhName: "搜索框", Category: inputCategory, Keys: "Enter 提交（搜索模式）或下一项（查找栏）；Shift+Enter 上一项；Cmd+G / F3 下一项，Shift 加上为上一项；Escape 清空。",
		Code: `matches := func() int {
	if query.Get() == "" {
		return 0
	}
	return strings.Count(text, query.Get())
}
input.SearchInput(query, input.SearchInputOptions{Find: true, Matches: matches, Current: current,
	OnMove: func() { fmt.Println("show match", current.Peek()) }})`,
		Demo: inputSearchDemo},
	{ID: "029", Name: "Checkbox", ZhName: "复选框", Category: inputCategory, Keys: "Tab 聚焦；Space 切换；点击标签同样切换；全选框在组内勾选全部或清空。",
		Code: `input.CheckboxGroup("Notifications", []input.CheckboxItem{
	{ID: "mail", Label: "Mail", Value: mail},
	{ID: "calendar", Label: "Calendar", Value: calendar},
})`,
		Demo: inputCheckDemo},
	{ID: "030", Name: "RadioGroup", ZhName: "单选组", Category: inputCategory, Keys: "Tab 进入组并落在已选项；方向键选择并跳过禁用项；Home、End 选择首末项。",
		Code: `items := []input.RadioItem[string]{{Value: "s", Label: "Small"}, {Value: "m", Label: "Medium"}, {Value: "l", Label: "Large"}}
input.RadioGroup(size, items, input.RadioGroupOptions{Label: "Size"}).OnChange(func() {
	fmt.Println("size", size.Peek())
})`,
		Demo: inputRadioDemo},
}

func inputButtonDemo(log func(string)) {
	variant := ui.NewSignal(input.Primary)
	icon, loading, disabled := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	inputSection("Parameters", func() {
		input.RadioGroup(variant, inputVariants, input.RadioGroupOptions{Horizontal: true, Label: "Variant"})
		inputFlags(log, map[string]*ui.Signal[bool]{"Icon": icon, "Loading": loading, "Disabled": disabled}, "Icon", "Loading", "Disabled")
	})
	inputSection("Live", func() {
		opts := input.ButtonOptions{Variant: variant.Get, Loading: loading.Get, Icon: func() *ui.SVG {
			if icon.Get() {
				return icons.Must("check")
			}
			return nil
		}}
		ui.Row().Children(func() {
			input.Button("Save changes", func() { log("Button clicked") }, opts).Disabled(disabled.Get)
		})
	})
	inputSection("Variants", func() {
		ui.Row().Style(s.Gap(12), s.Wrap(true)).Children(func() {
			for _, v := range inputVariants {
				input.Button(v.Label, func() { log(v.Label + " clicked") },
					input.ButtonOptions{Variant: func() input.ButtonVariant { return v.Value }})
			}
			input.Button("Loading", func() {}, input.ButtonOptions{Loading: func() bool { return true }})
			input.Button("Disabled", func() {}, input.ButtonOptions{}).Disabled(true)
		})
	})
}

func inputIconDemo(log func(string)) {
	variant := ui.NewSignal(input.Ghost)
	loading, disabled := ui.NewSignal(false), ui.NewSignal(false)
	inputSection("Parameters", func() {
		input.RadioGroup(variant, inputVariants, input.RadioGroupOptions{Horizontal: true, Label: "Variant"})
		inputFlags(log, map[string]*ui.Signal[bool]{"Loading": loading, "Disabled": disabled}, "Loading", "Disabled")
	})
	inputSection("Live", func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			for _, n := range []string{"bold", "italic", "underline", "copy", "trash-2"} {
				opts := input.IconButtonOptions{Variant: variant.Get, Loading: loading.Get}
				input.IconButton(icons.Must(n), n, func() { log("IconButton " + n + " clicked") }, opts).Disabled(disabled.Get)
			}
		})
	})
}

func inputButtonGroupDemo(log func(string)) {
	vertical, disabled := ui.NewSignal(false), ui.NewSignal(false)
	inputSection("Parameters", func() {
		inputFlags(log, map[string]*ui.Signal[bool]{"Vertical": vertical, "Disable group": disabled}, "Vertical", "Disable group")
	})
	inputSection("Live", func() {
		items := []input.ButtonGroupItem{{ID: "day", Label: "Day"}, {ID: "week", Label: "Week", Disabled: true},
			{ID: "month", Label: "Month"}, {ID: "pick", Icon: icons.Must("calendar"), Name: "Pick a date"}}
		ui.DynamicOn(vertical.Get, func(down bool) {
			input.ButtonGroup(items, func(id string) {
				log(fmt.Sprintf("ButtonGroup item %d clicked", slices.IndexFunc(items, func(it input.ButtonGroupItem) bool { return it.ID == id })))
			}, input.ButtonGroupOptions{Vertical: down, Label: "Range"}).Disabled(disabled.Get)
		})
	})
}

func inputTextDemo(log func(string)) {
	value, errText := ui.NewSignal(""), ui.NewSignal("")
	clearable, slots := ui.NewSignal(true), ui.NewSignal(true)
	readOnly, disabled := ui.NewSignal(false), ui.NewSignal(false)
	inputSection("Parameters", func() {
		inputFlags(log, map[string]*ui.Signal[bool]{"Clearable": clearable, "Slots": slots, "ReadOnly": readOnly, "Disabled": disabled},
			"Clearable", "Slots", "ReadOnly", "Disabled")
		input.TextInput(errText, input.TextInputOptions{Label: "Error message", Placeholder: "Error message (empty for none)"})
	})
	inputSection("Live", func() {
		ui.DynamicOn(func() [2]bool { return [2]bool{clearable.Get(), slots.Get()} }, func(k [2]bool) {
			opts := input.TextInputOptions{Label: "Name", Placeholder: "Your name", Clearable: k[0], ReadOnly: readOnly.Get, Error: errText.Get,
				OnSubmit: func() { log(fmt.Sprintf("TextInput submitted: %q", value.Peek())) }}
			if k[1] {
				muted := core.Tokens().TextMuted
				opts.Leading = func() { ui.Icon(icons.Must("user")).Style(s.Size(16, 16), s.TextColor(muted)) }
				opts.Trailing = func() {
					ui.Text(func() string { return fmt.Sprintf("%d", len([]rune(value.Get()))) }).Style(s.TextColor(muted))
				}
			}
			root, _ := input.TextInput(value, opts)
			root.Disabled(disabled.Get).OnChange(func() { log(fmt.Sprintf("TextInput changed: %q", value.Peek())) })
		})
	})
	inputSection("States", func() {
		ui.Row().Style(s.Gap(12)).Children(func() {
			e, _ := input.TextInput(ui.NewSignal("1789-13-01"), input.TextInputOptions{Label: "Error state", Error: func() string { return "No such date" }})
			e.Style(s.Grow(1))
			ro, _ := input.TextInput(ui.NewSignal("Read only"), input.TextInputOptions{Label: "Read-only state", ReadOnly: func() bool { return true }})
			ro.Style(s.Grow(1))
			off, _ := input.TextInput(ui.NewSignal("Disabled"), input.TextInputOptions{Label: "Disabled state"})
			off.Disabled(true).Style(s.Grow(1))
		})
	})
}

func inputAreaDemo(log func(string)) {
	value, limit := ui.NewSignal(""), ui.NewSignal(120.0)
	readOnly, disabled := ui.NewSignal(false), ui.NewSignal(false)
	inputSection("Parameters", func() {
		inputFlags(log, map[string]*ui.Signal[bool]{"ReadOnly": readOnly, "Disabled": disabled}, "ReadOnly", "Disabled")
		n, _ := input.NumberInput(limit, input.NumberInputOptions{Min: 0, Max: 1000, Step: 10, Label: "MaxLength"})
		n.OnChange(func() { log(fmt.Sprintf("option MaxLength = %v", limit.Peek())) })
	})
	inputSection("Live", func() {
		root, _ := input.TextArea(value, input.TextAreaOptions{Label: "Notes", Placeholder: "Write a dedication…", MinHeight: 80, MaxHeight: 160,
			MaxLength: func() int { return int(limit.Get()) }, ReadOnly: readOnly.Get,
			OnSubmit: func() { log("TextArea submitted") }})
		root.Disabled(disabled.Get).OnChange(func() { log(fmt.Sprintf("TextArea changed: %d characters", len([]rune(value.Peek())))) })
	})
}

type inputNumberKey struct {
	step           float64
	empty, stepper bool
}

func inputNumberDemo(log func(string)) {
	value, step := ui.NewSignal(3.0), ui.NewSignal(1.0)
	empty, stepper, disabled, fail := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	// A stepper keeps a value, and so does a field that may not be empty.
	ui.Watch(func() [2]bool { return [2]bool{empty.Get(), stepper.Get()} }, func(now, _ [2]bool) {
		if now[1] {
			empty.Set(false)
		}
		if !empty.Peek() && math.IsNaN(value.Peek()) {
			value.Set(0)
		}
	})
	inputSection("Parameters", func() {
		inputFlags(log, map[string]*ui.Signal[bool]{"AllowEmpty": empty, "StepperOnly": stepper, "Disabled": disabled, "Error": fail},
			"AllowEmpty", "StepperOnly", "Disabled", "Error")
		steps := []input.RadioItem[float64]{{Value: 1, Label: "Step 1"}, {Value: 0.5, Label: "Step 0.5"}, {Value: 0.01, Label: "Step 0.01"}}
		input.RadioGroup(step, steps, input.RadioGroupOptions{Horizontal: true, Label: "Step"}).
			OnChange(func() { log(fmt.Sprintf("option Step = %v", step.Peek())) })
	})
	inputSection("Live", func() {
		ui.Box().Style(s.Width(240)).Children(func() {
			ui.DynamicOn(func() inputNumberKey {
				return inputNumberKey{step.Get(), empty.Get() && !stepper.Get(), stepper.Get()}
			}, func(k inputNumberKey) {
				opts := input.NumberInputOptions{Min: 0, Max: 10, Step: k.step, AllowEmpty: k.empty, StepperOnly: k.stepper, Label: "Quantity", Placeholder: "Empty",
					Error: func() string {
						if fail.Get() {
							return "Not in stock"
						}
						return ""
					}}
				root, _ := input.NumberInput(value, opts)
				root.Disabled(disabled.Get).OnChange(func() { log(fmt.Sprintf("NumberInput changed: %v", value.Peek())) })
			})
		})
	})
	inputSection("States", func() {
		ui.Row().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
			input.NumberInput(ui.NewSignal(4.0), input.NumberInputOptions{Min: 1, Max: 8, StepperOnly: true, Label: "Stepper state"})
			off, _ := input.NumberInput(ui.NewSignal(2.0), input.NumberInputOptions{Label: "Disabled state"})
			off.Disabled(true).Style(s.Width(160))
			e, _ := input.NumberInput(ui.NewSignal(7.5), input.NumberInputOptions{Step: 0.5, Label: "Error state", Error: func() string { return "Must be whole" }})
			e.Style(s.Width(160))
		})
	})
}

func inputPasswordDemo(log func(string)) {
	value := ui.NewSignal("")
	disabled, fail := ui.NewSignal(false), ui.NewSignal(false)
	inputSection("Parameters", func() {
		inputFlags(log, map[string]*ui.Signal[bool]{"Disabled": disabled, "Error": fail}, "Disabled", "Error")
	})
	inputSection("Live", func() {
		root, _ := input.PasswordInput(value, input.PasswordInputOptions{Label: "Password", Placeholder: "Password",
			Error: func() string {
				if fail.Get() {
					return "At least 8 characters"
				}
				return ""
			},
			OnSubmit: func() { log("PasswordInput submitted") }})
		// The contents never reach the log.
		root.Disabled(disabled.Get).OnChange(func() { log(fmt.Sprintf("PasswordInput changed: %d characters", len([]rune(value.Peek())))) })
	})
}

func inputSearchDemo(log func(string)) {
	query, find := ui.NewSignal(""), ui.NewSignal("")
	current, disabled := ui.NewSignal(0), ui.NewSignal(false)
	const text = "The rose of the court, the rose of the chapel, and the rose of the garden all bloom in May."
	inputSection("Parameters", func() {
		inputFlags(log, map[string]*ui.Signal[bool]{"Disabled": disabled}, "Disabled")
	})
	inputSection("Search mode", func() {
		root, _ := input.SearchInput(query, input.SearchInputOptions{
			OnSubmit: func() { log(fmt.Sprintf("SearchInput submitted: %q", query.Peek())) }})
		root.Disabled(disabled.Get).OnChange(func() { log(fmt.Sprintf("SearchInput changed: %q", query.Peek())) })
	})
	inputSection("Find bar mode", func() {
		count := func(q string) int {
			if q == "" {
				return 0
			}
			return strings.Count(text, q)
		}
		root, _ := input.SearchInput(find, input.SearchInputOptions{Find: true, Matches: func() int { return count(find.Get()) }, Current: current,
			OnMove: func() { log(fmt.Sprintf("find moved to match %d", current.Peek()+1)) }})
		root.Disabled(disabled.Get).OnChange(func() { log(fmt.Sprintf("find query: %q, %d matches", find.Peek(), count(find.Peek()))) })
		ui.Text(text).Style(s.TextColor(core.Tokens().TextMuted))
	})
}

func inputCheckDemo(log func(string)) {
	single, mixed, disabled := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	mail, calendar, messages, alerts := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(true)
	inputSection("Parameters", func() {
		inputFlags(log, map[string]*ui.Signal[bool]{"Indeterminate": mixed, "Disabled": disabled}, "Indeterminate", "Disabled")
	})
	inputSection("Live", func() {
		input.Checkbox(single, "Accept the terms", input.CheckboxOptions{Indeterminate: mixed.Get}).Disabled(disabled.Get).
			OnChange(func() {
				mixed.Set(false)
				log(fmt.Sprintf("Checkbox changed: %v", single.Peek()))
			})
	})
	inputSection("Group with select all", func() {
		items := []input.CheckboxItem{
			{ID: "mail", Label: "Mail", Value: mail}, {ID: "calendar", Label: "Calendar", Value: calendar},
			{ID: "messages", Label: "Messages", Value: messages},
			{ID: "alerts", Label: "Security alerts (required)", Value: alerts, Disabled: func() bool { return true }},
		}
		input.CheckboxGroup("Notifications", items).Disabled(disabled.Get).OnChange(func() {
			log(fmt.Sprintf("CheckboxGroup changed: %v", [4]bool{mail.Peek(), calendar.Peek(), messages.Peek(), alerts.Peek()}))
		})
	})
}

func inputRadioDemo(log func(string)) {
	value := ui.NewSignal("m")
	horizontal, disabled := ui.NewSignal(false), ui.NewSignal(false)
	inputSection("Parameters", func() {
		inputFlags(log, map[string]*ui.Signal[bool]{"Horizontal": horizontal, "Disabled": disabled}, "Horizontal", "Disabled")
	})
	inputSection("Live", func() {
		items := []input.RadioItem[string]{{Value: "s", Label: "Small"}, {Value: "m", Label: "Medium"}, {Value: "l", Label: "Large"}, {Value: "xl", Label: "Sold out", Disabled: true}}
		ui.DynamicOn(horizontal.Get, func(across bool) {
			input.RadioGroup(value, items, input.RadioGroupOptions{Horizontal: across, Label: "Size"}).Disabled(disabled.Get).
				OnChange(func() { log("RadioGroup chose " + value.Peek()) })
		})
	})
}
