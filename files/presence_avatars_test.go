package files

import (
	"fmt"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func presenceSample() []Collaborator {
	return []Collaborator{{ID: "a", Name: "Ada Lovelace"}, {ID: "b", Name: "Blaise Pascal", Away: true},
		{ID: "c", Name: "Carl Gauss"}, {ID: "d", Name: "Dora Maar"}, {ID: "e", Name: "Emmy Noether"}}
}

type presenceProbe struct {
	people    []Collaborator
	following *ui.Signal[string]
	max       int
	disabled  bool
	events    []string
}

func (p *presenceProbe) view() {
	if p.following == nil {
		p.following = ui.NewSignal("")
	}
	ui.Column().Style(s.Padding(12)).Children(func() {
		PresenceAvatars(p.people, PresenceAvatarsOptions{Max: p.max, Following: p.following.Get,
			OnFollow: func(id string) {
				p.following.Set(id)
				p.events = append(p.events, "follow "+id)
			},
			OnUnfollow: func() {
				p.following.Set("")
				p.events = append(p.events, "unfollow")
			}}).Disabled(p.disabled)
	})
}

func TestPresenceAvatarsFollow(t *testing.T) {
	p := &presenceProbe{people: presenceSample(), max: 3}
	tt := show(t, 400, 300, p.view)
	if !tt.HasText("+2") {
		t.Fatalf("overflow missing: %q", tt.Texts())
	}
	if err := tt.Click("Follow Ada Lovelace"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Stop following Ada Lovelace"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("2 more people"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Follow Emmy Noether"); err != nil {
		t.Fatal(err)
	}
	want := []string{"follow a", "unfollow", "follow e"}
	if len(p.events) != 3 || p.events[2] != want[2] {
		t.Fatalf("events %v", p.events)
	}
}

func TestPresenceAvatarsKeyboardAndDisabled(t *testing.T) {
	p := &presenceProbe{people: presenceSample()}
	tt := show(t, 400, 300, p.view)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if p.following.Peek() != "b" {
		t.Fatalf("keyboard followed %q", p.following.Peek())
	}
	p = &presenceProbe{people: presenceSample(), disabled: true}
	tt = show(t, 400, 300, p.view)
	_ = tt.Click("Follow Ada Lovelace")
	if p.following.Peek() != "" {
		t.Fatal("disabled avatars followed")
	}
}

func TestPresenceAvatarsInvalid(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("missing ID did not panic")
		}
	}()
	ui.NewTester(func() { core.Use(nil, (&presenceProbe{people: []Collaborator{{Name: "x"}}}).view) }, 400, 300)
}

func TestPresenceAvatarsSnapshot(t *testing.T) {
	snapshot(t, "presence_avatars", 300, 70, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			PresenceAvatars(presenceSample(), PresenceAvatarsOptions{Following: func() string { return "c" }})
		})
	})
}

func TestPresenceAvatarsSmallHitArea(t *testing.T) {
	tt := ui.NewTester(used(func() {
		PresenceAvatars(presenceSample(), PresenceAvatarsOptions{Size: 12, Max: 1})
	}), 300, 200)
	for _, name := range []string{"Follow Ada Lovelace", "4 more people"} {
		r, ok := tt.Find(name)
		if !ok || r.W < 28 || r.H < 28 {
			t.Fatalf("%s: hit area %v", name, r)
		}
	}
}

func TestPresenceAvatarsLargeOverflow(t *testing.T) {
	people := make([]Collaborator, 100000)
	for i := range people {
		people[i] = Collaborator{ID: fmt.Sprint(i), Name: fmt.Sprintf("Member %d", i)}
	}
	tt := ui.NewTester(used(func() {
		PresenceAvatars(people, PresenceAvatarsOptions{Max: 1})
	}), 400, 300)
	if err := tt.Click("99999 more people"); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, text := range tt.Texts() {
		if strings.HasPrefix(text, "Member ") {
			n++
		}
	}
	if n == 0 || n > 60 {
		t.Fatalf("built %d overflow member labels", n)
	}
}
