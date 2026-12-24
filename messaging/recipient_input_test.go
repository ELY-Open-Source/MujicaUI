package messaging

import (
	"net/mail"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func recipientList() []Contact {
	return []Contact{{Name: "Uika Misumi", Email: "uika@example.com"}, {Name: "Umiri Yahata", Email: "umiri@example.com"},
		{Name: "Sakiko Togawa", Email: "sakiko@example.com"}}
}

func recipientOpen(t *testing.T, list *ui.Signal[[]string]) *ui.Tester {
	return mediaOpen(t, 520, 400, func() {
		ui.Column().Style(s.Padding(20), s.Width(400)).Children(func() {
			RecipientInput(list, RecipientInputOptions{Contacts: recipientList, Label: "To"})
		})
	})
}

func TestRecipientInputRefreshesContacts(t *testing.T) {
	recipients := ui.NewSignalFunc[[]string](nil, nil)
	contacts := ui.NewSignalFunc([]Contact{{Name: "Alice", Email: "alice@example.com"}}, nil)
	tt := mediaOpen(t, 500, 300, func() {
		RecipientInput(recipients, RecipientInputOptions{Contacts: contacts.Get, Label: "To"})
	})
	if err := tt.Click("To"); err != nil {
		t.Fatal(err)
	}
	tt.Type("ali")
	contacts.Set([]Contact{{Name: "Alina", Email: "alina@example.com"}})
	tt.Frame()
	if !tt.HasText("Alina") || tt.HasText("Alice") {
		t.Fatalf("stale contacts: %v", tt.Texts())
	}
}

func TestRecipientInputChangeAndOutsideSet(t *testing.T) {
	recipients := ui.NewSignalFunc[[]string](nil, nil)
	changes := 0
	tt := mediaOpen(t, 500, 300, func() {
		root, _ := RecipientInput(recipients, RecipientInputOptions{Contacts: recipientList, Label: "To"})
		root.OnChange(func() { changes++ })
	})
	if err := tt.Click("To"); err != nil {
		t.Fatal(err)
	}
	tt.Type("a@example.com,")
	if changes != 1 {
		t.Fatalf("typed address: %d changes", changes)
	}
	tt.Type("yah")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if changes != 2 || len(recipients.Peek()) != 2 {
		t.Fatalf("picked address: %d changes, %v", changes, recipients.Peek())
	}
	recipients.Set([]string{"b@example.com"})
	tt.Frame()
	if !tt.HasText("b@example.com") || tt.HasText("a@example.com") || changes != 2 {
		t.Fatalf("outside set: %d changes, %v", changes, tt.Texts())
	}
}

func TestRecipientInputPopupFitsWindow(t *testing.T) {
	recipients := ui.NewSignalFunc[[]string](nil, nil)
	tt := mediaOpen(t, 320, 280, func() {
		ui.Column().Style(s.Position(s.Absolute), s.Left(190), s.Top(220), s.Width(110)).Children(func() {
			RecipientInput(recipients, RecipientInputOptions{Contacts: recipientList, Label: "To"})
		})
	})
	if err := tt.Click("To"); err != nil {
		t.Fatal(err)
	}
	tt.Type("ui")
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	r, ok := tt.Find("Contacts")
	if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > 320 || r.Y+r.H > 280 {
		t.Fatalf("popup bounds: %+v", r)
	}
}

func TestRecipientInputDisabledPreservesAddresses(t *testing.T) {
	recipients := ui.NewSignalFunc([]string{"a@example.com"}, nil)
	tt := mediaOpen(t, 500, 300, func() {
		ui.Column().Disabled(true).Children(func() {
			RecipientInput(recipients, RecipientInputOptions{Contacts: recipientList, Label: "To"})
		})
	})
	_ = tt.Click("To")
	tt.Type("b@example.com,")
	tt.Key(0, ui.KeyEnter)
	_ = tt.Click("Remove a@example.com")
	if !slices.Equal(recipients.Peek(), []string{"a@example.com"}) {
		t.Fatalf("disabled recipients: %v", recipients.Peek())
	}
}

func TestRecipientInputValidates(t *testing.T) {
	list := ui.NewSignalFunc[[]string](nil, nil)
	tt := recipientOpen(t, list)
	if err := tt.Click("To"); err != nil {
		t.Fatal(err)
	}
	tt.Type("nobody")
	tt.Key(0, ui.KeyEnter)
	if len(list.Peek()) != 0 || !tt.HasText(`"nobody" is not an email address`) {
		t.Fatalf("invalid address kept: %v %v", list.Peek(), tt.Texts())
	}
	tt.Command("selectAll")
	tt.Type("guest@example.com,")
	if !slices.Equal(list.Peek(), []string{"guest@example.com"}) {
		t.Fatalf("list %v", list.Peek())
	}
}

func TestRecipientInputSuggests(t *testing.T) {
	list := ui.NewSignalFunc[[]string](nil, nil)
	tt := recipientOpen(t, list)
	if err := tt.Click("To"); err != nil {
		t.Fatal(err)
	}
	tt.Type("yah")
	if !tt.HasText("Umiri Yahata") || tt.HasText("Sakiko Togawa") {
		t.Fatalf("suggestions %v", tt.Texts())
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(list.Peek(), []string{"Umiri Yahata <umiri@example.com>"}) {
		t.Fatalf("list %v", list.Peek())
	}
	tt.Type("ui")
	if err := tt.Click("Uika Misumi <uika@example.com>"); err != nil {
		t.Fatal(err)
	}
	if len(list.Peek()) != 2 || list.Peek()[1] != "Uika Misumi <uika@example.com>" {
		t.Fatalf("click pick %v", list.Peek())
	}
	tt.Type("sa")
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("sakiko@example.com") {
		t.Fatal("Escape did not hide suggestions")
	}
}

func TestRecipientInputSnapshot(t *testing.T) {
	list := ui.NewSignalFunc([]string{"Uika Misumi <uika@example.com>", "guest@example.com"}, nil)
	snapshot(t, "recipient_input", 460, 120, func() {
		ui.Column().Style(s.Padding(20), s.Width(420)).Children(func() {
			RecipientInput(list, RecipientInputOptions{Contacts: recipientList, Label: "To"})
		})
	})
}

func TestRecipientInputQuotesDisplayNames(t *testing.T) {
	recipients := ui.NewSignalFunc[[]string](nil, nil)
	tt := mediaOpen(t, 500, 300, func() {
		RecipientInput(recipients, RecipientInputOptions{Label: "To", Contacts: func() []Contact {
			return []Contact{{Name: "Doe, Jane", Email: "jane@example.com"}}
		}})
	})
	if err := tt.Click("To"); err != nil {
		t.Fatal(err)
	}
	tt.Type("jane")
	if err := tt.Click(`"Doe, Jane" <jane@example.com>`); err != nil {
		t.Fatal(err)
	}
	if len(recipients.Peek()) != 1 {
		t.Fatalf("recipients=%v texts=%v", recipients.Peek(), tt.Texts())
	}
	addr, err := mail.ParseAddress(recipients.Peek()[0])
	if err != nil || addr.Name != "Doe, Jane" || addr.Address != "jane@example.com" {
		t.Fatalf("quoted address=%v error=%v", recipients.Peek(), err)
	}
}

func TestRecipientInputTabShowsFocusRing(t *testing.T) {
	recipients := ui.NewSignalFunc[[]string](nil, nil)
	var focus s.Color
	tt := mediaOpen(t, 500, 300, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			focus = ui.Untrack(func() s.Color { return core.Resolved().Focus })
			RecipientInput(recipients, RecipientInputOptions{Contacts: recipientList, Label: "To"})
		})
	})
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	if err := tt.Click("To"); err != nil {
		t.Fatal(err)
	}
	tt.Type("ui")
	tt.Key(0, ui.KeyTab)
	label := "Uika Misumi <uika@example.com>"
	if !tt.Focused(label) {
		t.Fatal("Tab did not focus suggestion")
	}
	r, ok := tt.Find(label)
	if !ok {
		t.Fatal("suggestion missing")
	}
	pixels := 0
	img := tt.Image()
	for y := int(r.Y) - 4; y < int(r.Y+r.H)+4; y++ {
		for x := int(r.X) - 4; x < int(r.X+r.W)+4; x++ {
			if x >= int(r.X) && x < int(r.X+r.W) && y >= int(r.Y) && y < int(r.Y+r.H) {
				continue
			}
			pixel := img.RGBAAt(x, y)
			if pixel.R == focus.R && pixel.G == focus.G && pixel.B == focus.B {
				pixels++
			}
		}
	}
	if pixels == 0 {
		t.Fatal("keyboard suggestion has no focus ring")
	}
	tt.Key(0, ui.KeyEnter)
	if len(recipients.Peek()) != 1 {
		t.Fatal("focused suggestion did not commit")
	}
}
