package main

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

var dataOffices = []string{"Matins", "Lauds", "Prime", "Terce", "Sext", "None", "Vespers", "Compline"}

// dataShown is the followed status of a status choice.
func dataShown(choice *ui.Signal[string]) func() data.DataStatus {
	return func() data.DataStatus {
		st, _ := dataStatus(choice.Get())
		return st
	}
}

// dataChosen counts the chosen keys; a single choice keeps no set.
func dataChosen[K comparable](set *ui.Set[K]) int {
	if set == nil {
		return 0
	}
	return set.Len()
}

// dataSet is the set of a demo that chooses several, nil for one.
func dataSet[K comparable](multiple bool, set *ui.Set[K]) *ui.Set[K] {
	if multiple {
		return set
	}
	return nil
}

func dataListDemo(log func(string)) {
	big, grid, multiple := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	status, query := ui.NewSignal("Ready"), ui.NewSignal("")
	selected, chosen := ui.NewSignal(-1), ui.NewSet[int]()
	label := func(i int) string { return fmt.Sprintf("%s %d", dataOffices[i%len(dataOffices)], i+1) }
	items := ui.NewMemoFunc(func() []int {
		n := 24
		if big.Get() {
			n = 100_000
		}
		if _, show := dataStatus(status.Get()); !show {
			n = 0
		}
		all := make([]int, n)
		for i := range all {
			all[i] = i
		}
		return all
	}, slices.Equal[[]int])
	dataSection("List", func() {
		dataControls(func() {
			ui.Checkbox(big, "100,000 items")
			ui.Checkbox(grid, "Grid")
			ui.Checkbox(multiple, "Multiple")
			ui.Select(status, dataStatuses)
		})
		dataControls(func() {
			ui.TextInput(query).Placeholder("Find by label").Style(s.Width(200))
			input.Button("Find", func() {
				for _, i := range items.Peek() {
					if strings.Contains(strings.ToLower(label(i)), strings.ToLower(query.Peek())) {
						selected.Set(i)
						log(fmt.Sprintf("found %q at %d", query.Peek(), i))
						break
					}
				}
			}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
		})
		ui.DynamicOn(func() [2]bool { return [2]bool{grid.Get(), multiple.Get()} }, func(k [2]bool) {
			set := dataSet(k[1], chosen)
			data.List(selected, items.Get, data.ListOptions[int, int]{
				Key: func(i int) int { return i }, Label: label, Grid: k[0], Selection: set,
				ItemWidth: 140, ItemHeight: 72, Status: dataShown(status),
				OnSubmit: func(i int) { log(fmt.Sprintf("submitted %d", i)) },
				OnRetry:  func() { log("retry") },
			}, func(i int) {
				ui.Text(label(i)).Style(s.SingleLine(true))
				if k[0] {
					ui.Text("Office").Style(s.TextColor(core.Tokens().TextMuted))
				}
			}).Style(s.Size(480, 320)).OnChange(func() {
				log(fmt.Sprintf("selected %d, %d chosen", selected.Peek(), dataChosen(set)))
			})
		})
	})
}

type dataRelic struct {
	ID     int
	Name   string
	Office string
	Year   int
	Sealed bool
}

func dataRelics(n int) []dataRelic {
	rows := make([]dataRelic, n)
	for i := range rows {
		rows[i] = dataRelic{ID: i + 1, Name: fmt.Sprintf("Relic %05d", (i*7919)%n+1), Office: dataOffices[i%len(dataOffices)],
			Year: 1200 + (i*37)%600, Sealed: i%3 == 0}
	}
	return rows
}

func dataTableDemo(log func(string)) {
	big, multiple := ui.NewSignal(false), ui.NewSignal(false)
	status, filter := ui.NewSignal("Ready"), ui.NewSignal("")
	selected, chosen := ui.NewSignal(0), ui.NewSet[int]()
	order := ui.NewSignal(ui.SortOrder{})
	small := dataRelics(60)
	var large []dataRelic
	rows := ui.NewMemoFunc(func() []dataRelic {
		if _, show := dataStatus(status.Get()); !show {
			return nil
		}
		if !big.Get() {
			return small
		}
		if large == nil {
			large = dataRelics(100_000)
		}
		return large
	}, nil)
	k := core.Tokens()
	mark := map[bool]string{true: "◆ Sealed", false: "◇ Open"}
	cols := []data.DataColumn[dataRelic]{
		{ID: "id", Title: "ID", Width: 80, Align: s.End, Sortable: true, Text: func(r dataRelic) string { return strconv.Itoa(r.ID) },
			Compare: func(a, b dataRelic) int { return cmp.Compare(a.ID, b.ID) }},
		{ID: "name", Title: "Name", MinWidth: 120, Sortable: true, Text: func(r dataRelic) string { return r.Name },
			Compare: func(a, b dataRelic) int { return cmp.Compare(a.Name, b.Name) }},
		{ID: "office", Title: "Office", Width: 110, Sortable: true, Text: func(r dataRelic) string { return r.Office },
			Compare: func(a, b dataRelic) int { return cmp.Compare(a.Office, b.Office) }},
		{ID: "year", Title: "Year", Width: 80, Align: s.End, Sortable: true, Text: func(r dataRelic) string { return strconv.Itoa(r.Year) },
			Compare: func(a, b dataRelic) int { return cmp.Compare(a.Year, b.Year) }},
		{ID: "seal", Title: "Seal", Width: 100, Text: func(r dataRelic) string { return map[bool]string{true: "Sealed", false: "Open"}[r.Sealed] },
			Cell: func(r dataRelic) {
				color := k.Success
				if r.Sealed {
					color = k.Warning
				}
				ui.Text(mark[r.Sealed]).Style(s.TextColor(color), s.SingleLine(true))
			}},
	}
	dataSection("DataTable", func() {
		dataControls(func() {
			ui.Checkbox(big, "100,000 rows")
			ui.Checkbox(multiple, "Multiple")
			ui.Select(status, dataStatuses)
			ui.TextInput(filter).Placeholder("Filter").Style(s.Width(180))
		})
		ui.DynamicOn(multiple.Get, func(many bool) {
			set := dataSet(many, chosen)
			data.DataTable(selected, rows.Get, data.DataTableOptions[dataRelic, int]{
				Columns: cols, Key: func(r dataRelic) int { return r.ID }, Selection: set, Sort: order, Filter: filter.Get, Status: dataShown(status),
				OnSort: func(o ui.SortOrder) { log(fmt.Sprintf("sort %s descending=%v", o.Column, o.Descending)) },
				OnSubmit: func(r dataRelic) {
					log(fmt.Sprintf("opened row %d", r.ID))
				},
				OnRetry: func() { log("retry") },
			}).Style(s.Size(620, 360)).OnChange(func() {
				log(fmt.Sprintf("selected row %d, %d chosen", selected.Peek(), dataChosen(set)))
			})
		})
		ui.Text(func() string {
			all := rows.Get()
			return fmt.Sprintf("%d of %d rows shown", len(data.DataTableRows(all, cols, order.Get(), filter.Get())), len(all))
		}).Style(s.TextColor(k.TextMuted))
	})
}

// dataLazy simulates children that arrive 600 ms after they are asked for.
type dataLazy struct {
	kids   map[string][]string
	status map[string]data.DataStatus
	failed map[string]bool
	// rev changes as a load starts or ends, so that the tree reads again.
	rev *ui.Signal[int]
}

func newDataLazy() *dataLazy {
	return &dataLazy{
		kids: map[string][]string{"Nave": {"Pulpit", "Pews", "Font"}, "Crypt": {}, "Archive": {},
			"Pulpit": nil, "Pews": nil, "Font": nil, "Sacristy": nil},
		status: map[string]data.DataStatus{"Crypt": data.DataUnloaded, "Archive": data.DataUnloaded},
		failed: map[string]bool{}, rev: ui.NewSignal(0),
	}
}

func (d *dataLazy) children(n string) []string {
	d.rev.Get()
	return d.kids[n]
}

func (d *dataLazy) state(n string) data.DataStatus {
	d.rev.Get()
	return d.status[n]
}

func (d *dataLazy) load(after func(time.Duration, func()), log func(string)) func(string) {
	return func(n string) {
		d.status[n] = data.DataLoading
		d.rev.Set(d.rev.Peek() + 1)
		log("load " + n)
		after(600*time.Millisecond, func() { d.finish(n) })
	}
}

// finish ends a load; the Archive fails once to show retry.
func (d *dataLazy) finish(n string) {
	if n == "Archive" && !d.failed[n] {
		d.failed[n], d.status[n] = true, data.DataFailed
	} else {
		d.status[n] = data.DataReady
		d.kids[n] = []string{n + " north", n + " south"}
	}
	d.rev.Set(d.rev.Peek() + 1)
}

var dataRooms = []string{"Nave", "Crypt", "Archive", "Sacristy"}

func dataTreeDemo(log func(string)) {
	big, multiple := ui.NewSignal(false), ui.NewSignal(false)
	lazy, load := newDataLazy(), formAfter()
	selected, chosen, open := ui.NewSignal(""), ui.NewSet[string](), ui.NewSet[string]()
	bigSelected, bigChosen, bigOpen := ui.NewSignal(""), ui.NewSet[string](), ui.NewSet[string]()
	dataSection("Tree", func() {
		dataControls(func() {
			ui.Checkbox(big, "100,000 nodes")
			ui.Checkbox(multiple, "Multiple")
		})
		ui.DynamicOn(func() [2]bool { return [2]bool{big.Get(), multiple.Get()} }, func(k [2]bool) {
			ts, set := selected, dataSet(k[1], chosen)
			opts := data.TreeOptions[string]{
				Roots: func() []string { return dataRooms }, Children: lazy.children,
				Label: func(n string) string { return n }, ItemStatus: lazy.state,
				Load: lazy.load(load, log), Open: open,
			}
			if k[0] {
				opts, ts, set = dataBigTree(), bigSelected, dataSet(k[1], bigChosen)
				opts.Open = bigOpen
			}
			opts.Selection = set
			opts.OnSubmit = func(n string) { log("submitted " + n) }
			data.Tree(ts, opts).Style(s.Size(420, 340)).OnChange(func() {
				log(fmt.Sprintf("selected %s, %d chosen", ts.Peek(), dataChosen(set)))
			})
		})
	})
}

// dataBigTree has 100 roots of 999 children: 100,000 nodes, built as they open.
func dataBigTree() data.TreeOptions[string] {
	roots := make([]string, 100)
	for i := range roots {
		roots[i] = fmt.Sprintf("Wing %d", i+1)
	}
	return data.TreeOptions[string]{
		Roots: func() []string { return roots }, Label: func(n string) string { return n },
		Children: func(n string) []string {
			if !strings.HasPrefix(n, "Wing ") || strings.Contains(n, "·") {
				return nil
			}
			return dataWing(n)
		},
	}
}

var dataWings = map[string][]string{}

func dataWing(n string) []string {
	if kids, ok := dataWings[n]; ok {
		return kids
	}
	kids := make([]string, 999)
	for i := range kids {
		kids[i] = fmt.Sprintf("%s · cell %d", n, i+1)
	}
	dataWings[n] = kids
	return kids
}

func dataTreeTableDemo(log func(string)) {
	multiple := ui.NewSignal(false)
	lazy, load := newDataLazy(), formAfter()
	selected, chosen, open := ui.NewSignal(""), ui.NewSet[string](), ui.NewSet[string]()
	order := ui.NewSignal(ui.SortOrder{})
	size := func(n string) int { return len(n)*7 + len(lazy.children(n))*13 }
	text := func(n string) { ui.Text(n).Style(s.SingleLine(true)) }
	dataSection("TreeTable", func() {
		dataControls(func() { ui.Checkbox(multiple, "Multiple") })
		ui.DynamicOn(multiple.Get, func(many bool) {
			set := dataSet(many, chosen)
			data.TreeTable(selected, data.TreeTableOptions[string]{
				Roots: func() []string { return dataRooms }, Children: lazy.children,
				Label: func(n string) string { return n }, ItemStatus: lazy.state,
				Load: lazy.load(load, log), Selection: set, Open: open, Sort: order,
				OnSort: func(o ui.SortOrder) { log(fmt.Sprintf("sort %s descending=%v", o.Column, o.Descending)) },
				Columns: []data.TreeColumn[string]{
					{ID: "name", Title: "Name", MinWidth: 160, Cell: text, Compare: cmp.Compare[string]},
					{ID: "size", Title: "Size", Width: 90, Align: s.End, Cell: func(n string) {
						ui.Text(func() string { return fmt.Sprintf("%d m²", size(n)) })
					}, Compare: func(a, b string) int { return cmp.Compare(size(a), size(b)) }},
					{ID: "kids", Title: "Rooms", Width: 80, Align: s.End, Cell: func(n string) {
						ui.Text(func() string { return strconv.Itoa(len(lazy.children(n))) })
					}},
				},
			}).Style(s.Size(520, 320)).OnChange(func() {
				log(fmt.Sprintf("selected %s, %d chosen", selected.Peek(), dataChosen(set)))
			})
		})
	})
}
