package chat

import (
	"maps"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type projectFixture struct {
	s             ProjectListState
	projects      []ChatProject
	owner         *ui.Signal[map[string]string]
	opened        string
	moveTo        string
	moves, change int
}

func newProjectFixture() *projectFixture {
	return &projectFixture{
		s:        ProjectListState{Selected: ui.NewSignal("")},
		projects: []ChatProject{{ID: "p1", Name: "Coronation", Folder: "Court"}, {ID: "p2", Name: "Gardens", Folder: "Court"}, {ID: "p3", Name: "Music"}},
		owner:    ui.NewSignalFunc(map[string]string{"a": "p1", "b": "p1", "c": "p3"}, nil),
	}
}

func (f *projectFixture) view(label string) func() {
	return func() {
		convs := func(id string) []ChatConversation {
			var out []ChatConversation
			for _, conv := range chatConversations() {
				if f.owner.Get()[conv.ID] == id {
					out = append(out, conv)
				}
			}
			return out
		}
		ProjectList(&f.s, f.projects, convs, ProjectListOptions{Label: label,
			OnOpen: func(id string) { f.opened = id },
			OnMove: func(id, to string) {
				next := maps.Clone(f.owner.Peek())
				next[id] = to
				f.owner.Set(next)
				f.moveTo = to
				f.moves++
			},
		}).OnChange(func() { f.change++ })
	}
}

func TestProjectListSelectAndExpand(t *testing.T) {
	f := newProjectFixture()
	tt := chatTester(420, 500, f.view("Projects"))
	if err := tt.Click("Gardens"); err != nil {
		t.Fatal(err)
	}
	if f.s.Selected.Peek() != "p2" || f.change != 1 {
		t.Fatalf("selected %q changes %d", f.s.Selected.Peek(), f.change)
	}
	if tt.HasText("Court etiquette notes") {
		t.Fatal("conversations shown before expanding")
	}
	_ = tt.Click("Show conversations in Coronation")
	if !tt.HasText("Court etiquette notes") || !tt.HasText("Ballroom seating plan") {
		t.Fatalf("texts %q", tt.Texts())
	}
	_ = tt.Click("Court etiquette notes")
	if f.opened != "a" {
		t.Fatalf("opened %q", f.opened)
	}
	// The folder collapses its projects.
	_ = tt.Click("Court")
	if tt.HasText("Gardens") {
		t.Fatal("folder did not collapse")
	}
}

func TestProjectListKeyboard(t *testing.T) {
	f := newProjectFixture()
	tt := chatTester(420, 500, f.view(""))
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Court") {
		t.Fatal("Tab did not enter at the folder")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("Court etiquette notes") {
		t.Fatal("Right did not expand")
	}
	tt.Key(0, ui.KeyEnter)
	if f.s.Selected.Peek() != "p1" {
		t.Fatalf("Enter chose %q", f.s.Selected.Peek())
	}
	tt.Key(0, ui.KeyLeft)
	if tt.HasText("Court etiquette notes") {
		t.Fatal("Left did not collapse")
	}
}

func TestProjectListMoveByMenuAndDrag(t *testing.T) {
	f := newProjectFixture()
	tt := chatTester(420, 500, f.view(""))
	_ = tt.Click("Show conversations in Coronation")
	if err := tt.Click("Move Court etiquette notes"); err != nil {
		t.Fatal(err)
	}
	// The menu opens on Gardens; Down reaches Music.
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if f.owner.Peek()["a"] != "p3" || f.moves != 1 {
		t.Fatalf("menu move: owner %q moves %d", f.owner.Peek()["a"], f.moves)
	}
	from, _ := tt.Find("Ballroom seating plan")
	to, _ := tt.Find("Gardens")
	tt.Drag(ui.Point{X: from.X + 5, Y: from.Y + from.H/2}, ui.Point{X: to.X + 10, Y: to.Y + to.H/2})
	if f.owner.Peek()["b"] != "p2" || f.moveTo != "p2" {
		t.Fatalf("drag move: owner %q", f.owner.Peek()["b"])
	}
}

func TestProjectListDisabled(t *testing.T) {
	f := newProjectFixture()
	tt := chatTester(420, 500, func() { ui.Column().Disabled(true).Children(f.view("")) })
	_ = tt.Click("Gardens")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if f.s.Selected.Peek() != "" || f.moves != 0 {
		t.Fatalf("disabled list acted: %q", f.s.Selected.Peek())
	}
}

func TestProjectListFollowsOutsideSet(t *testing.T) {
	f := newProjectFixture()
	tt := chatTester(420, 500, f.view(""))
	f.s.Selected.Set("p3")
	tt.Frame()
	if !tt.Checked("Music") || tt.Checked("Gardens") || f.change != 0 {
		t.Fatalf("outside set: changes %d", f.change)
	}
}

func TestProjectListSnapshot(t *testing.T) {
	f := newProjectFixture()
	f.s.Selected.Set("p1")
	f.s.open = map[string]*ui.Signal[bool]{"p1": ui.NewSignal(true)}
	f.s.folders = map[string]*ui.Signal[bool]{}
	snapshot(t, "project_list", 380, 280, func() {
		ui.Column().Style(s.Padding(16)).Children(f.view(""))
	})
}
