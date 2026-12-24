package data

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

type relic struct {
	ID   int
	Name string
	Age  int
}

type tableHarness struct {
	rows     *ui.Signal[[]relic]
	selected *ui.Signal[int]
	sort     *ui.Signal[ui.SortOrder]
	layout   *ui.Signal[ui.TableLayout]
	filter   *ui.Signal[string]
	status   *ui.Signal[DataStatus]
	opts     DataTableOptions[relic, int]
	compares int
	changes  int
	sorts    int
	density  theme.Density
	seen     map[string]int
}

func newTableHarness(rows []relic) *tableHarness {
	h := &tableHarness{rows: ui.NewSignalFunc(rows, nil), selected: ui.NewSignal(0), filter: ui.NewSignal(""), status: ui.NewSignal(DataReady), seen: map[string]int{}}
	h.sort, h.layout = tableSignals(nil, nil)
	h.opts = DataTableOptions[relic, int]{
		Key:  func(r relic) int { return r.ID },
		Sort: h.sort, Layout: h.layout, Filter: h.filter.Get, Status: h.status.Get, Hidden: ui.NewSet[string](),
		OnSort: func(ui.SortOrder) { h.sorts++ },
		Columns: []DataColumn[relic]{
			{ID: "name", Title: "Name", Sortable: true, Text: func(r relic) string { h.seen[r.Name]++; return r.Name },
				Compare: func(a, b relic) int { h.compares++; return cmp.Compare(a.Name, b.Name) }},
			{ID: "age", Title: "Age", Width: 80, Align: s.End, Sortable: true, Text: func(r relic) string { return strconv.Itoa(r.Age) },
				Compare: func(a, b relic) int { h.compares++; return cmp.Compare(a.Age, b.Age) }},
		},
	}
	return h
}

func (h *tableHarness) view() {
	ui.Column().Style(s.Padding(10), s.Gap(8)).Children(func() {
		DataTable(h.selected, h.rows, h.opts).Style(s.Size(360, 300)).OnChange(func() { h.changes++ })
	})
}

// open shows the table alone in a light window.
func (h *tableHarness) open(t *testing.T, w, height float32) *ui.Tester {
	t.Helper()
	return snaptest.Open(t, w, height, core.Settings{Mode: core.Light, Density: h.density}, ui.TesterOptions{}, h.view)
}

func relics() []relic {
	return []relic{{1, "Censer", 300}, {2, "Altar", 120}, {3, "Bell", 80}, {4, "Diptych", 450}}
}

func (h *tableHarness) order(tt *ui.Tester) []string {
	var names []string
	for _, text := range tt.Texts() {
		for _, r := range h.rows.Peek() {
			// Rows are labeled with their name too: skip the repeat.
			if r.Name == text && (len(names) == 0 || names[len(names)-1] != text) {
				names = append(names, text)
			}
		}
	}
	return names
}

func TestDataTableSortsOnce(t *testing.T) {
	h := newTableHarness(relics())
	tt := h.open(t, 400, 360)
	if got := fmt.Sprint(h.order(tt)); got != "[Censer Altar Bell Diptych]" {
		t.Fatalf("initial order %s", got)
	}
	must(t, tt.Click("Name"))
	if got := fmt.Sprint(h.order(tt)); got != "[Altar Bell Censer Diptych]" || h.sort.Peek() != (ui.SortOrder{Column: "name"}) || h.sorts != 1 {
		t.Fatalf("ascending %s sort %+v sorts %d", got, h.sort.Peek(), h.sorts)
	}
	n := h.compares
	tt.Frame()
	tt.Frame()
	if h.compares != n {
		t.Fatalf("sorted again without a change: %d compares", h.compares-n)
	}
	must(t, tt.Click("Age"))
	must(t, tt.Click("Age"))
	if got := fmt.Sprint(h.order(tt)); got != "[Diptych Censer Altar Bell]" || !h.sort.Peek().Descending || h.changes != 0 {
		t.Fatalf("age descending %s, changes %d", got, h.changes)
	}
	h.sort.Set(ui.SortOrder{Column: "name"}) // from outside
	tt.Frame()
	if got := fmt.Sprint(h.order(tt)); got != "[Altar Bell Censer Diptych]" || h.sorts != 3 {
		t.Fatalf("outside sort %s sorts %d", got, h.sorts)
	}
}

func TestDataTableSelectionFollowsRow(t *testing.T) {
	h := newTableHarness(relics())
	submitted := 0
	h.opts.OnSubmit = func(r relic) { submitted = r.ID }
	tt := h.open(t, 400, 360)
	must(t, tt.Click("Bell"))
	if k := h.selected.Peek(); k != 3 || h.changes != 1 {
		t.Fatalf("selected %d changes %d", k, h.changes)
	}
	_ = tt.Click("Name")
	_ = tt.Click("Name")
	if k := h.selected.Peek(); k != 3 {
		t.Fatalf("after sort selected %d", k)
	}
	tt.Key(0, ui.KeyDown)
	if k := h.selected.Peek(); k != 2 { // descending: Diptych Censer Bell Altar
		t.Fatalf("Down chose %d", k)
	}
	h.filter.Set("ce")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if got := fmt.Sprint(h.order(tt)); got != "[Censer]" || submitted != 0 {
		t.Fatalf("filter rows %s, submitted %d", got, submitted)
	}
	h.filter.Set("")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if k := h.selected.Peek(); k != 2 || submitted != 2 {
		t.Fatalf("selection lost through filter: %d, submitted %d", k, submitted)
	}
	submitted = 0
	h.rows.Set([]relic{{1, "Censer", 300}})
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if submitted != 0 {
		t.Fatal("removed row stays selected")
	}
}

