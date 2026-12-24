package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// formStates shows a component's states side by side.
func formStates(fn func()) {
	ui.Column().Style(s.Gap(8)).Children(func() {
		ui.Text("States").Style(s.FontWeight(600))
		ui.Row().Style(s.Gap(24), s.Wrap(true), s.Align(s.Start)).Children(fn)
	})
}

// formToggles shows parameter check boxes in one row.
func formToggles(names []string, values ...*ui.Signal[bool]) {
	ui.Row().Style(s.Gap(16), s.Wrap(true)).Children(func() {
		for i, n := range names {
			ui.Checkbox(values[i], n)
		}
	})
}

// formAfter returns a timer whose pending calls end with the view that made it.
func formAfter() func(d time.Duration, fn func()) {
	c := ui.Current()
	var cancels []func()
	ui.OnCleanup(func() {
		for _, cancel := range cancels {
			cancel()
		}
	})
	return func(d time.Duration, fn func()) { cancels = append(cancels, c.After(d, fn)) }
}

var transferDemoItems = []input.TransferItem{
	{ID: "sakiko", Label: "Sakiko Togawa"}, {ID: "uika", Label: "Uika Misumi"}, {ID: "mutsumi", Label: "Mutsumi Wakaba"},
	{ID: "umiri", Label: "Umiri Yahata"}, {ID: "nyamu", Label: "Nyamu Yutenji"}, {ID: "tomori", Label: "Tomori Takamatsu", Disabled: true},
	{ID: "anon", Label: "Anon Chihaya"}, {ID: "rana", Label: "Rana Kaname"}, {ID: "soyo", Label: "Soyo Nagasaki"},
}

type formAsync struct {
	version uint64
	err     string
}

var formPages = []page{
	{ID: "041", Name: "Form", ZhName: "表单", Category: "Forms", Code: formCode["Form"],
		Keys: "Tab moves between fields; leaving a field validates it. Enter in a field submits. A failed submit focuses the first error.",
		Demo: formFormDemo},
	{ID: "042", Name: "FormField", ZhName: "表单字段", Category: "Forms", Code: formCode["FormField"],
		Keys: "Clicking the label focuses the control; Tab reaches the control directly.", Demo: formFieldDemo},
	{ID: "043", Name: "InputGroup", ZhName: "输入组合", Category: "Forms", Code: formCode["InputGroup"],
		Keys: "Each button and the input are separate Tab stops. Enter in the input submits.", Demo: formGroupDemo},
	{ID: "044", Name: "PinInput", ZhName: "验证码输入", Category: "Forms", Code: formCode["PinInput"],
		Keys: "Type digits to fill cells, Backspace clears the last, Cmd/Ctrl+V pastes the whole code.", Demo: formPinDemo},
	{ID: "045", Name: "TagsInput", ZhName: "标签输入", Category: "Forms", Code: formCode["TagsInput"],
		Keys: "Enter or a comma adds a tag; Backspace in the empty input removes the last; Tab reaches each remove button.", Demo: formTagsDemo},
	{ID: "046", Name: "Rating", ZhName: "评分", Category: "Forms", Code: formCode["Rating"],
		Keys: "Arrows change by one step, Home clears, End fills.", Demo: formRatingDemo},
	{ID: "047", Name: "ColorPicker", ZhName: "颜色选择器", Category: "Forms", Code: formCode["ColorPicker"],
		Keys: "Enter or Space opens; arrows move in the square and sliders; Escape closes and returns focus.", Demo: formColorDemo},
	{ID: "048", Name: "FilePicker", ZhName: "文件选择", Category: "Forms", Code: formCode["FilePicker"],
		Keys: "Enter or Space opens the system dialog; the dialog's own keys apply.", Demo: formPickerDemo},
	{ID: "049", Name: "FileDropZone", ZhName: "文件拖放区", Category: "Forms", Code: formCode["FileDropZone"],
		Keys: "Tab reaches Browse… and each remove button; dropping needs a pointer, Browse is the keyboard path.", Demo: formDropDemo},
	{ID: "050", Name: "Transfer", ZhName: "穿梭框", Category: "Forms", Code: formCode["Transfer"],
		Keys: "Up and Down move within a list, Space checks; Tab reaches the move buttons.", Demo: formTransferDemo},
}

