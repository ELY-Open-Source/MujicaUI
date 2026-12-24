//go:build mujica_old

package data_test

import (
	"cmp"
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func ExampleCard() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		data.Card(c, data.CardOptions{Title: "Archive", Decorated: true, Footer: func() {
			input.Button(c, "Open", input.ButtonOptions{})
		}}, func() {
			ui.Text(c, "Letters of the court, sealed in wax.")
		}).Width(280)
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleDataTable() {
	type relic struct {
		ID   int
		Name string
		Age  int
	}
	rows := []relic{{1, "Censer", 300}, {2, "Altar", 120}, {3, "Bell", 80}}
	var state data.DataTableState[int]
	opts := data.DataTableOptions[relic, int]{
		Key: func(r relic) int { return r.ID },
		Columns: []data.DataColumn[relic]{
			{ID: "name", Title: "Name", Sortable: true,
				Text:    func(r relic) string { return r.Name },
				Compare: func(a, b relic) int { return cmp.Compare(a.Name, b.Name) }},
			{ID: "age", Title: "Age", Width: 80, Align: ui.End, Sortable: true,
				Text:    func(r relic) string { return strconv.Itoa(r.Age) },
				Compare: func(a, b relic) int { return cmp.Compare(a.Age, b.Age) }},
		},
	}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		data.DataTable(c, &state, rows, opts).Element.Size(360, 240)
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTree() {
	kids := map[string][]string{"Nave": {"Pulpit", "Pews"}}
	var state data.TreeState[string]
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		data.Tree(c, &state, data.TreeOptions[string]{
			Roots:    []string{"Nave", "Sacristy"},
			Children: func(n string) []string { return kids[n] },
			Label:    func(n string) string { return n },
		}).Element.Size(280, 240)
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTreeTable() {
	kids := map[string][]string{"Vestry": {"Stole", "Alb"}}
	size := map[string]int{"Vestry": 9, "Stole": 2, "Alb": 5, "Organ": 7}
	var state data.TreeTableState[string]
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		data.TreeTable(c, &state, data.TreeTableOptions[string]{
			Roots:    []string{"Vestry", "Organ"},
			Children: func(n string) []string { return kids[n] },
			Label:    func(n string) string { return n },
			Columns: []data.TreeColumn[string]{
				{ID: "name", Title: "Name", Cell: func(n string) { ui.Text(c, n) },
					Compare: cmp.Compare[string]},
				{ID: "size", Title: "Size", Width: 80, Align: ui.End,
					Cell: func(n string) { ui.Text(c, strconv.Itoa(size[n])) }},
			},
		}).Element.Size(360, 240)
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleDescriptionList() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		data.DescriptionList(c, []data.DescriptionItem{
			{Label: "Archivist", Value: "Sister Agnès", Copyable: true},
			{Label: "Shelf", Value: "North vault, row 7"},
			{Label: "Seal", Value: "Wine-red wax", Span: -1},
		}, data.DescriptionListOptions{})
	}
	ui.Render(view, 400, 300, 1)
}
