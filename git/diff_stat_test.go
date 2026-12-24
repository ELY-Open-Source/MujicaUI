package git

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func num(n int) func() int { return func() int { return n } }

func TestDiffStatFollows(t *testing.T) {
	added := ui.NewSignal(1)
	tt := show(t, 300, 60, func() { DiffStat(added.Get, num(3), DiffStatOptions{}) })
	added.Set(40)
	tt.Frame()
	if _, ok := tt.Find("40 additions, 3 deletions"); !ok || !tt.HasText("+40") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestDiffStatBlocks(t *testing.T) {
	for _, tc := range []struct{ a, d, n, plus, minus int }{
		{0, 0, 5, 0, 0},
		{10, 0, 5, 5, 0},
		{0, 3, 5, 0, 5},
		{6, 4, 5, 3, 2},
		{1000, 1, 5, 4, 1},
		{1, 1000, 5, 1, 4},
		{1, 1, 1, 1, 0},
	} {
		p, m := diffStatBlocks(tc.a, tc.d, tc.n)
		if p != tc.plus || m != tc.minus {
			t.Errorf("blocks(%d,%d,%d) = %d,%d want %d,%d", tc.a, tc.d, tc.n, p, m, tc.plus, tc.minus)
		}
	}
}

func TestDiffStatTextAndName(t *testing.T) {
	tt := show(t, 300, 60, func() {
		DiffStat(num(12), num(3), DiffStatOptions{})
	})
	if !tt.HasText("+12") || !tt.HasText("−3") {
		t.Fatalf("counts: %q", tt.Texts())
	}
	if _, ok := tt.Find("12 additions, 3 deletions"); !ok {
		t.Fatal("not named for assistive technology")
	}
	for _, tc := range []struct{ a, d, n int }{{-1, 0, 0}, {0, -1, 0}, {1, 1, -2}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%v did not panic", tc)
				}
			}()
			render(func() {
				DiffStat(num(tc.a), num(tc.d), DiffStatOptions{Blocks: tc.n})
			})
		}()
	}
}

func TestDiffStatSnapshot(t *testing.T) {
	snapshot(t, "diff_stat", 360, 120, func() {
		ui.Column().Style(s.Padding(16), s.Gap(10)).Children(func() {
			DiffStat(num(128), num(32), DiffStatOptions{})
			DiffStat(num(4), num(0), DiffStatOptions{})
			DiffStat(num(0), num(0), DiffStatOptions{Blocks: 8})
		})
	})
}
