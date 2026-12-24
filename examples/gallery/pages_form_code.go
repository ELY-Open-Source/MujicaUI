package main

// formCode holds each page's copyable snippet, the same as its doc and Example.
var formCode = map[string]string{
	"Form": `var state input.FormState
name := ui.NewSignal("")
save := func() {
	state.EndSubmit("") // after saving name
}
view := func() {
	input.Form(&state, save, input.FormOptions{}, func(f *input.FormScope) {
		input.FormItem(f, "name", name, input.FormItemOptions[string]{Label: "Name", Required: true}, func() ui.Element {
			_, in := input.InputGroup(name, input.InputGroupOptions{Invalid: func() bool { return state.Error("name") != "" }})
			return in
		})
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"FormField": `email := ui.NewSignal("")
view := func() {
	input.FormField("Email", input.FormFieldOptions{Required: true, Description: func() string { return "For receipts." }}, func() ui.Element {
		_, in := input.InputGroup(email, input.InputGroupOptions{})
		return in
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"InputGroup": `site := ui.NewSignal("")
view := func() {
	c := ui.Current()
	input.InputGroup(site, input.InputGroupOptions{
		Prefix: "https://", Label: "Site",
		Buttons:  []input.InputGroupButton{{ID: "open", Label: "Open"}},
		OnAction: func(string) { c.OpenURL("https://" + site.Peek()) },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"PinInput": `code := ui.NewSignal("")
view := func() {
	input.PinInput(code, input.PinInputOptions{Length: 6, OnComplete: func() { fmt.Println("verify", code.Peek()) }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"TagsInput": `tags := ui.NewSignalFunc([]string{"gothic"}, slices.Equal[[]string])
view := func() {
	input.TagsInput(tags, input.TagsInputOptions{Max: 5, Placeholder: "Add a tag", Label: "Tags"})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"Rating": `stars := ui.NewSignal(3.5)
view := func() {
	input.Rating(stars, input.RatingOptions{Step: 0.5, ShowValue: true})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"ColorPicker": `tint := ui.NewSignal(s.Hex("#7D2034"))
view := func() {
	input.ColorPicker(tint, input.ColorPickerOptions{Label: "Tint"})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"FilePicker": `paths := ui.NewSignalFunc[[]string](nil, nil)
view := func() {
	input.FilePicker(paths, input.FilePickerOptions{
		Multiple: true,
		Filters:  []mygo.FileFilter{{Name: "Scores", Extensions: []string{"pdf", "mid"}}},
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"FileDropZone": `files := ui.NewSignalFunc[[]input.DroppedFile](nil, nil)
view := func() {
	input.FileDropZone(files, input.FileDropZoneOptions{
		Extensions: []string{"png", "jpg"}, MaxFiles: 3, MaxSize: 5 << 20,
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"Transfer": `chosen := ui.NewSignalFunc([]string{"uika"}, slices.Equal)
items := []input.TransferItem{{ID: "uika", Label: "Uika"}, {ID: "mutsumi", Label: "Mutsumi"}, {ID: "nyamu", Label: "Nyamu", Disabled: true}}
view := func() {
	input.Transfer(chosen, items, input.TransferOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
}