func formFormDemo(log func(string)) {
	var st input.FormState
	name, email := ui.NewSignal("Sakiko"), ui.NewSignal("")
	tags := ui.NewSignalFunc([]string{"keyboard"}, slices.Equal[[]string])
	horizontal, slowServer := ui.NewSignal(false), ui.NewSignal(false)
	after := formAfter()
	formToggles([]string{"Labels beside fields", "Server rejects the submit"}, horizontal, slowServer)
	submit := func() {
		log(fmt.Sprintf("submitted %q %q %q", name.Peek(), email.Peek(), tags.Peek()))
		fail := ""
		if slowServer.Peek() {
			fail = "The archive refused the entry. Your values are kept."
		}
		after(900*time.Millisecond, func() {
			st.EndSubmit(fail)
			log(fmt.Sprintf("submit ended, error %q", fail))
		})
	}
	check := func(v string, version uint64) {
		log(fmt.Sprintf("async check started v%d", version))
		after(700*time.Millisecond, func() {
			msg := ""
			if strings.EqualFold(v, "Oblivionis") {
				msg = "That name is taken."
			}
			log(fmt.Sprintf("async name check v%d: %q, kept %v", version, msg, st.Resolve("name", version, msg)))
		})
	}
	invalid := func(field string) func() bool { return func() bool { return st.Error(field) != "" } }
	ui.DynamicOn(horizontal.Get, func(beside bool) {
		opts := input.FormOptions{Horizontal: beside, OnReset: func() { log("reset to initial values") }}
		input.Form(&st, submit, opts, func(f *input.FormScope) {
			input.FormItem(f, "name", name, input.FormItemOptions[string]{Label: "Stage name", Required: true, Initial: "Sakiko",
				Description: func() string { return "Checked against the archive; \"Oblivionis\" is taken." },
				Async:       check}, func() ui.Element {
				_, in := input.InputGroup(name, input.InputGroupOptions{Invalid: invalid("name")})
				return in
			})
			input.FormItem(f, "email", email, input.FormItemOptions[string]{Label: "Email", Required: true,
				Validate: func(v string) string {
					if !strings.Contains(v, "@") {
						return "Enter an email address."
					}
					return ""
				}}, func() ui.Element {
				_, in := input.InputGroup(email, input.InputGroupOptions{Invalid: invalid("email"), OnSubmit: st.Submit})
				return in
			})
			input.FormItem(f, "tags", tags, input.FormItemOptions[[]string]{Label: "Roles", Required: true, Initial: []string{"keyboard"}}, func() ui.Element {
				_, in := input.TagsInput(tags, input.TagsInputOptions{Max: 4, Invalid: invalid("tags")})
				return in
			})
		})
	})
}

func formFieldDemo(log func(string)) {
	value := ui.NewSignal("")
	required, horizontal, withError := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	formToggles([]string{"Required", "Label beside", "Show error"}, required, horizontal, withError)
	ui.DynamicOn(func() [2]bool { return [2]bool{required.Get(), horizontal.Get()} }, func(k [2]bool) {
		input.FormField("Guest name", input.FormFieldOptions{Required: k[0], Horizontal: k[1],
			Description: func() string { return "As written on the invitation." },
			Error: func() string {
				if withError.Get() {
					return "This name is already in the guest list."
				}
				return ""
			}}, func() ui.Element {
			root, in := input.InputGroup(value, input.InputGroupOptions{Invalid: withError.Get})
			root.OnChange(func() { log(fmt.Sprintf("value %q", value.Peek())) })
			return in
		})
	})
}

func formGroupDemo(log func(string)) {
	c := ui.Current()
	value := ui.NewSignal("mujica")
	disabled, readOnly, invalid := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	formToggles([]string{"Disabled", "Read-only", "Invalid"}, disabled, readOnly, invalid)
	g, _ := input.InputGroup(value, input.InputGroupOptions{Prefix: "https://", Suffix: ".org", Label: "Site", ReadOnly: readOnly.Get, Invalid: invalid.Get,
		Buttons: []input.InputGroupButton{{ID: "clear", Label: "Clear", Icon: icons.Must("x"), IconOnly: true}, {ID: "copy", Label: "Copy", Icon: icons.Must("copy")}},
		OnAction: func(id string) {
			switch id {
			case "clear":
				value.Set("")
				log("clear")
			case "copy":
				c.WriteClipboard("https://" + value.Peek() + ".org")
				log("copied")
			}
		},
		OnSubmit: func() { log("submitted") }})
	g.Disabled(disabled.Get).OnChange(func() { log(fmt.Sprintf("value %q", value.Peek())) })
	formStates(func() {
		on := func() bool { return true }
		off, _ := input.InputGroup(ui.NewSignal("Disabled"), input.InputGroupOptions{Label: "Disabled"})
		off.Disabled(true)
		input.InputGroup(ui.NewSignal("Read-only"), input.InputGroupOptions{Label: "Read-only", ReadOnly: on})
		input.InputGroup(ui.NewSignal("Invalid"), input.InputGroupOptions{Label: "Invalid", Invalid: on})
	})
}

func formPinDemo(log func(string)) {
	code := ui.NewSignal("")
	length4, disabled, invalid := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	ui.Watch(length4.Get, func(short, _ bool) {
		if v := code.Peek(); short && len(v) > 4 {
			code.Set(v[:4])
		}
	})
	formToggles([]string{"4 digits", "Disabled", "Invalid"}, length4, disabled, invalid)
	ui.DynamicOn(length4.Get, func(short bool) {
		n := 6
		if short {
			n = 4
		}
		p := input.PinInput(code, input.PinInputOptions{Length: n, Invalid: invalid.Get,
			OnComplete: func() { log(fmt.Sprintf("completed %q", code.Peek())) }})
		p.Disabled(disabled.Get).OnChange(func() { log(fmt.Sprintf("code %q", code.Peek())) })
	})
	formStates(func() {
		input.PinInput(ui.NewSignal("12"), input.PinInputOptions{Length: 4, Label: "Disabled code"}).Disabled(true)
		input.PinInput(ui.NewSignal("0420"), input.PinInputOptions{Length: 4, Invalid: func() bool { return true }, Label: "Invalid code"})
	})
}

