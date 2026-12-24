package input

import (
	"bytes"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func TestBannerActionCloseAndAnnounce(t *testing.T) {
	shown, actions, closes := ui.NewSignal(true), 0, 0
	const news = "Warning: Maintenance tonight at 22:00"
	tt := open(t, 700, 200, func() {
		Banner(shown, "Maintenance tonight at 22:00", BannerOptions{
			Severity: fixed(core.SeverityWarning), Action: fixed("Details"), OnAction: func() { actions++ },
		}).OnChange(func() { closes++ })
	})
	if a := tt.Announcements(); !slices.Equal(a, []string{news}) {
		t.Fatalf("announcements %q", a)
	}
	must(t, tt.Click("Details"))
	if actions != 1 || closes != 0 || !shown.Peek() {
		t.Fatalf("action: %d closes %d open %v", actions, closes, shown.Peek())
	}
	keys(tt, ui.KeyTab, ui.KeyEnter) // from Details to Dismiss
	if shown.Peek() || closes != 1 || tt.HasText("Maintenance") {
		t.Fatalf("keyboard close: open %v closes %d", shown.Peek(), closes)
	}
	shown.Set(true)
	tt.Frame()
	if !tt.HasText("Maintenance") || closes != 1 {
		t.Fatalf("opened from outside: %q closes %d", tt.Texts(), closes)
	}
	if a := tt.Announcements(); len(a) == 0 || a[len(a)-1] != news {
		t.Errorf("shown again, announcements %q", a)
	}
}

func TestBannerFollows(t *testing.T) {
	severity, action, message := ui.NewSignal(core.SeverityInfo), ui.NewSignal(""), ui.NewSignal("Syncing")
	tt := open(t, 700, 200, func() {
		Banner(nil, message, BannerOptions{Severity: severity.Get, Action: action.Get})
	})
	info := picture(t, tt)
	if a := tt.Announcements(); len(a) != 0 {
		t.Errorf("an info banner announced %q", a)
	}
	severity.Set(core.SeverityError)
	if bytes.Equal(info, picture(t, tt)) {
		t.Error("a new severity looks the same")
	}
	if _, ok := tt.AccessNamed("Error"); !ok {
		t.Error("the name does not follow the severity")
	}
	action.Set("Retry")
	message.Set("Sync is failing")
	tt.Frame()
	if !tt.HasText("Retry") || !tt.HasText("Sync is failing") {
		t.Errorf("shows %q", tt.Texts())
	}
	must(t, tt.Click("Retry"))
}

func TestBannerDisabledAndFixed(t *testing.T) {
	shown := ui.NewSignal(true)
	tt := open(t, 700, 200, func() {
		ui.Column().Disabled(true).Children(func() {
			Banner(shown, "Read only", BannerOptions{Severity: fixed(core.SeverityError)})
		})
		Banner(nil, "Always here", BannerOptions{})
	})
	_ = tt.Click("Dismiss")
	if !shown.Peek() {
		t.Fatal("disabled banner closed")
	}
	if !tt.HasText("Always here") {
		t.Fatal("banner without open missing")
	}
	panics(t, "mujica: Banner needs a message", func() { Banner(nil, "", BannerOptions{}) })
	panics(t, "mujica: Banner needs a message", func() { Banner(nil, (func() string)(nil), BannerOptions{}) })
	panics(t, "mujica: unknown Severity 7", func() { Banner(nil, "x", BannerOptions{Severity: fixed(core.Severity(7))}) })
}

// TestBannerClosedTakesNoRoom holds the layout of v0.8.3, where a closed banner is no element.
func TestBannerClosedTakesNoRoom(t *testing.T) {
	tt := open(t, 400, 300, func() {
		ui.Column().Style(s.Gap(20)).Children(func() {
			Banner(ui.NewSignal(false), "Gone", BannerOptions{})
			BulkActionBar(fixed(0), nil)
			ui.Text("Below")
		})
	})
	if r, ok := tt.Find("Below"); !ok || r.Y != 0 {
		t.Errorf("what follows a closed banner and an empty bar is at %v", r)
	}
}

func TestBannerSnapshot(t *testing.T) {
	snapshot(t, "banner", 640, 200, func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			Banner(ui.NewSignal(true), "A new version is available.", BannerOptions{Action: fixed("Update")})
			Banner(ui.NewSignal(true), "Your trial ends in 3 days.", BannerOptions{Severity: fixed(core.SeverityWarning)})
			Banner(nil, "Sync is failing; changes stay on this device.", BannerOptions{Severity: fixed(core.SeverityError), Action: fixed("Retry")})
		})
	})
}
