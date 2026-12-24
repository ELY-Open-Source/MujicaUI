package data

import (
	"fmt"
	"image/color"
	"runtime"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

type listHarness struct {
	ids      *ui.Signal[[]int]
	selected *ui.Signal[int]
	status   *ui.Signal[DataStatus]
	empty    *ui.Signal[string]
	opts     ListOptions[int, int]
	list     ui.Element
	// built counts the items that stand.
	built    int
	changes  int
	submits  int
	retries  int
	listSize [2]s.Length
}

func newListHarness(n int) *listHarness {
	h := &listHarness{listSize: [2]s.Length{300, 360}, selected: ui.NewSignal(-1), status: ui.NewSignal(DataReady), empty: ui.NewSignal("")}
	ids := make([]int, n)
	for i := range ids {
		ids[i] = i
	}
	h.ids = ui.NewSignalFunc(ids, nil)
	h.opts = ListOptions[int, int]{
		Key:      func(id int) int { return id },
		Label:    func(id int) string { return fmt.Sprintf("Item %d", id) },
		Status:   h.status.Get,
		Empty:    h.empty.Get,
		Error:    always("Vault sealed"),
		OnSubmit: func(int) { h.submits++ },
		OnRetry:  func() { h.retries++ },
	}
	return h
}

func (h *listHarness) view() {
	ui.Column().Style(s.Padding(10)).Children(func() {
		h.list = List(h.selected, h.ids, h.opts, func(id int) {
			h.built++
			ui.OnCleanup(func() { h.built-- })
			ui.Text(h.opts.Label(id)).Style(s.SingleLine(true))
		}).Style(s.Size(h.listSize[0], h.listSize[1])).OnChange(func() { h.changes++ })
	})
}

func TestListSingleSelect(t *testing.T) {
	h := newListHarness(20)
	tt := showLight(t, 400, 400, h.view)
	if h.selected.Peek() != -1 || h.changes != 0 {
		t.Fatal("the list chose by itself")
	}
	must(t, tt.Click("Item 3"))
	if k := h.selected.Peek(); k != 3 || h.changes != 1 {
		t.Fatalf("selected %v, changes %d", k, h.changes)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	if k := h.selected.Peek(); k != 5 || h.changes != 3 {
		t.Fatalf("after Down×2 selected %d, want 5; changes %d", k, h.changes)
	}
	tt.Key(0, ui.KeyEnd)
	if k := h.selected.Peek(); k != 19 {
		t.Fatalf("End selected %d", k)
	}
	tt.Key(0, ui.KeyEnter)
	if h.submits != 1 {
		t.Fatalf("submits %d", h.submits)
	}
	changes := h.changes
	h.selected.Set(17) // from outside
	tt.Frame()
	if h.changes != changes {
		t.Fatal("an outside choice was reported")
	}
	tt.Key(0, ui.KeyDown)
	if k := h.selected.Peek(); k != 18 {
		t.Fatalf("Down after an outside choice of 17 chose %d", k)
	}
}

func TestListKeyFollowsInsert(t *testing.T) {
	h := newListHarness(10)
	tt := showLight(t, 400, 400, h.view)
	must(t, tt.Click("Item 4"))
	h.ids.Set(append([]int{100, 101}, h.ids.Peek()...))
	tt.Frame()
	if k := h.selected.Peek(); k != 4 {
		t.Fatalf("selection moved to %d after insert", k)
	}
	ids := slices.Clone(h.ids.Peek())
	h.ids.Set(append(ids[:5], ids[7:]...)) // drops items 3 and 4
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if h.submits != 0 {
		t.Fatal("removed item still chosen")
	}
}

func TestListMultiple(t *testing.T) {
	h := newListHarness(10)
	h.opts.Selection = ui.NewSet[int]()
	tt := showLight(t, 400, 400, h.view)
	must(t, tt.Click("Item 1"))
	clickWith(t, tt, ui.Cmd, "Item 4")
	clickWith(t, tt, ui.Shift, "Item 6")
	// Shift extends from the Cmd-click on item 4; macOS keeps item 1, Windows and Linux replace it.
	want := []int{4, 5, 6}
	if runtime.GOOS == "darwin" {
		want = append([]int{1}, want...)
	}
	got := h.opts.Selection.PeekKeys()
	slices.Sort(got)
	if !slices.Equal(got, want) || h.changes != 3 {
		t.Fatalf("chosen %v, want %v; changes %d", got, want, h.changes)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	if n := len(h.opts.Selection.PeekKeys()); n != 10 {
		t.Fatalf("select all chose %d", n)
	}
}

func gridHarness() *listHarness {
	h := newListHarness(12)
	h.opts.Grid = true
	h.opts.ItemWidth, h.opts.ItemHeight = 80, 60
	h.listSize = [2]s.Length{380, 300}
	return h
}

func TestListGridKeyboard(t *testing.T) {
	h := gridHarness()
	tt := showLight(t, 420, 340, h.view)
	must(t, tt.Click("Item 0"))
	tt.Key(0, ui.KeyRight)
	if k := h.selected.Peek(); k != 1 {
		t.Fatalf("Right chose %d", k)
	}
	tt.Key(0, ui.KeyDown)
	if k := h.selected.Peek(); k <= 1 {
		t.Fatalf("Down chose %d, want a later row", k)
	}
}

func TestListStatuses(t *testing.T) {
	h := newListHarness(0)
	tt := showLight(t, 400, 400, h.view)
	if !tt.HasText("No items") {
		t.Fatalf("empty: %q", tt.Texts())
	}
	h.empty.Set("Nothing in the vault")
	tt.Frame()
	if !tt.HasText("Nothing in the vault") {
		t.Fatalf("custom empty: %q", tt.Texts())
	}
	h.status.Set(DataLoading)
	tt.Frame()
	if !tt.HasText("Loading") || tt.HasText("Nothing") {
		t.Fatalf("loading: %q", tt.Texts())
	}
	h.status.Set(DataFailed)
	tt.Frame()
	if err := tt.Click("Retry"); err != nil || h.retries != 1 || !tt.HasText("Vault sealed") {
		t.Fatalf("failed: %v retries %d texts %q", err, h.retries, tt.Texts())
	}
	h.ids.Set([]int{1, 2})
	h.status.Set(DataLoadingMore)
	tt.Frame()
	if !tt.HasText("Item 2") || !tt.HasText("Loading more") {
		t.Fatalf("loading more: %q", tt.Texts())
	}
}

func TestListLargeIsVirtualized(t *testing.T) {
	h := newListHarness(100_000)
	tt := showLight(t, 400, 400, h.view)
	// Rows are at least 36 DIPs: 360 DIPs show 10, plus overscan.
	const bound = 24
	if h.built == 0 || h.built > bound {
		t.Fatalf("first frame built %d items, bound %d", h.built, bound)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if h.built > bound || !tt.HasText("Item 99999") {
		t.Fatalf("after scroll built %d, texts %q", h.built, tt.Texts())
	}
	must(t, tt.Click("Item 99997"))
	if k := h.selected.Peek(); k != 99997 {
		t.Fatalf("selected %d", k)
	}
}

func TestListSnapshot(t *testing.T) {
	names := []string{"Matins", "Lauds", "Prime", "Terce", "Sext", "None"}
	snapshot(t, "list", 640, 260, func() {
		at := []int{0, 1, 2, 3, 4, 5}
		opts := ListOptions[int, int]{Key: func(i int) int { return i }, Label: func(i int) string { return names[i] }}
		rows, grid := opts, opts
		rows.Selection = ui.NewSet(1, 2)
		grid.Grid, grid.ItemWidth, grid.ItemHeight = true, 100, 64
		ui.Row().Style(s.Padding(16), s.Gap(16)).Children(func() {
			List(ui.NewSignal(-1), at, rows, func(i int) { ui.Text(names[i]) }).Style(s.Size(220, 228))
			List(ui.NewSignal(4), at, grid, func(i int) {
				ui.Text(names[i]).Style(s.FontWeight(600))
				ui.Text("Office").Style(s.TextColor(core.Tokens().TextMuted))
			}).Style(s.Size(360, 228))
		})
	})
}

func TestListKeyFollowsLargeReorder(t *testing.T) {
	h := newListHarness(5000)
	tt := showLight(t, 400, 400, h.view)
	must(t, tt.Click("Item 3"))
	ids := slices.Clone(h.ids.Peek())
	slices.Reverse(ids)
	h.ids.Set(ids)
	tt.Frame()
	if k := h.selected.Peek(); k != 3 {
		t.Fatalf("after reversing: selected %d", k)
	}
	tt.Key(0, ui.KeyDown)
	if k := h.selected.Peek(); k != 2 {
		t.Fatalf("Down after reversing chose %d, want the item now below", k)
	}
}

func TestListGridKeyFollowsInsert(t *testing.T) {
	h := gridHarness()
	tt := showLight(t, 420, 340, h.view)
	must(t, tt.Click("Item 2"))
	h.ids.Set([]int{100, 0, 1, 2, 101, 3, 4, 5})
	tt.Frame()
	if k := h.selected.Peek(); k != 2 {
		t.Fatalf("after insert: selected %d", k)
	}
	tt.Key(0, ui.KeyRight)
	if k := h.selected.Peek(); k != 101 {
		t.Fatalf("Right after insert chose %d, want the item now beside", k)
	}
}

func TestListSelectionColors(t *testing.T) {
	h := newListHarness(5)
	tt := showLight(t, 400, 400, h.view)
	must(t, tt.Click("Item 1"))
	wantSelection(t, tt, "Item 1")
}

// wantSelection fails t unless the row of text shows the Selection color.
func wantSelection(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	r, _ := tt.Find(text)
	got := color.RGBAModel.Convert(tt.Image().At(int(r.X+r.W-6), int(r.Y+r.H/2))).(color.RGBA)
	if want := toRGBA(theme.Light().Selection); got != want {
		t.Fatalf("selected row background %v, want Selection %v", got, want)
	}
}

func TestListTwinKeys(t *testing.T) {
	h := newListHarness(0)
	h.ids.Set([]int{7, 7})
	defer func() {
		if recover() == nil {
			t.Fatal("no panic on twin keys")
		}
	}()
	showLight(t, 300, 300, h.view)
}
