package input

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

var transferCast = []TransferItem{
	{ID: "uika", Label: "Uika"}, {ID: "mutsumi", Label: "Mutsumi"}, {ID: "umiri", Label: "Umiri"},
	{ID: "nyamu", Label: "Nyamu", Disabled: true}, {ID: "sakiko", Label: "Sakiko"},
}

// transferRun is a Transfer of the cast and what its caller hears.
type transferRun struct {
	target  *ui.Signal[[]string]
	items   *ui.Signal[[]TransferItem]
	off     *ui.Signal[bool]
	changes int
}

func transferTester(t *testing.T, target ...string) (*ui.Tester, *transferRun) {
	t.Helper()
	r := &transferRun{target: ui.NewSignalFunc(target, slices.Equal), items: ui.NewSignalFunc(transferCast, slices.Equal), off: ui.NewSignal(false)}
	return open(t, 640, 420, func() {
		Transfer(r.target, r.items, TransferOptions{}).Disabled(r.off).OnChange(func() { r.changes++ })
	}), r
}

func (r *transferRun) want(t *testing.T, when string, target []string, changes int) {
	t.Helper()
	if !slices.Equal(r.target.Peek(), target) || r.changes != changes {
		t.Fatalf("%s: target %q after %d changes, want %q after %d", when, r.target.Peek(), r.changes, target, changes)
	}
}

func TestTransferMoveSelected(t *testing.T) {
	tt, r := transferTester(t, "sakiko")
	must(t, tt.Click("Mutsumi"))
	must(t, tt.Click("Uika"))
	r.want(t, "checked", []string{"sakiko"}, 0)
	must(t, tt.Click("Move to Chosen"))
	r.want(t, "moved", []string{"sakiko", "uika", "mutsumi"}, 1)
	must(t, tt.Click("Sakiko"))
	must(t, tt.Click("Move to Available"))
	r.want(t, "back", []string{"uika", "mutsumi"}, 2)
	// Nothing is checked now, so the buttons are off.
	_ = tt.Click("Move to Available")
	_ = tt.Click("Move to Chosen")
	r.want(t, "nothing checked", []string{"uika", "mutsumi"}, 2)
}

func TestTransferSelectAllSkipsDisabledAndFollowsSearch(t *testing.T) {
	tt, r := transferTester(t)
	must(t, tt.Click("Search Available"))
	tt.Type("u")
	if tt.HasText("Sakiko") {
		t.Fatal("search did not filter")
	}
	must(t, tt.Click("Select all in Available"))
	must(t, tt.Click("Move to Chosen"))
	r.want(t, "select all", []string{"uika", "mutsumi", "umiri"}, 1)
	must(t, tt.Click("Search Available"))
	tt.Type("zzz")
	if !tt.HasText("No matches") {
		t.Fatal("no empty search state")
	}
}

func TestTransferSelectAllTellsItsState(t *testing.T) {
	tt, _ := transferTester(t)
	state := func(when string, checked, mixed bool, description, count string) {
		t.Helper()
		all, ok := tt.AccessByRole(ui.RoleCheckBox, "Select all in Available")
		if !ok || all.Checked != checked || all.Mixed != mixed || all.Description != description || !tt.HasText(count) {
			t.Errorf("%s: found %v, checked %v, mixed %v, description %q, texts %q", when, ok, all.Checked, all.Mixed, all.Description, tt.Texts())
		}
	}
	state("none", false, false, "", "0 / 5")
	must(t, tt.Click("Uika"))
	state("one", false, true, "1 of 4 selected", "1 / 5")
	must(t, tt.Click("Select all in Available"))
	state("from mixed", true, false, "", "4 / 5")
	must(t, tt.Click("Select all in Available"))
	state("cleared", false, false, "", "0 / 5")
}

