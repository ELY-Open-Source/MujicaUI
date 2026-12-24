package display

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var avatarGroupPeople = []AvatarItem{
	{ID: "sakiko", Name: "Sakiko Togawa"}, {ID: "uika", Name: "Uika Misumi"}, {ID: "mutsumi", Name: "Mutsumi Wakaba"},
	{ID: "umiri", Name: "Umiri Yahata"}, {ID: "nyamu", Name: "Nyamu Yutenji"}, {ID: "tomori", Name: "Tomori Takamatsu"},
}

func TestAvatarGroupMaxAndRest(t *testing.T) {
	tt := open(t, 400, 300, func() { AvatarGroup(avatarGroupPeople, AvatarGroupOptions{Max: 3}) })
	tt.Frame()
	if !tt.HasText("+3") {
		t.Fatalf("texts %v", tt.Texts())
	}
	if _, ok := tt.Find("Umiri Yahata"); ok {
		t.Fatal("fourth avatar shown past Max")
	}
}

func TestAvatarGroupNoOverflowNoButton(t *testing.T) {
	tt := open(t, 400, 300, func() { AvatarGroup(avatarGroupPeople[:2], AvatarGroupOptions{}) })
	tt.Frame()
	if tt.HasText("+") {
		t.Fatalf("overflow button with 2 of 4: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	if tt.Focused("Show all 2 people") {
		t.Fatal("hidden overflow button took the focus")
	}
}

func TestAvatarGroupExpandByKeyboard(t *testing.T) {
	var toggles []bool
	tt := open(t, 400, 400, func() {
		AvatarGroup(avatarGroupPeople, AvatarGroupOptions{Max: 2, OnToggle: func(open bool) { toggles = append(toggles, open) }})
	})
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Show all 6 people") {
		t.Fatal("overflow button not focused")
	}
	tt.Key(0, ui.KeyEnter)
	for _, p := range avatarGroupPeople {
		if !tt.HasExactText(p.Name) {
			t.Fatalf("list lacks %q: %v", p.Name, tt.Texts())
		}
	}
	tt.Key(0, ui.KeyTab)
	if list, ok := tt.AccessByRole(ui.RoleScroll, "Show all 6 people"); !ok || !list.Focused {
		t.Fatalf("Tab does not reach the list to scroll it: found %v, %+v", ok, list)
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Tomori Takamatsu") {
		t.Fatal("list still open after Escape")
	}
	if !slices.Equal(toggles, []bool{true, false}) {
		t.Fatalf("toggles %v, want [true false]", toggles)
	}
}

func TestAvatarGroupExpandByClick(t *testing.T) {
	var toggles []bool
	tt := open(t, 400, 400, func() {
		AvatarGroup(avatarGroupPeople, AvatarGroupOptions{Max: 4, OnToggle: func(open bool) { toggles = append(toggles, open) }})
	})
	must(t, tt.Click("+2"))
	if !tt.HasText("Tomori Takamatsu") {
		t.Fatal("list not open")
	}
	tt.ClickAt(ui.Point{X: 390, Y: 390})
	if tt.HasText("Tomori Takamatsu") {
		t.Fatal("list open after outside click")
	}
	must(t, tt.Click("+2"))
	must(t, tt.Click("+2"))
	if tt.HasText("Tomori Takamatsu") || !slices.Equal(toggles, []bool{true, false, true, false}) {
		t.Fatalf("a second click leaves it open; toggles %v", toggles)
	}
}

func TestAvatarGroupFollowsItems(t *testing.T) {
	people, toggles := ui.NewSignalFunc(avatarGroupPeople, nil), []bool{}
	tt := open(t, 400, 400, func() {
		AvatarGroup(people, AvatarGroupOptions{OnToggle: func(open bool) { toggles = append(toggles, open) }})
	})
	must(t, tt.Click("+2"))
	renamed := slices.Clone(avatarGroupPeople)
	renamed[5].Name = "Soyo Nagasaki"
	people.Set(renamed)
	tt.Frame()
	if !tt.HasExactText("Soyo Nagasaki") || tt.HasText("Tomori Takamatsu") {
		t.Fatalf("open list after a rename: %v", tt.Texts())
	}
	people.Set(renamed[1:])
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Show all 5 people"); !ok || !tt.HasExactText("+1") {
		t.Fatalf("the button does not follow the number of people: %v", tt.Texts())
	}
	people.Set(renamed[1:3])
	tt.Frame()
	tt.Frame()
	shown := 0
	for _, text := range tt.Texts() {
		if text == "Uika Misumi" {
			shown++
		}
	}
	// Once as the avatar's name; a row of the open list would be a second.
	if tt.HasText("+") || shown != 1 || !slices.Equal(toggles, []bool{true, false}) {
		t.Fatalf("no overflow left: texts %v, toggles %v", tt.Texts(), toggles)
	}
	if _, ok := tt.Find("Sakiko Togawa"); ok {
		t.Fatal("a removed person still shows")
	}
}

func TestAvatarGroupPanics(t *testing.T) {
	panics(t, "mujica: AvatarGroup Max must not be negative", func() { AvatarGroup(avatarGroupPeople, AvatarGroupOptions{Max: -1}) })
	panics(t, "mujica: AvatarGroup Size must not be negative", func() { AvatarGroup(avatarGroupPeople, AvatarGroupOptions{Size: -1}) })
	panics(t, "mujica: AvatarGroup duplicate key a (keys must be unique)", func() {
		AvatarGroup([]AvatarItem{{ID: "a"}, {ID: "a"}}, AvatarGroupOptions{})
	})
	panics(t, "mujica: AvatarGroup requires non-nil items", func() {
		AvatarGroup((func() []AvatarItem)(nil), AvatarGroupOptions{})
	})
}

func TestAvatarGroupLaterTwinPanics(t *testing.T) {
	people := ui.NewSignalFunc([]AvatarItem{{ID: "a", Name: "Uika"}}, nil)
	tt := open(t, 300, 100, func() { AvatarGroup(people, AvatarGroupOptions{}) })
	panicsLater(t, tt, "mujica: AvatarGroup duplicate key a (keys must be unique)", func() {
		people.Set([]AvatarItem{{ID: "a", Name: "Uika"}, {ID: "a", Name: "Umiri"}})
	})
	people.Set([]AvatarItem{{ID: "b", Name: "Nyamu"}})
	tt.Frame()
	if !tt.HasExactText("N") {
		t.Fatalf("a good list after the bad one: %v", tt.Texts())
	}
}

func TestAvatarGroupSnapshot(t *testing.T) {
	snapshot(t, "avatar_group", 320, 260, func() {
		ui.Column().Style(s.Padding(20), s.Gap(16), s.Align(s.Start)).Children(func() {
			AvatarGroup(avatarGroupPeople[:3], AvatarGroupOptions{})
			AvatarGroup(avatarGroupPeople, AvatarGroupOptions{Max: 3, Size: 40})
		})
	})
}

func TestAvatarGroupSmallButtonHitArea(t *testing.T) {
	tt := open(t, 400, 300, func() {
		ui.Row().Style(s.Align(s.Start)).Children(func() { AvatarGroup(avatarGroupPeople, AvatarGroupOptions{Max: 2, Size: 20}) })
	})
	tt.Frame()
	r, ok := tt.Find("Show all 6 people")
	if !ok || r.W < 28 || r.H < 28 {
		t.Fatalf("hit area %v", r)
	}
}
