package chat

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestTokenCounterLevels(t *testing.T) {
	for _, tc := range []struct {
		used  int
		text  string
		label string
	}{
		{1234, "≈ 1,234 / 8,000", "About 1,234 of 8,000 tokens"},
		{7500, "≈ 7,500 / 8,000", "About 7,500 of 8,000 tokens"},
		{9100, "≈ 9,100 / 8,000", "About 9,100 of 8,000 tokens, 1,100 over the limit"},
	} {
		used := ui.NewSignal(0)
		tt := open(t, 300, 60, func() { TokenCounter(used.Get, func() int { return 8000 }) })
		used.Set(tc.used)
		tt.Frame()
		if !tt.HasText(tc.text) {
			t.Errorf("%d: texts %q", tc.used, tt.Texts())
		}
		if _, ok := tt.Find(tc.label); !ok {
			t.Errorf("%d: no %q", tc.used, tc.label)
		}
	}
	if tokenThousands(1234567) != "1,234,567" || tokenThousands(12) != "12" {
		t.Fatal("thousands separators")
	}
}

func TestTokenCounterBadLimit(t *testing.T) {
	mustPanic(t, "mujica: TokenCounter needs used >= 0 and limit > 0", func() {
		render(func() { TokenCounter(func() int { return 1 }, func() int { return 0 }) })
	})
}

func TestTokenCounterSnapshot(t *testing.T) {
	snapshot(t, "token_counter", 240, 110, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			for _, used := range []int{1234, 7500, 9100} {
				TokenCounter(func() int { return used }, func() int { return 8000 })
			}
		})
	})
}
