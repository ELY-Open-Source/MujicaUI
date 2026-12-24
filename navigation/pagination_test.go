package navigation

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func total(n int) func() int { return func() int { return n } }

func TestPaginationItems(t *testing.T) {
	for _, tc := range []struct {
		cur, pages int
		want       []int
	}{
		{1, 1, []int{1}},
		{3, 7, []int{1, 2, 3, 4, 5, 6, 7}},
		{1, 20, []int{1, 2, 3, 4, 5, 0, 20}},
		{10, 20, []int{1, 0, 9, 10, 11, 0, 20}},
		{20, 20, []int{1, 0, 16, 17, 18, 19, 20}},
	} {
		if got := paginationItems(tc.cur, tc.pages, 1); !slices.Equal(got, tc.want) {
			t.Errorf("items(%d, %d) = %v, want %v", tc.cur, tc.pages, got, tc.want)
		}
	}
	if got := paginationKeys([]int{1, 0, 9, 10, 11, 0, 20}); !slices.Equal(got, []int{1, -1, 9, 10, 11, -2, 20}) {
		t.Errorf("keys %v", got)
	}
}

func TestPaginationNavigate(t *testing.T) {
	page, changes := ui.NewSignal(1), 0
	tt := open(t, 700, 120, func() {
		Pagination(page, ui.NewSignal(10), PaginationOptions{Total: total(95)}).OnChange(func() { changes++ })
	})
	// Previous is disabled on page 1, so Tab lands on "1".
	keys(tt, ui.KeyTab, ui.KeyRight, ui.KeyEnter)
	if page.Peek() != 2 || changes != 1 {
		t.Fatalf("keyboard: page %d changes %d", page.Peek(), changes)
	}
	must(t, tt.Click("Next page"))
	if page.Peek() != 3 || changes != 2 {
		t.Fatalf("next: page %d changes %d", page.Peek(), changes)
	}
	must(t, tt.Click("10"))
	if page.Peek() != 10 {
		t.Fatalf("click 10: page %d", page.Peek())
	}
	_ = tt.Click("Next page")
	if page.Peek() != 10 || changes != 3 {
		t.Fatalf("next past the end: page %d changes %d", page.Peek(), changes)
	}
}

func TestPaginationFollows(t *testing.T) {
	page, size, changes := ui.NewSignal(1), ui.NewSignal(10), 0
	tt := open(t, 800, 120, func() {
		Pagination(page, size, PaginationOptions{Total: total(200), PageSizes: []int{10, 50}}).OnChange(func() { changes++ })
	})
	page.Set(3)
	tt.Frame()
	if _, ok := tt.Find("Page 3, current"); !ok {
		t.Fatalf("page set from outside: %q", tt.Texts())
	}
	size.Set(50)
	tt.Frame()
	if !tt.HasText("50 / page") || tt.HasExactText("5") || !tt.HasExactText("4") || changes != 0 {
		t.Fatalf("size set from outside: %q changes %d", tt.Texts(), changes)
	}
}

func TestPaginationCorrectsOnTotalChange(t *testing.T) {
	page, n, changes := ui.NewSignal(9), ui.NewSignal(95), 0
	tt := open(t, 700, 120, func() {
		Pagination(page, ui.NewSignal(10), PaginationOptions{Total: n.Get}).OnChange(func() { changes++ })
	})
	n.Set(31)
	tt.Frame()
	if page.Peek() != 4 || changes != 1 {
		t.Fatalf("page %d changes %d, want 4 and 1", page.Peek(), changes)
	}
	n.Set(0)
	tt.Frame()
	if page.Peek() != 1 {
		t.Fatalf("empty total: page %d", page.Peek())
	}
}

func TestPaginationPageSizeKeepsRecord(t *testing.T) {
	page, size, changes := ui.NewSignal(3), ui.NewSignal(10), 0
	tt := open(t, 800, 300, func() {
		Pagination(page, size, PaginationOptions{Total: total(200), PageSizes: []int{10, 20, 50}}).OnChange(func() { changes++ })
	})
	must(t, tt.Click("10 / page"))
	must(t, tt.Click("50 / page"))
	// Record 21 was first on page 3; with 50 per page it is on page 1.
	if size.Peek() != 50 || page.Peek() != 1 || changes != 1 {
		t.Fatalf("size %d page %d changes %d", size.Peek(), page.Peek(), changes)
	}
	page.Set(2)
	tt.Frame()
	must(t, tt.Click("50 / page"))
	must(t, tt.Click("20 / page"))
	// Record 51 is on page 3 of 20.
	if size.Peek() != 20 || page.Peek() != 3 || changes != 2 {
		t.Fatalf("back: size %d page %d changes %d", size.Peek(), page.Peek(), changes)
	}
}