func TestTransferKeyboardAndStableIDs(t *testing.T) {
	tt, r := transferTester(t)
	must(t, tt.Click("Umiri"))
	// Items reorder and relabel; the check stays on the same ID.
	r.items.Set([]TransferItem{{ID: "umiri", Label: "Yahata Umiri"}, {ID: "uika", Label: "Uika"}})
	tt.Frame()
	if !tt.Focused("Yahata Umiri") {
		t.Fatal("the row lost the focus with its label")
	}
	keys(tt, ui.KeyDown, ui.KeySpace)
	must(t, tt.Click("Move to Chosen"))
	r.want(t, "both", []string{"umiri", "uika"}, 1)
}

func TestTransferFollowsTheCaller(t *testing.T) {
	tt, r := transferTester(t)
	r.target.Set([]string{"uika"})
	tt.Frame()
	if !tt.HasText("0 / 4") || !tt.HasText("0 / 1") || r.changes != 0 {
		t.Fatalf("after the caller's target: %q, %d changes", tt.Texts(), r.changes)
	}
	// A check goes for good as its item turns off.
	must(t, tt.Click("Umiri"))
	off := slices.Clone(transferCast)
	off[2].Disabled = true
	r.items.Set(off)
	tt.Frame()
	r.items.Set(transferCast)
	tt.Frame()
	if access(t, tt, "Umiri").Checked || !tt.HasText("0 / 4") {
		t.Fatalf("the check came back: %q", tt.Texts())
	}
}

func TestTransferDisabledAndBadIDs(t *testing.T) {
	tt, r := transferTester(t)
	r.off.Set(true)
	tt.Frame()
	_ = tt.Click("Uika")
	_ = tt.Click("Move to Chosen")
	r.want(t, "disabled", nil, 0)
	ids := func(id ...string) *ui.Signal[[]string] { return ui.NewSignalFunc(id, slices.Equal[[]string]) }
	const ghost = `mujica: Transfer target ID "ghost" is not an item`
	panics(t, ghost, func() { Transfer(ids("ghost"), transferCast, TransferOptions{}) })
	panics(t, `mujica: Transfer item ID "" is empty or repeated`, func() { Transfer(ids(), []TransferItem{{}}, TransferOptions{}) })
	panics(t, `mujica: Transfer item ID "a" is empty or repeated`, func() { Transfer(ids(), []TransferItem{{ID: "a"}, {ID: "a"}}, TransferOptions{}) })
	panics(t, "mujica: Transfer requires non-nil value signal", func() { Transfer(nil, transferCast, TransferOptions{}) })
	panics(t, "mujica: Transfer requires non-nil items", func() { Transfer(ids(), (func() []TransferItem)(nil), TransferOptions{}) })
	panicsLater(t, tt, ghost, func() { r.target.Set([]string{"ghost"}) })
	tt, r = transferTester(t)
	panicsLater(t, tt, `mujica: Transfer item ID "a" is empty or repeated`, func() { r.items.Set([]TransferItem{{ID: "a"}, {ID: "a"}}) })
}

func TestTransferSnapshot(t *testing.T) {
	target := ui.NewSignalFunc([]string{"sakiko", "mutsumi"}, slices.Equal)
	snapshotAfter(t, "transfer", 620, 380, func() {
		ui.Column().Style(s.Padding(20)).Children(func() { Transfer(target, transferCast, TransferOptions{Height: 200}) })
	}, func(tt *ui.Tester) {
		must(t, tt.Click("Uika"))
		tt.MoveTo(ui.Point{X: 1, Y: 1})
	})
}

func TestTransferSelectAllHitAreaCompact(t *testing.T) {
	target := ui.NewSignalFunc([]string(nil), slices.Equal)
	tt := snaptest.Open(t, 640, 420, core.Settings{Density: theme.Compact}, ui.TesterOptions{}, func() {
		Transfer(target, transferCast, TransferOptions{})
	})
	if r, ok := tt.Find("Select all in Available"); !ok || r.W < 28 || r.H < 28 {
		t.Fatalf("select all %v", r)
	}
}
