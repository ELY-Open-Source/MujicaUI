package messaging

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestMemberListGroupsAndChoose(t *testing.T) {
	sel := ui.NewSignal("")
	members := memberTestList(8)
	opened, changes := "", 0
	tt := mediaOpen(t, 400, 500, func() {
		MemberList(sel, members, MemberListOptions{OnOpen: func(id string) { opened = id }}).OnChange(func() { changes++ })
	})
	if !tt.HasText("Online — 6") || !tt.HasText("Offline — 2") || !tt.HasText("Owner") {
		t.Fatalf("texts %v", tt.Texts())
	}
	on, _ := tt.Find("Member 1")
	off, _ := tt.Find("Member 0")
	if off.Y <= on.Y {
		t.Fatal("offline member above the online section")
	}
	if err := tt.Click("Member 1"); err != nil {
		t.Fatal(err)
	}
	if sel.Peek() != "m1" || changes != 1 {
		t.Fatalf("selected %q, changes %d", sel.Peek(), changes)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if sel.Peek() != "m2" || opened != "m2" {
		t.Fatalf("keyboard chose %q, opened %q", sel.Peek(), opened)
	}
	sel.Set("m3")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if opened != "m3" || changes != 2 {
		t.Fatalf("set from outside: opened %q, changes %d", opened, changes)
	}
}

func TestMemberListBuildsOnlyVisible(t *testing.T) {
	members := memberTestList(100000)
	tt := mediaOpen(t, 400, 500, func() { MemberList(ui.NewSignal(""), members, MemberListOptions{}) })
	tt.Frame()
	built := 0
	for _, x := range tt.Texts() {
		if len(x) > 7 && x[:7] == "Member " {
			built++
		}
	}
	if built == 0 || built > 60 {
		t.Fatalf("built %d rows", built)
	}
	r, _ := tt.Find("Member 1")
	tt.Scroll(ui.Point{X: r.X, Y: r.Y}, 0, 20000)
	tt.Advance(time.Second)
	if tt.HasText("Member 1") || !strings.Contains(strings.Join(tt.Texts(), " "), "Member ") {
		t.Fatalf("no far rows after a scroll: %v", tt.Texts())
	}
}

func TestMemberListSnapshot(t *testing.T) {
	members := []Member{{ID: "1", Name: "Sakiko Togawa", Presence: PresenceOnline, Role: "Leader"}, {ID: "2", Name: "Uika Misumi", Presence: PresenceBusy},
		{ID: "3", Name: "Mutsumi Wakaba", Presence: PresenceAway}, {ID: "4", Name: "Umiri Yahata", Presence: PresenceOffline}}
	sel := ui.NewSignal("")
	snapshot(t, "member_list", 340, 300, func() {
		ui.Column().Style(s.Padding(20), s.Width(300)).Children(func() { MemberList(sel, members, MemberListOptions{Height: 260}) })
	})
}

func TestMemberListEmptyDisabledAndReplacement(t *testing.T) {
	members := ui.NewSignalFunc([]Member{{ID: "1", Name: "One", Presence: PresenceOnline}}, func(_, _ []Member) bool { return false })
	sel, disabled, events := ui.NewSignal(""), ui.NewSignal(true), 0
	tt := mediaOpen(t, 400, 400, func() {
		ui.Column().Disabled(disabled).Children(func() {
			MemberList(sel, members, MemberListOptions{OnOpen: func(string) { events++ }}).OnChange(func() { events++ })
		})
	})
	_ = tt.Click("One")
	tt.Key(0, ui.KeyEnter)
	if sel.Peek() != "" || events != 0 {
		t.Fatal("disabled member changed")
	}
	disabled.Set(false)
	members.Set([]Member{{ID: "1", Name: "One", Presence: PresenceOffline}})
	tt.Frame()
	if !tt.HasText("Offline — 1") || tt.HasText("Online — 1") {
		t.Fatal("replacement kept stale groups")
	}
	members.Set(nil)
	tt.Frame()
	if !tt.HasText("No members") {
		t.Fatal("empty state missing")
	}
}