func TestPaginationSizesCloseAsItTurnsOff(t *testing.T) {
	off := ui.NewSignal(false)
	tt := open(t, 800, 300, func() {
		Pagination(ui.NewSignal(1), ui.NewSignal(10), PaginationOptions{Total: total(200), PageSizes: []int{10, 50}}).Disabled(off)
	})
	must(t, tt.Click("10 / page"))
	if !tt.HasText("50 / page") {
		t.Fatalf("the sizes did not open: %q", tt.Texts())
	}
	off.Set(true)
	tt.Frame()
	if tt.HasText("50 / page") {
		t.Fatalf("the sizes stay open: %q", tt.Texts())
	}
}

func TestPaginationJump(t *testing.T) {
	page, changes := ui.NewSignal(1), 0
	tt := snaptest.Open(t, 900, 120, core.Settings{Locale: core.ZhCN}, ui.TesterOptions{}, func() {
		Pagination(page, ui.NewSignal(10), PaginationOptions{Total: total(100), Jump: true}).OnChange(func() { changes++ })
	})
	must(t, tt.Click("页码"))
	tt.Type("42")
	keys(tt, ui.KeyEnter)
	if page.Peek() != 1 || !tt.HasText("1–10") {
		t.Fatalf("out of range accepted: page %d texts %q", page.Peek(), tt.Texts())
	}
	field := func() ui.AccessInfo {
		info, _ := tt.AccessNamed("页码")
		return info
	}
	if !field().Invalid {
		t.Fatal("a rejected page is not told as invalid")
	}
	keys(tt, ui.KeyBackspace)
	if field().Invalid || tt.HasText("1–10") {
		t.Fatalf("typing did not clear the error: %q", tt.Texts())
	}
	keys(tt, ui.KeyBackspace)
	tt.Type("7")
	keys(tt, ui.KeyEnter)
	if page.Peek() != 7 || tt.HasText("1–10") || changes != 1 {
		t.Fatalf("jump: page %d changes %d texts %q", page.Peek(), changes, tt.Texts())
	}
}

func TestPaginationDisabled(t *testing.T) {
	page := ui.NewSignal(2)
	tt := open(t, 700, 120, func() { Pagination(page, ui.NewSignal(10), PaginationOptions{Total: total(50)}).Disabled(true) })
	_ = tt.Click("Next page")
	_ = tt.Click("4")
	if page.Peek() != 2 {
		t.Fatalf("disabled pagination moved to %d", page.Peek())
	}
}

func TestPaginationInvalid(t *testing.T) {
	const size, sizes, negative = "mujica: Pagination pageSize must be positive", "mujica: Pagination pageSize is not one of PageSizes", "mujica: Pagination Total is negative"
	view := func(size int, opts PaginationOptions) func() {
		return func() { Pagination(ui.NewSignal(1), ui.NewSignal(size), opts) }
	}
	viewPanics(t, negative, view(10, PaginationOptions{Total: total(-1)}))
	viewPanics(t, size, view(0, PaginationOptions{}))
	viewPanics(t, sizes, view(15, PaginationOptions{PageSizes: []int{10, 20}}))
	viewPanics(t, "mujica: Pagination Siblings is negative", view(10, PaginationOptions{Siblings: -1}))
	viewPanics(t, "mujica: Pagination requires non-nil page signal", func() { Pagination(nil, ui.NewSignal(10), PaginationOptions{}) })
	viewPanics(t, "mujica: Pagination requires non-nil pageSize signal", func() { Pagination(ui.NewSignal(1), nil, PaginationOptions{}) })
	n, per := ui.NewSignal(50), ui.NewSignal(10)
	later := func() { Pagination(ui.NewSignal(1), per, PaginationOptions{Total: n.Get, PageSizes: []int{10}}) }
	laterPanics(t, negative, n, -1, later)
	laterPanics(t, size, per, 0, later)
	laterPanics(t, sizes, per, 15, later)
}

func TestPaginationSnapshot(t *testing.T) {
	snapshot(t, "pagination", 760, 140, func() {
		ui.Column().Style(s.Padding(16), s.Gap(16)).Children(func() {
			Pagination(ui.NewSignal(10), ui.NewSignal(20), PaginationOptions{Total: total(400), PageSizes: []int{10, 20, 50}, Jump: true})
			Pagination(ui.NewSignal(1), ui.NewSignal(20), PaginationOptions{Total: total(45)}).Disabled(true)
		})
	})
}
