package main

// Snippets are the bodies of the Examples of package data.
const (
	dataCardCode = `view := func() {
	data.Card(data.CardOptions{Title: "Archive", Decorated: true, Footer: func() {
		input.Button("Open", func() { fmt.Println("opened") }, input.ButtonOptions{})
	}}, func() {
		ui.Text("Letters of the court, sealed in wax.")
	}).Style(s.Width(280))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	dataListCode = `names := []string{"Matins", "Lauds", "Prime", "Terce"}
selected := ui.NewSignal("")
view := func() {
	data.List(selected, names, data.ListOptions[string, string]{
		Key:   func(name string) string { return name },
		Label: func(name string) string { return name },
	}, func(name string) { ui.Text(name) }).
		Style(s.Size(240, 200)).
		OnChange(func() { fmt.Println("chose", selected.Peek()) })
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	dataTableCode = `type relic struct {
	ID   int
	Name string
	Age  int
}
rows := []relic{{1, "Censer", 300}, {2, "Altar", 120}, {3, "Bell", 80}}
selected := ui.NewSignal(0)
opts := data.DataTableOptions[relic, int]{
	Key: func(r relic) int { return r.ID },
	Columns: []data.DataColumn[relic]{
		{ID: "name", Title: "Name", Sortable: true,
			Text:    func(r relic) string { return r.Name },
			Compare: func(a, b relic) int { return cmp.Compare(a.Name, b.Name) }},
		{ID: "age", Title: "Age", Width: 80, Align: s.End, Sortable: true,
			Text:    func(r relic) string { return strconv.Itoa(r.Age) },
			Compare: func(a, b relic) int { return cmp.Compare(a.Age, b.Age) }},
	},
}
view := func() {
	data.DataTable(selected, rows, opts).Style(s.Size(360, 240))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	dataTreeCode = `kids := map[string][]string{"Nave": {"Pulpit", "Pews"}}
selected := ui.NewSignal("")
view := func() {
	data.Tree(selected, data.TreeOptions[string]{
		Roots:    func() []string { return []string{"Nave", "Sacristy"} },
		Children: func(n string) []string { return kids[n] },
		Label:    func(n string) string { return n },
	}).Style(s.Size(280, 240))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	dataTreeTableCode = `kids := map[string][]string{"Vestry": {"Stole", "Alb"}}
size := map[string]int{"Vestry": 9, "Stole": 2, "Alb": 5, "Organ": 7}
selected := ui.NewSignal("")
view := func() {
	data.TreeTable(selected, data.TreeTableOptions[string]{
		Roots:    func() []string { return []string{"Vestry", "Organ"} },
		Children: func(n string) []string { return kids[n] },
		Label:    func(n string) string { return n },
		Columns: []data.TreeColumn[string]{
			{ID: "name", Title: "Name", Cell: func(n string) { ui.Text(n) },
				Compare: cmp.Compare[string]},
			{ID: "size", Title: "Size", Width: 80, Align: s.End,
				Cell: func(n string) { ui.Text(strconv.Itoa(size[n])) }},
		},
	}).Style(s.Size(360, 240))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	dataAccordionCode = `open := ui.NewSignalFunc([]string{"choir"}, slices.Equal[[]string])
view := func() {
	data.Accordion(open, []data.AccordionItem{
		{ID: "choir", Title: "Choir", Content: func() { ui.Text("Twelve voices.") }},
		{ID: "nave", Title: "Nave", Content: func() { ui.Text("Black oak pews.") }},
	}, data.AccordionOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	dataCollapsibleCode = `open := ui.NewSignal(false)
view := func() {
	data.Collapsible(open, data.CollapsibleOptions{Title: func() string { return "Details" }}, func() {
		ui.Text("Candles are lit at the seventh bell.")
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	dataTimelineCode = `view := func() {
	data.Timeline([]data.TimelineItem{
		{ID: "matins", Time: "06:00", Title: "Matins sung", Status: data.TimelineDone},
		{ID: "relics", Time: "09:00", Title: "Relics moved", Content: "From the crypt to the altar.", Status: data.TimelineActive},
		{ID: "vespers", Time: "18:00", Title: "Vespers"},
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	dataDescriptionCode = `view := func() {
	data.DescriptionList([]data.DescriptionItem{
		{ID: "archivist", Label: "Archivist", Value: "Sister Agnès", Copyable: true},
		{ID: "shelf", Label: "Shelf", Value: "North vault, row 7"},
		{ID: "seal", Label: "Seal", Value: "Wine-red wax", Span: -1},
	}, data.DescriptionListOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	dataStatisticCode = `value, change := ui.NewSignal(12840.0), ui.NewSignal(12.5)
view := func() {
	data.Statistic(value, data.StatisticOptions{
		Title: "Pilgrims", Unit: "souls", Precision: 0,
		Change: change.Get, ChangeUnit: "%", ChangeNote: "vs last feast",
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
	dataViewerCode   = "picture := ui.MustParseSVG([]byte(`<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"240\" height=\"160\"><rect width=\"240\" height=\"160\" fill=\"#AD9164\"/><path d=\"M120 20 L200 80 L120 140 L40 80 Z\" fill=\"#7D2034\"/></svg>`))\nopen, index := ui.NewSignal(true), ui.NewSignal(0)\nview := func() {\n\tdata.ImageViewer(open, index, []data.ViewerImage{{ID: \"rose\", Source: picture, Alt: \"Rose window\"}}, data.ImageViewerOptions{})\n}\nui.Render(func() { core.Use(nil, view) }, 400, 300, 1)"
	dataCarouselCode = `windows := []string{"Rose window", "Lancet window", "Oculus"}
index := ui.NewSignal(0)
view := func() {
	data.Carousel(index, windows, func(name string) string { return name }, data.CarouselOptions{Label: "Windows", Autoplay: true}, func(name string) {
		ui.Text(name).Style(s.Padding(24))
	}).Style(s.Size(360, 220))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`
)
