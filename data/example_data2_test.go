package data_test

import (
	"cmp"
	"fmt"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func ExampleCard() {
	view := func() {
		data.Card(data.CardOptions{Title: "Archive", Decorated: true, Footer: func() {
			input.Button("Open", func() { fmt.Println("opened") }, input.ButtonOptions{})
		}}, func() {
			ui.Text("Letters of the court, sealed in wax.")
		}).Style(s.Width(280))
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleDataTable() {
	type relic struct {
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
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleTree() {
	kids := map[string][]string{"Nave": {"Pulpit", "Pews"}}
	selected := ui.NewSignal("")
	view := func() {
		data.Tree(selected, data.TreeOptions[string]{
			Roots:    func() []string { return []string{"Nave", "Sacristy"} },
			Children: func(n string) []string { return kids[n] },
			Label:    func(n string) string { return n },
		}).Style(s.Size(280, 240))
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleTreeTable() {
	kids := map[string][]string{"Vestry": {"Stole", "Alb"}}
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
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleDescriptionList() {
	view := func() {
		data.DescriptionList([]data.DescriptionItem{
			{ID: "archivist", Label: "Archivist", Value: "Sister Agnès", Copyable: true},
			{ID: "shelf", Label: "Shelf", Value: "North vault, row 7"},
			{ID: "seal", Label: "Seal", Value: "Wine-red wax", Span: -1},
		}, data.DescriptionListOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}
