package feedback

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func TestAlertActionAndClose(t *testing.T) {
	open := ui.NewSignal(true)
	actions, closes := 0, 0
	tt := motionFrames(t, func() {
		Alert(open, "Disk almost full", AlertOptions{Severity: core.SeverityWarning, Title: "Storage", Action: "Free space",
			OnAction: func() { actions++ }}).OnChange(func() { closes++ })
	}, 500, 300)
	click(t, tt, "Free space")
	if actions != 1 || closes != 0 || !open.Peek() {
		t.Fatalf("actions %d closes %d open %v", actions, closes, open.Peek())
	}
	click(t, tt, "Dismiss")
	if open.Peek() || closes != 1 {
		t.Fatalf("after dismiss open %v closes %d", open.Peek(), closes)
	}
	if tt.HasText("Disk almost full") {
		t.Fatal("closed alert still shows")
	}
}

func TestAlertKeyboard(t *testing.T) {
	open := ui.NewSignal(true)
	actions := 0
	tt := motionFrames(t, func() {
		Alert(open, "Sync failed", AlertOptions{Severity: core.SeverityError, Action: "Retry", OnAction: func() { actions++ }})
	}, 500, 300)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if actions != 1 {
		t.Fatalf("Enter on action: %d", actions)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if open.Peek() {
		t.Fatal("Space on dismiss left it open")
	}
}

func TestAlertWithoutOpenHasNoDismiss(t *testing.T) {
	tt := motionFrames(t, func() { Alert(nil, "Read only", AlertOptions{}) }, 500, 300)
	if _, ok := tt.Find("Dismiss"); ok {
		t.Fatal("dismiss button without open")
	}
	if _, ok := tt.Find("Information"); !ok {
		t.Fatal("alert lacks its severity name")
	}
}

func TestAlertAnnouncesWarningsOnce(t *testing.T) {
	sev := ui.NewSignal(core.SeverityInfo)
	tt := snaptest.Open(t, 500, 300, core.Settings{Locale: core.ZhCN}, ui.TesterOptions{}, func() {
		ui.DynamicOn(sev.Get, func(v core.Severity) { Alert(nil, "磁盘已满", AlertOptions{Severity: v}) })
	})
	if a := tt.Announcements(); len(a) != 0 {
		t.Fatalf("info announced %q", a)
	}
	sev.Set(core.SeverityError)
	tt.Frame()
	tt.Frame()
	if a := tt.Announcements(); !slices.Equal(a, []string{"错误: 磁盘已满"}) {
		t.Fatalf("error announcements %q", a)
	}
}

func TestAlertFollowsMessage(t *testing.T) {
	msg := ui.NewSignal("Saving failed")
	tt := motionFrames(t, func() { Alert(nil, msg, AlertOptions{Severity: core.SeverityError}) }, 500, 300)
	msg.Set("Still failing")
	tt.Frame()
	if a := tt.Announcements(); !tt.HasText("Still failing") || !slices.Equal(a, []string{"Error: Saving failed", "Error: Still failing"}) {
		t.Fatalf("texts %q announcements %q", tt.Texts(), a)
	}
}

func TestAlertPanicsWithoutMessage(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic")
		}
	}()
	ui.Render(used(func() { Alert(nil, "", AlertOptions{}) }), 300, 200, 1)
}

func TestAlertSnapshot(t *testing.T) {
	open := ui.NewSignal(true)
	snapshot(t, "alert", 560, 400, func() {
		ui.Column().Style(s.Padding(20), s.Gap(12)).Children(func() {
			Alert(nil, "A new version is ready to install.", AlertOptions{})
			Alert(open, "Your changes were saved.", AlertOptions{Severity: core.SeveritySuccess})
			Alert(nil, "The certificate expires in 3 days.", AlertOptions{Severity: core.SeverityWarning, Title: "Certificate"})
			Alert(open, "The archive could not be read.", AlertOptions{Severity: core.SeverityError, Title: "Import failed", Action: "Retry"})
		})
	})
}
