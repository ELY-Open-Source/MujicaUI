package input

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestPasswordInputMaskPasteAndReveal(t *testing.T) {
	pw, changes, submits := ui.NewSignal(""), 0, 0
	tt := open(t, 400, 200, func() {
		root, _ := PasswordInput(pw, PasswordInputOptions{Label: "Password", OnSubmit: func() { submits++ }})
		root.OnChange(func() { changes++ })
	})
	must(t, tt.Click("Password"))
	tt.SetClipboard("s3cr")
	tt.Command("paste")
	tt.Type("et")
	if pw.Peek() != "s3cret" || changes != 2 {
		t.Fatalf("value matched %v (length %d), changes %d", pw.Peek() == "s3cret", len(pw.Peek()), changes)
	}
	tt.SetClipboard("")
	tt.Command("selectAll")
	tt.Command("copy")
	if tt.Clipboard() != "" {
		t.Fatalf("masked field copied %d characters", len(tt.Clipboard()))
	}
	for _, text := range tt.Texts() {
		if text == "s3cret" {
			t.Fatal("masked password shows in the texts")
		}
	}
	if info := access(t, tt, "Password"); !info.Password || info.Value == "s3cret" {
		t.Fatalf("assistive technology reads the masked value: password %v", info.Password)
	}
	must(t, tt.Click("Show password"))
	if _, ok := tt.Find("Hide password"); !ok || pw.Peek() != "s3cret" {
		t.Fatalf("after reveal: value matched %v, hide toggle shown %v", pw.Peek() == "s3cret", ok)
	}
	must(t, tt.Click("Password"))
	tt.Command("selectAll")
	tt.Command("copy")
	if tt.Clipboard() != "s3cret" {
		t.Fatalf("revealed copy matched %v (length %d)", tt.Clipboard() == "s3cret", len(tt.Clipboard()))
	}
	tt.Key(0, ui.KeyEnter)
	if submits != 1 {
		t.Fatalf("submits %d", submits)
	}
	pw.Set("outside")
	tt.Frame()
	if got := access(t, tt, "Password").Value; got != "outside" || changes != 2 {
		t.Fatalf("set from outside: shows %q, changes %d", got, changes)
	}
	must(t, tt.Click("Hide password"))
	if _, ok := tt.Find("Show password"); !ok || !access(t, tt, "Password").Password {
		t.Fatal("hide did not mask again")
	}
	if changes != 2 {
		t.Fatalf("the toggle was heard as an edit: %d", changes)
	}
}

func TestPasswordInputToggleByKeyboard(t *testing.T) {
	tt := open(t, 400, 200, func() { PasswordInput(ui.NewSignal("x"), PasswordInputOptions{Label: "PIN"}) })
	keys(tt, ui.KeyTab, ui.KeyTab, ui.KeySpace)
	if _, ok := tt.Find("Hide password"); !ok {
		t.Fatal("Space on the toggle did not reveal")
	}
}

func TestPasswordInputDisabled(t *testing.T) {
	pw := ui.NewSignal("locked")
	tt := open(t, 400, 200, func() {
		root, _ := PasswordInput(pw, PasswordInputOptions{Label: "Off"})
		root.Disabled(true)
	})
	must(t, tt.Click("Show password"))
	must(t, tt.Click("Off"))
	tt.Type("zz")
	if pw.Peek() != "locked" {
		t.Fatalf("disabled value matched %v (length %d)", pw.Peek() == "locked", len(pw.Peek()))
	}
	if _, ok := tt.Find("Show password"); !ok {
		t.Fatal("disabled toggle revealed")
	}
}

func TestPasswordInputSnapshot(t *testing.T) {
	snapshot(t, "password_input", 420, 220, func() {
		ui.Column().Style(s.Padding(24), s.Gap(12), s.Width(320)).Children(func() {
			PasswordInput(ui.NewSignal(""), PasswordInputOptions{Label: "A", Placeholder: "Password"})
			PasswordInput(ui.NewSignal("versailles"), PasswordInputOptions{Label: "B"})
			PasswordInput(ui.NewSignal("short"), PasswordInputOptions{Label: "E", Error: fixed("At least 8 characters")})
		})
	})
}
