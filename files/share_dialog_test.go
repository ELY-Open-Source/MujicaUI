package files

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

type shareProbe struct {
	open     *ui.Signal[bool]
	members  *ui.Signal[[]ShareMember]
	disabled bool
	invites  []ShareInvite
	changed  []string
	removed  []string
	copied   int
}

func shareMembersSignal(m ...ShareMember) *ui.Signal[[]ShareMember] { return ui.NewSignalFunc(m, nil) }

func newShareProbe() *shareProbe {
	return &shareProbe{open: ui.NewSignal(true), members: shareMembersSignal(
		ShareMember{ID: "o", Name: "Ada Lovelace", Email: "ada@court.org", Permission: PermissionEdit, Owner: true},
		ShareMember{ID: "b", Name: "Blaise Pascal", Email: "blaise@court.org", Permission: PermissionView},
	)}
}

func (p *shareProbe) view() {
	ShareDialog(p.open, p.members, ShareDialogOptions{Title: "Ledger", Link: "https://court.org/ledger",
		Disabled:     func() bool { return p.disabled },
		OnInvite:     func(i ShareInvite) { p.invites = append(p.invites, i) },
		OnPermission: func(id string) { p.changed = append(p.changed, id) },
		OnRemove:     func(id string) { p.removed = append(p.removed, id) },
		OnCopied:     func() { p.copied++ },
	})
}

func TestShareDialogInvite(t *testing.T) {
	p := newShareProbe()
	tt := show(t, 640, 520, p.view)
	if !tt.HasText("Share “Ledger”") || !tt.HasText("Owner") {
		t.Fatalf("texts %q", tt.Texts())
	}
	for !tt.Focused("Email to invite") {
		tt.Key(0, ui.KeyTab)
	}
	tt.Type("carl@court.org")
	tt.Key(0, ui.KeyEnter)
	if len(p.invites) != 1 || p.invites[0] != (ShareInvite{"carl@court.org", PermissionView}) {
		t.Fatalf("invites %v", p.invites)
	}
}

func TestShareDialogChangeRemoveCopy(t *testing.T) {
	p := newShareProbe()
	tt := show(t, 640, 520, p.view)
	if err := tt.Click("Copy link"); err != nil {
		t.Fatal(err)
	}
	if p.copied != 1 || tt.Clipboard() != "https://court.org/ledger" {
		t.Fatalf("copied %d clipboard %q", p.copied, tt.Clipboard())
	}
	if err := tt.Click("Remove Blaise Pascal"); err != nil {
		t.Fatal(err)
	}
	if len(p.removed) != 1 || len(p.members.Peek()) != 1 || tt.HasText("Blaise Pascal") {
		t.Fatalf("removed %v members %v", p.removed, p.members.Peek())
	}
	if tt.HasText("Remove Ada Lovelace") {
		t.Fatal("owner can be removed")
	}
}

func TestShareDialogPermissionChange(t *testing.T) {
	p := newShareProbe()
	tt := show(t, 640, 520, p.view)
	// Two "Can view" selects show: the invite's, then Blaise's.
	inv, _ := tt.Find("Permission for the invite")
	r, _ := tt.Find("Blaise Pascal")
	tt.ClickAt(ui.Point{X: inv.X + inv.W/2, Y: r.Y + r.H/2})
	if err := tt.Click("Can comment"); err != nil {
		t.Fatal(err)
	}
	if p.members.Peek()[1].Permission != PermissionComment || len(p.changed) != 1 || p.changed[0] != "b" {
		t.Fatalf("permission %d changed %v", p.members.Peek()[1].Permission, p.changed)
	}
}

func TestShareDialogDisabled(t *testing.T) {
	p := newShareProbe()
	p.disabled = true
	tt := show(t, 640, 520, p.view)
	_ = tt.Click("Remove Blaise Pascal")
	_ = tt.Click("Copy link")
	if len(p.members.Peek()) != 2 || p.copied != 0 {
		t.Fatal("disabled dialog acted")
	}
}

func TestShareDialogSnapshot(t *testing.T) {
	snapshot(t, "share_dialog", 560, 440, func() { newShareProbe().view() })
}

func TestShareDialogAncestorDisabledCloses(t *testing.T) {
	open, disabled := ui.NewSignal(true), ui.NewSignal(false)
	members := shareMembersSignal(ShareMember{ID: "a", Name: "Ada"})
	tt := show(t, 600, 400, func() {
		ui.Column().Disabled(disabled.Get).Children(func() {
			ShareDialog(open, members, ShareDialogOptions{Title: "Decree"})
		})
	})
	disabled.Set(true)
	tt.Frame()
	tt.Frame()
	if open.Peek() || tt.HasText("Share “Decree”") {
		t.Fatal("disabled dialog stayed open")
	}
}

func TestShareDialogCopyCallback(t *testing.T) {
	open := ui.NewSignal(true)
	var copied []string
	tt := show(t, 600, 400, func() {
		ShareDialog(open, shareMembersSignal(), ShareDialogOptions{Title: "Ledger", Link: "https://court.org/ledger", OnCopy: func(s string) { copied = append(copied, s) }})
	})
	if err := tt.Click("Copy link"); err != nil {
		t.Fatal(err)
	}
	if len(copied) != 1 || copied[0] != "https://court.org/ledger" || tt.Clipboard() != "" {
		t.Fatalf("callback count %d, clipboard %q", len(copied), tt.Clipboard())
	}
}
func TestShareDialogLargeList(t *testing.T) {
	members := make([]ShareMember, 100000)
	for i := range members {
		members[i] = ShareMember{ID: fmt.Sprint(i), Name: fmt.Sprintf("Member %d", i)}
	}
	tt := show(t, 640, 520, func() {
		ShareDialog(ui.NewSignal(true), ui.NewSignalFunc(members, nil), ShareDialogOptions{Title: "Roster"})
	})
	n := 0
	for _, text := range tt.Texts() {
		if strings.HasPrefix(text, "Member ") {
			n++
		}
	}
	if n == 0 || n > 60 {
		t.Fatalf("built %d member labels", n)
	}
}

func TestShareDialogSameTitleIndependent(t *testing.T) {
	openA, openB := ui.NewSignal(true), ui.NewSignal(false)
	var invited []ShareInvite
	tt := show(t, 640, 520, func() {
		ui.Column().Children(func() {
			ShareDialog(openA, shareMembersSignal(), ShareDialogOptions{Title: "Ledger"})
			ShareDialog(openB, shareMembersSignal(), ShareDialogOptions{Title: "Ledger", OnInvite: func(i ShareInvite) { invited = append(invited, i) }})
		})
	})
	for i := 0; i < 10 && !tt.Focused("Email to invite"); i++ {
		tt.Key(0, ui.KeyTab)
	}
	tt.Type("ada@court.org")
	openA.Set(false)
	openB.Set(true)
	tt.Frame()
	if err := tt.Click("Invite"); err != nil {
		t.Fatal(err)
	}
	if len(invited) != 0 {
		t.Fatal("second instance inherited invitation draft")
	}
}
