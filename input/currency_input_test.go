package input

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCurrencyFormatAndParse(t *testing.T) {
	for _, tc := range []struct {
		minor int64
		dec   int
		group bool
		want  string
	}{
		{123450, 2, true, "1,234.50"}, {123450, 2, false, "1234.50"}, {-5, 2, true, "-0.05"},
		{1234567, 0, true, "1,234,567"}, {0, 3, true, "0.000"}, {100000000, 2, true, "1,000,000.00"},
	} {
		if got := CurrencyFormat(tc.minor, tc.dec, tc.group); got != tc.want {
			t.Errorf("CurrencyFormat(%d, %d) = %q, want %q", tc.minor, tc.dec, got, tc.want)
		}
	}
	for text, want := range map[string]int64{"1,234.5": 123450, "0.07": 7, "-12": -1200, " 3 ": 300, "1.": 100} {
		if v, why := currencyInputParse(text, 2); v != want || why != "" {
			t.Errorf("parse %q = %d %q, want %d", text, v, why, want)
		}
	}
	for text, want := range map[string]string{"1.234": "currency_input.precision", "abc": "currency_input.invalid", "": "currency_input.invalid", "1.2.3": "currency_input.invalid", "99999999999999999999": "currency_input.invalid"} {
		if _, why := currencyInputParse(text, 2); why != want {
			t.Errorf("parse %q: %q, want %q", text, why, want)
		}
	}
}

// fieldText copies the focused field's text through the clipboard.
func fieldText(tt *ui.Tester) string {
	tt.Command("selectAll")
	tt.Command("copy")
	return tt.Clipboard()
}

func TestCurrencyInputTypingGroupingAndErrors(t *testing.T) {
	v, off, n := ui.NewSignal(int64(123450)), ui.NewSignal(false), 0
	tt := open(t, 500, 200, func() {
		root, _ := CurrencyInput(v, CurrencyInputOptions{Symbol: "$", Label: "Price"})
		root.Disabled(off).OnChange(func() { n++ })
		Button("Elsewhere", func() {}, ButtonOptions{})
	})
	if !tt.HasText("$") || access(t, tt, "Price").Value != "1,234.50" {
		t.Fatalf("at rest: %q %q", tt.Texts(), access(t, tt, "Price").Value)
	}
	keys(tt, ui.KeyTab)
	if got := fieldText(tt); got != "1234.50" {
		t.Fatalf("focused text %q, want ungrouped", got)
	}
	tt.Command("selectAll")
	tt.Type("2500.255")
	if v.Peek() != 123450 || n != 0 || !tt.HasText("Use at most 2 decimal places") {
		t.Fatalf("too precise: %d (%d) %q", v.Peek(), n, tt.Texts())
	}
	tt.Command("selectAll")
	tt.Type("2500.25")
	if v.Peek() != 250025 || n != 1 || tt.HasText("decimal places") {
		t.Fatalf("typed: %d (%d)", v.Peek(), n)
	}
	keys(tt, ui.KeyTab)
	if got := access(t, tt, "Price").Value; got != "2,500.25" {
		t.Fatalf("text after leaving %q, want grouped", got)
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if got := fieldText(tt); got != "2500.25" {
		t.Fatalf("refocused text %q", got)
	}
	off.Set(true)
	tt.Frame()
	_ = tt.Click("Price")
	tt.Type("9")
	if v.Peek() != 250025 || n != 1 {
		t.Fatalf("disabled edit: %d (%d)", v.Peek(), n)
	}
}

// TestCurrencyInputFollows sets value and Error from outside, at rest, while typed in, and over text that is wrong.
func TestCurrencyInputFollows(t *testing.T) {
	v, problem, n := ui.NewSignal(int64(100)), ui.NewSignal(""), 0
	tt := open(t, 500, 200, func() {
		root, _ := CurrencyInput(v, CurrencyInputOptions{Label: "Price", Error: problem.Get})
		root.OnChange(func() { n++ })
	})
	want := func(step, text string) {
		t.Helper()
		tt.Frame()
		if got := access(t, tt, "Price").Value; got != text {
			t.Errorf("%s: %q, want %q", step, got, text)
		}
	}
	v.Set(1234500)
	want("at rest", "12,345.00")
	keys(tt, ui.KeyTab)
	v.Set(765400)
	want("focused", "7654.00")
	tt.Command("selectAll")
	tt.Type("abc")
	if !tt.HasText("Enter an amount") {
		t.Errorf("no message: %q", tt.Texts())
	}
	v.Set(200)
	want("over wrong text", "2.00")
	if tt.HasText("Enter an amount") || n != 0 {
		t.Errorf("the message stays: %q, OnChange ran %d times", tt.Texts(), n)
	}
	problem.Set("Too little")
	tt.Frame()
	if !tt.HasText("Too little") {
		t.Errorf("no message of the caller: %q", tt.Texts())
	}
}

// TestCurrencyInputCallerAnswers lets OnChange put another value in place of the typed one.
func TestCurrencyInputCallerAnswers(t *testing.T) {
	v := ui.NewSignal(int64(100))
	tt := open(t, 500, 200, func() {
		root, _ := CurrencyInput(v, CurrencyInputOptions{Label: "Price"})
		root.OnChange(func() { v.Set(min(v.Peek(), 5000)) })
	})
	keys(tt, ui.KeyTab)
	tt.Command("selectAll")
	tt.Type("99")
	if got := access(t, tt, "Price").Value; v.Peek() != 5000 || got != "50.00" {
		t.Errorf("value %d shows %q", v.Peek(), got)
	}
}

func TestCurrencyInputNoFractionAndRejects(t *testing.T) {
	v := ui.NewSignal(int64(1500))
	tt := open(t, 300, 100, func() { CurrencyInput(v, CurrencyInputOptions{Symbol: "¥", NoFraction: true, Label: "Amount"}) })
	keys(tt, ui.KeyTab)
	if got := fieldText(tt); got != "1500" {
		t.Fatalf("yen %q", got)
	}
	tt.Command("selectAll")
	tt.Type("12.5")
	if v.Peek() != 1500 || !tt.HasText("Use at most 0 decimal places") {
		t.Fatalf("fraction accepted: %d", v.Peek())
	}
	for want, o := range map[string]CurrencyInputOptions{
		"mujica: CurrencyInput Decimals -1 outside 0..6": {Decimals: -1},
		"mujica: CurrencyInput Decimals 7 outside 0..6":  {Decimals: 7},
		"mujica: CurrencyInput NoFraction with Decimals": {Decimals: 2, NoFraction: true},
	} {
		panics(t, want, func() { CurrencyInput(v, o) })
	}
	panics(t, "mujica: CurrencyInput needs a value", func() { CurrencyInput(nil, CurrencyInputOptions{}) })
}

func TestCurrencyInputSnapshot(t *testing.T) {
	snapshot(t, "currency_input", 520, 80, func() {
		ui.Row().Style(s.Padding(16), s.Gap(12), s.Align(s.Start)).Children(func() {
			field := func(v int64, opts CurrencyInputOptions) ui.Element {
				root, _ := CurrencyInput(ui.NewSignal(v), opts)
				return root.Style(s.Width(150))
			}
			field(1234550, CurrencyInputOptions{Symbol: "$"})
			field(98000, CurrencyInputOptions{Symbol: "¥", NoFraction: true})
			field(0, CurrencyInputOptions{Symbol: "€"}).Disabled(true)
		})
	})
}