func TestDataTableMultipleMarks(t *testing.T) {
	h := newTableHarness(relics())
	chosen := ui.NewSet[int]()
	h.opts.Selection = chosen
	tt := h.open(t, 400, 360)
	table, _ := tt.Find("Name")
	for _, name := range []string{"Altar", "Diptych"} {
		r, _ := tt.Find(name)
		tt.ClickAt(ui.Point{X: table.X - 28, Y: r.Y + r.H/2}) // the mark column sits before Name
	}
	if n := len(chosen.PeekKeys()); n != 2 || !chosen.PeekHas(2) || !chosen.PeekHas(4) || h.changes != 2 {
		t.Fatalf("marks chose %d, changes %d", n, h.changes)
	}
	if _, ok := tt.Find("Select row"); !ok {
		t.Fatal("row check box has no name")
	}
	_ = tt.Click("Age")
	if len(chosen.PeekKeys()) != 2 || !chosen.PeekHas(4) {
		t.Fatal("selection changed by sorting")
	}
	h.rows.Set(h.rows.Peek()[:2]) // Censer, Altar
	tt.Frame()
	if n := len(chosen.PeekKeys()); n != 1 || !chosen.PeekHas(2) {
		t.Fatalf("prune kept %d", n)
	}
}

// tabTo presses Tab until the element labeled label has the focus.
func tabTo(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	for range 60 {
		if tt.Focused(label) {
			return
		}
		tt.Key(0, ui.KeyTab)
	}
	t.Fatalf("Tab never reached %q", label)
}

func TestDataTableColumnMenuKeyboard(t *testing.T) {
	h := newTableHarness(relics())
	tt := h.open(t, 420, 480)
	tabTo(t, tt, "Columns")
	tt.Key(0, ui.KeyEnter)
	tabTo(t, tt, "Sort Age descending")
	tt.Key(0, ui.KeyEnter)
	if o := h.sort.Peek(); o != (ui.SortOrder{Column: "age", Descending: true}) || h.sorts != 1 {
		t.Fatalf("sort %+v sorts %d", o, h.sorts)
	}
	tabTo(t, tt, "Move Age left")
	tt.Key(0, ui.KeyEnter)
	if l := h.layout.Peek(); fmt.Sprint(l.Order) != "[age name]" {
		t.Fatalf("order %v", l.Order)
	}
	tabTo(t, tt, "Make Age wider")
	tt.Key(0, ui.KeyEnter)
	if l := h.layout.Peek(); l.Widths["age"] != 96 {
		t.Fatalf("widths %v", l.Widths)
	}
	tabTo(t, tt, "Name")
	tt.Key(0, ui.KeySpace)
	if !h.opts.Hidden.PeekHas("name") {
		t.Fatalf("name not hidden: %v", h.opts.Hidden.PeekKeys())
	}
	tabTo(t, tt, "Age")
	tt.Key(0, ui.KeySpace)
	if h.opts.Hidden.PeekHas("age") {
		t.Fatal("hid the last visible column")
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Censer") || !tt.HasText("Age") {
		t.Fatalf("table did not follow the menu: %q", tt.Texts())
	}
}

func TestDataTableCustomCellAndControlled(t *testing.T) {
	h := newTableHarness(relics())
	h.opts.Controlled = true
	h.opts.Columns[0].Cell = func(r relic) { ui.Text("◆ " + r.Name) }
	tt := h.open(t, 400, 360)
	if !tt.HasText("◆ Altar") {
		t.Fatalf("custom cell missing: %q", tt.Texts())
	}
	_ = tt.Click("Name")
	first := ""
	for _, text := range tt.Texts() {
		if strings.HasPrefix(text, "◆ ") {
			first = text
			break
		}
	}
	if h.sorts != 1 || h.compares != 0 || first != "◆ Censer" {
		t.Fatalf("controlled sorted locally: sorts %d compares %d first %q", h.sorts, h.compares, first)
	}
}

func TestDataTableBadOptions(t *testing.T) {
	for want, mutate := range map[string]func(o *DataTableOptions[relic, int]){
		"mujica: DataTable needs Key and Columns":                   func(o *DataTableOptions[relic, int]) { o.Key = nil },
		"mujica: sortable DataTable column needs Compare: name":     func(o *DataTableOptions[relic, int]) { o.Columns[0].Compare = nil },
		"mujica: DataTable column needs a unique ID and Text: name": func(o *DataTableOptions[relic, int]) { o.Columns[1].ID = "name" },
	} {
		h := newTableHarness(relics())
		mutate(&h.opts)
		panics(t, want, func() { h.open(t, 300, 300) })
	}
	panics(t, "mujica: DataTable rows with duplicate keys", func() {
		newTableHarness([]relic{{1, "A", 1}, {1, "B", 2}}).open(t, 300, 300)
	})
}

