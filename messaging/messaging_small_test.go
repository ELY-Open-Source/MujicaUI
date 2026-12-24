package messaging

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func TestMessagingChineseWeekdays(t *testing.T) {
	date := time.Date(2026, 10, 6, 15, 4, 0, 0, time.UTC)
	st := ui.NewSignal(CustomStatus{Until: date})
	until := ui.NewSignal(time.Time{})
	tt := snaptest.Open(t, 900, 900, core.Settings{Locale: core.ZhCN}, ui.TesterOptions{}, func() {
		StatusSetter(st, StatusSetterOptions{Location: time.UTC})
		SnoozePicker(until, SnoozePickerOptions{Now: time.Date(2026, 10, 5, 10, 0, 0, 0, time.UTC), Location: time.UTC})
		MailReader(func() Mail { return Mail{Subject: "Test", From: "a@example.com", Date: date} }, MailReaderOptions{})
	})
	if !tt.HasText("2026年10月6日 星期二 15:04") || !tt.HasText("星期二 15:04") || !tt.HasText("星期二 09:00") {
		t.Fatalf("weekday texts=%v", tt.Texts())
	}
}
