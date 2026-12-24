package chat

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// toolMenuApp holds tools and what the menu reported.
type toolMenuApp struct {
	web, code, mail *ui.Signal[bool]
	authorized, off *ui.Signal[bool]
	changed         int
	auth            []string
}

func newToolMenuApp(web bool) *toolMenuApp {
	return &toolMenuApp{web: ui.NewSignal(web), code: ui.NewSignal(false), mail: ui.NewSignal(false),
		authorized: ui.NewSignal(false), off: ui.NewSignal(false)}
}

func (a *toolMenuApp) view() {
	ui.Column().Style(s.Padding(16), s.Align(s.Start)).Disabled(a.off).Children(func() {
		ToolToggleMenu(func() []ToolItem {
			return []ToolItem{
				{ID: "web", Label: "Web search", Description: "Search the open web", On: a.web},
				{ID: "code", Label: "Code execution", On: a.code},
				{ID: "mail", Label: "Mail", Description: "Read your inbox", On: a.mail, NeedsAuth: true, Authorized: a.authorized.Get()},
			}
		}, ToolToggleMenuOptions{OnAuthorize: func(id string) { a.auth = append(a.auth, id) }}).OnChange(func() { a.changed++ })
	})
}

func TestToolToggleMenuSwitchesAndAuthorization(t *testing.T) {
	a := newToolMenuApp(true)
	tt := open(t, 500, 500, a.view)
	if err := tt.Click("Tools, 1 on"); err != nil {
		t.Fatal(err)
	}
	_ = tt.Click("Code execution")
	if !a.code.Peek() || a.changed != 1 {
		t.Fatalf("code %v changed %v", a.code.Peek(), a.changed)
	}
	if !tt.HasText("Needs authorization") {
		t.Fatalf("auth mark missing: %q", tt.Texts())
	}
	_ = tt.Click("Authorize Mail")
	if a.mail.Peek() || len(a.auth) != 1 || a.auth[0] != "mail" {
		t.Fatalf("mail %v auth %v", a.mail.Peek(), a.auth)
	}
	a.authorized.Set(true)
	tt.Frame()
	_ = tt.Click("Mail")
	if !a.mail.Peek() {
		t.Fatal("authorized tool did not turn on")
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Search the open web") {
		t.Fatal("Escape did not close the panel")
	}
}

func TestToolToggleMenuClosesWhenDisabled(t *testing.T) {
	a := newToolMenuApp(false)
	tt := open(t, 500, 500, a.view)
	_ = tt.Click("Tools, 0 on")
	a.off.Set(true)
	tt.Frame()
	if tt.HasText("Search the open web") {
		t.Fatal("panel stayed open under a disabled control")
	}
}

func TestToolToggleMenuSnapshot(t *testing.T) {
	snapshotAfter(t, "tool_toggle_menu", 400, 360, newToolMenuApp(true).view, func(tt *ui.Tester) { _ = tt.Click("Tools, 1 on") })
}

func TestToolToggleMenuFollowsOutsideSet(t *testing.T) {
	a := newToolMenuApp(false)
	tt := open(t, 500, 500, a.view)
	a.web.Set(true)
	tt.Frame()
	if _, ok := tt.Find("Tools, 1 on"); !ok || a.changed != 0 {
		t.Fatalf("outside set: changes %d texts %q", a.changed, tt.Texts())
	}
}
