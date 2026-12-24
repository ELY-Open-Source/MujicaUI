package account

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestTwoFactorInputPasteCompleteAndResend(t *testing.T) {
	logs := accountLogs(t)
	code, done, resent, edits := ui.NewSignal(""), 0, 0, 0
	resendAt, failure := ui.NewSignal(time.Time{}), ui.NewSignal("")
	tt := accountTester(t, 420, 220, func() {
		TwoFactorInput(code, TwoFactorInputOptions{ResendAt: resendAt.Get, Error: failure.Get,
			OnComplete: func() { done++ }, OnResend: func() { resent++ }}).OnChange(func() { edits++ })
	})
	tt.Key(0, ui.KeyTab)
	tt.SetClipboard("381 942")
	tt.Command("paste")
	if code.Peek() != "381942" || done != 1 || edits != 1 {
		t.Fatalf("paste: %d digits, %d completions", len(code.Peek()), done)
	}
	if strings.Contains(logs.String(), "381942") {
		t.Fatal("the code reached the log")
	}
	if err := tt.Click("Resend code"); err != nil {
		t.Fatal(err)
	}
	if resent != 1 {
		t.Fatal("resend not reported")
	}
	resendAt.Set(tt.Now().Add(65 * time.Second))
	failure.Set("That code has expired.")
	tt.Frame()
	if !tt.HasText("Resend in 1:05") && !tt.HasText("Resend in 1:04") || !tt.HasText("That code has expired.") {
		t.Fatalf("countdown: %q", tt.Texts())
	}
	_ = tt.Click("Resend in 1:05")
	if resent != 1 {
		t.Fatal("resent during countdown")
	}
	tt.Advance(66 * time.Second)
	if !has(tt, "Resend code") {
		t.Fatalf("countdown stuck: %q", tt.Texts())
	}
	code.Set("12")
	tt.Frame()
	if !tt.HasText("1") || edits != 1 {
		t.Fatalf("outside set: %q", tt.Texts())
	}
}

func TestTwoFactorInputDisabled(t *testing.T) {
	code := ui.NewSignal("12")
	tt := accountTester(t, 420, 220, func() {
		TwoFactorInput(code, TwoFactorInputOptions{}).Disabled(true)
	})
	tt.Key(0, ui.KeyTab)
	tt.Type("3456")
	if code.Peek() != "12" {
		t.Fatal("disabled input changed")
	}
}

func TestTwoFactorInputSnapshot(t *testing.T) {
	snapshot(t, "two_factor_input", 420, 160, func() {
		code, at := ui.NewSignal("3819"), ui.Current().Now().Add(42*time.Second)
		padded(func() {
			TwoFactorInput(code, TwoFactorInputOptions{ResendAt: func() time.Time { return at }})
		})
	})
}

func TestTwoFactorInputCountdownRoundsUp(t *testing.T) {
	tt := accountTester(t, 420, 220, func() {
		at := ui.Current().Now().Add(100 * time.Millisecond)
		TwoFactorInput(ui.NewSignal(""), TwoFactorInputOptions{ResendAt: func() time.Time { return at }})
	})
	if !tt.HasText("Resend in 0:01") {
		t.Fatal("positive wait must show one remaining second")
	}
}

func TestTwoFactorInputInvalidValueKeepsSecretOutOfPanic(t *testing.T) {
	const secret = "1234567"
	defer func() {
		v := recover()
		if v == nil {
			t.Fatal("oversized code accepted")
		}
		if strings.Contains(fmt.Sprint(v), secret) {
			t.Fatal("code appears in panic")
		}
	}()
	code := ui.NewSignal(secret)
	accountTester(t, 420, 220, func() { TwoFactorInput(code, TwoFactorInputOptions{}) })
}