func formTagsDemo(log func(string)) {
	tags := ui.NewSignalFunc([]string{"rose", "thorn"}, slices.Equal[[]string])
	limit, disabled := ui.NewSignal(false), ui.NewSignal(false)
	formToggles([]string{"At most 5", "Disabled"}, limit, disabled)
	ui.DynamicOn(limit.Get, func(capped bool) {
		opts := input.TagsInputOptions{Placeholder: "Add a flower", Label: "Flowers",
			Validate: func(v string) string {
				if len([]rune(v)) > 16 {
					return "Keep tags under 16 characters."
				}
				return ""
			}}
		if capped {
			opts.Max = 5
		}
		root, _ := input.TagsInput(tags, opts)
		root.Disabled(disabled.Get).OnChange(func() { log(fmt.Sprintf("tags %q", tags.Peek())) })
	})
}

func formRatingDemo(log func(string)) {
	value := ui.NewSignal(3.0)
	half, readOnly, disabled := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
	ui.Watch(half.Get, func(on, _ bool) {
		if !on {
			value.Set(float64(int(value.Peek() + 0.5)))
		}
	})
	formToggles([]string{"Half stars", "Read-only", "Disabled"}, half, readOnly, disabled)
	ui.DynamicOn(half.Get, func(on bool) {
		step := 1.0
		if on {
			step = 0.5
		}
		input.Rating(value, input.RatingOptions{Step: step, ReadOnly: readOnly.Get, ShowValue: true}).
			Disabled(disabled.Get).OnChange(func() { log(fmt.Sprintf("rating %v", value.Peek())) })
	})
	formStates(func() {
		input.Rating(ui.NewSignal(4.5), input.RatingOptions{Step: 0.5, ReadOnly: func() bool { return true }, Label: "Read-only rating"})
		input.Rating(ui.NewSignal(2.0), input.RatingOptions{Label: "Disabled rating"}).Disabled(true)
	})
}

func formColorDemo(log func(string)) {
	color, disabled := ui.NewSignal(s.Hex("#7D2034")), ui.NewSignal(false)
	formToggles([]string{"Disabled"}, disabled)
	input.ColorPicker(color, input.ColorPickerOptions{Label: "Banner color"}).
		Disabled(disabled.Get).OnChange(func() { log(fmt.Sprintf("color %v", color.Peek())) })
}

func formPickerDemo(log func(string)) {
	paths := ui.NewSignalFunc[[]string](nil, slices.Equal[[]string])
	directory, multiple, filter, disabled := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
	formToggles([]string{"Folders", "Multiple", "PDF and MIDI only", "Disabled"}, directory, multiple, filter, disabled)
	ui.DynamicOn(func() [3]bool { return [3]bool{directory.Get(), multiple.Get(), filter.Get()} }, func(k [3]bool) {
		opts := input.FilePickerOptions{Directory: k[0], Multiple: k[1], Title: "Choose scores",
			OnCancel: func() { log("canceled (not an error)") }}
		if k[2] {
			opts.Filters = []mygo.FileFilter{{Name: "Scores", Extensions: []string{"pdf", "mid"}}}
		}
		input.FilePicker(paths, opts).Disabled(disabled.Get).
			OnChange(func() { log(fmt.Sprintf("picked %d: %q", len(paths.Peek()), paths.Peek())) })
	})
}

func formDropDemo(log func(string)) {
	files := ui.NewSignalFunc[[]input.DroppedFile](nil, nil)
	images, disabled := ui.NewSignal(false), ui.NewSignal(false)
	formToggles([]string{"Images only", "Disabled"}, images, disabled)
	ui.DynamicOn(images.Get, func(only bool) {
		opts := input.FileDropZoneOptions{MaxFiles: 4, MaxSize: 10 << 20}
		if only {
			opts.Extensions = []string{"png", "jpg", "jpeg", "gif"}
		}
		input.FileDropZone(files, opts).Disabled(disabled.Get).
			OnChange(func() { log(fmt.Sprintf("files %d", len(files.Peek()))) })
	})
}

func formTransferDemo(log func(string)) {
	chosen := ui.NewSignalFunc([]string{"sakiko"}, slices.Equal[[]string])
	disabled := ui.NewSignal(false)
	formToggles([]string{"Disabled"}, disabled)
	input.Transfer(chosen, transferDemoItems, input.TransferOptions{SourceTitle: "Auditions", TargetTitle: "Band"}).
		Disabled(disabled.Get).OnChange(func() { log(fmt.Sprintf("band %q", chosen.Peek())) })
}