func TestDataTableStatuses(t *testing.T) {
	h := newTableHarness(nil)
	tt := h.open(t, 400, 360)
	if !tt.HasText("No items") {
		t.Fatalf("empty: %q", tt.Texts())
	}
	h.rows.Set(relics())
	h.filter.Set("zzz")
	tt.Frame()
	if !tt.HasText("No matching rows") {
		t.Fatalf("no match: %q", tt.Texts())
	}
	h.filter.Set("")
	h.status.Set(DataFailed)
	tt.Frame()
	if !tt.HasText("Could not load") || !tt.HasText("Retry") || !tt.HasText("Bell") {
		t.Fatalf("failed append: %q", tt.Texts())
	}
}

func TestDataTableLargeIsVirtualized(t *testing.T) {
	rows := make([]relic, 100_000)
	for i := range rows {
		rows[i] = relic{ID: i, Name: fmt.Sprintf("Relic %06d", (i*7919)%100_000), Age: i % 997}
	}
	h := newTableHarness(rows)
	h.selected.Set(-1)
	for i := 3; i <= 10; i++ {
		id := fmt.Sprintf("c%d", i)
		h.opts.Columns = append(h.opts.Columns, DataColumn[relic]{ID: id, Title: id, Width: 60, Text: func(r relic) string { return id }})
	}
	tt := h.open(t, 400, 360)
	// Rows made since the last step: 300 DIPs show about 7 rows of 36 DIPs, plus overscan.
	const bound = 16
	if len(h.seen) == 0 || len(h.seen) > bound {
		t.Fatalf("built %d rows, bound %d", len(h.seen), bound)
	}
	clear(h.seen)
	must(t, tt.Click("Name"))
	if len(h.seen) > bound || !tt.HasText("Relic 000000") || !tt.HasText("Relic 000001") {
		t.Fatalf("after sort built %d rows, texts %q", len(h.seen), tt.Texts())
	}
	must(t, tt.Click("Relic 000001"))
	n := h.compares
	_ = tt.Click("Name") // descending: the row moves 99,998 places
	tt.Frame()
	if k := h.selected.Peek(); k != rowWithName(rows, "Relic 000001") {
		t.Fatalf("selection lost: %d", k)
	}
	m := h.compares
	if m == n {
		t.Fatal("descending did not sort")
	}
	tt.Frame()
	tt.Frame()
	if h.compares != m {
		t.Fatal("re-sorted each frame")
	}
}

func rowWithName(rows []relic, name string) int {
	for _, r := range rows {
		if r.Name == name {
			return r.ID
		}
	}
	panic(name)
}

func TestDataTableSnapshot(t *testing.T) {
	h := newTableHarness(relics())
	h.opts.Selection = ui.NewSet(3)
	h.sort.Set(ui.SortOrder{Column: "name"})
	snapshot(t, "data_table", 640, 300, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			DataTable(h.selected, h.rows, h.opts).Style(s.Size(600, 260))
		})
	})
}

func TestDataTableSelectionColors(t *testing.T) {
	h := newTableHarness(relics())
	tt := h.open(t, 400, 360)
	must(t, tt.Click("Bell"))
	wantSelection(t, tt, "Bell")
}

func TestDataTableCompactLargeText(t *testing.T) {
	h := newTableHarness(relics())
	h.opts.Selection = ui.NewSet[int]()
	h.density = theme.Compact
	tt := h.open(t, 600, 700)
	tt.SetPreferences(ui.Preferences{TextScale: 2})
	head, _ := tt.Find("Name")
	row, _ := tt.Find("Censer") // the first row, labeled by its first column
	if head.Y+head.H > row.Y-1 {
		t.Fatalf("header text %v runs past the header into row %v", head, row)
	}
	box, ok := tt.Find("Select row")
	if !ok || box.W < theme.MinHitSize || box.H < theme.MinHitSize || box.X < row.X {
		t.Fatalf("check box hit area %v in row %v", box, row)
	}
	if name, _ := tt.Find("Name"); box.X+box.W > name.X {
		t.Fatalf("check box %v overlaps the Name column at %v", box, name.X)
	}
}

func TestDataTableCheckBoxHitWidth(t *testing.T) {
	for _, d := range []theme.Density{theme.Compact, theme.Default} {
		h := newTableHarness(relics())
		h.opts.Selection = ui.NewSet[int]()
		h.density = d
		tt := h.open(t, 400, 360)
		box, _ := tt.Find("Select row")
		if box.W < theme.MinHitSize || box.H < theme.MinHitSize {
			t.Fatalf("%v: check box hit area %v", d, box)
		}
		tt.ClickAt(ui.Point{X: box.X + 1, Y: box.Y + box.H/2}) // its left edge still toggles
		if len(h.opts.Selection.PeekKeys()) != 1 {
			t.Fatalf("%v: left edge of the hit area missed", d)
		}
	}
}
