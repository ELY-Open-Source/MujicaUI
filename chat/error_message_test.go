package chat

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const errorMessageText = `429 Too Many Requests: {"error":"rate_limit","retry_after":30}`

func TestErrorMessageKeepsTextAndRetries(t *testing.T) {
	retries := 0
	tt := open(t, 500, 200, func() { ErrorMessage(errorMessageText, func() { retries++ }, ErrorMessageOptions{}) })
	if !tt.HasText(errorMessageText) || !tt.HasText("Something went wrong") {
		t.Fatalf("texts %q", tt.Texts())
	}
	_ = tt.Click("Retry")
	if retries != 1 {
		t.Fatalf("retries %d", retries)
	}
}

func TestErrorMessageRateLimitCountdown(t *testing.T) {
	retries := 0
	until := ui.NewSignal(time.Time{})
	tt := open(t, 500, 200, func() {
		ErrorMessage(errorMessageText, func() { retries++ }, ErrorMessageOptions{Title: "Rate limited by the API", RetryAt: until.Get})
	})
	until.Set(tt.Now().Add(2500 * time.Millisecond))
	tt.Frame()
	if !tt.HasText("Retry in 3 s") {
		t.Fatalf("countdown missing: %q", tt.Texts())
	}
	_ = tt.Click("Retry in 3 s")
	if retries != 0 {
		t.Fatal("retried during the rate limit")
	}
	tt.Advance(3 * time.Second)
	_ = tt.Click("Retry")
	if retries != 1 {
		t.Fatalf("retries %d after the limit lifted", retries)
	}
}

func TestErrorMessageNeedsText(t *testing.T) {
	mustPanic(t, "mujica: ErrorMessage needs the error text", func() {
		render(func() { ErrorMessage("", func() {}, ErrorMessageOptions{}) })
	})
}

func TestErrorMessageSnapshot(t *testing.T) {
	snapshot(t, "error_message", 520, 150, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { ErrorMessage(errorMessageText, func() {}, ErrorMessageOptions{}) })
	})
}
