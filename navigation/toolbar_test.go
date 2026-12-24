package navigation

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/icons"
)

type toolbarLog struct{ clicks []string }

func (l *toolbarLog) click(name string) func() {
	return func() { l.clicks = append(l.clicks, name) }
}

func (l *toolbarLog) view(width float32) {
	ui.Column().Style(s.Width(width)).Children(func() {
		Toolbar(ToolbarOptions{Label: "Format"}, func() {
			ToolbarGroup(func() {
				ToolbarButton("Bold", l.click("Bold"), ToolbarButtonOptions{Icon: icons.Must("bold")})
				ToolbarButton("Italic", l.click("Italic"), ToolbarButtonOptions{Icon: icons.Must("italic")})
				ToolbarButton("Underline", l.click("Underline"), ToolbarButtonOptions{Icon: icons.Must("underline")})
			})
			ToolbarSeparator()
			ToolbarButton("Copy", l.click("Copy"), ToolbarButtonOptions{Icon: icons.Must("copy"), ShowLabel: true})
			ToolbarButton("Delete", l.click("Delete"), ToolbarButtonOptions{Icon: icons.Must("trash-2")}).Disabled(true)
			ToolbarButton("Share", l.click("Share"), ToolbarButtonOptions{})
		})
	})
}

func TestToolbarClickAndArrows(t *testing.T) {
	l := &toolbarLog{}
	tt := open(t, 700, 100, func() { l.view(600) })
	must(t, tt.Click("Italic"))
	// Underline, Copy, then Share, skipping disabled Delete.
	keys(tt, ui.KeyRight, ui.KeyRight, ui.KeyRight, ui.KeyEnter, ui.KeyHome, ui.KeySpace)
	_ = tt.Click("Delete")
	if want := []string{"Italic", "Share", "Bold"}; !slices.Equal(l.clicks, want) {
		t.Fatalf("clicks %q, want %q", l.clicks, want)
	}
}

func TestToolbarOverflow(t *testing.T) {
	l := &toolbarLog{}
	tt := open(t, 520, 300, func() { l.view(180) })
	tt.Frame()
	if r, ok := tt.Find("Share"); ok && r.W > 0 {
		t.Fatalf("Share should overflow, at %+v", r)
	}
	must(t, tt.Click("More"))
	menu := tt.Menu()
	if !slices.Contains(menu, "Share") || !slices.Contains(menu, "Copy") {
		t.Fatalf("overflow menu %q", menu)
	}
	must(t, tt.ChooseMenuItem("Share"))
	tt.Frame()
	if !slices.Equal(l.clicks, []string{"Share"}) {
		t.Fatalf("overflow choice clicked %q", l.clicks)
	}
}

func TestToolbarButtonLabelFollows(t *testing.T) {
	name := ui.NewSignal("Mute")
	tt := open(t, 300, 100, func() {
		Toolbar(ToolbarOptions{}, func() { ToolbarButton(name, func() {}, ToolbarButtonOptions{}) })
	})
	name.Set("Unmute")
	tt.Frame()
	if !tt.HasExactText("Unmute") || tt.HasExactText("Mute") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestToolbarInvalid(t *testing.T) {
	const unnamed = "mujica: ToolbarButton needs a label"
	viewPanics(t, unnamed, func() { ToolbarButton("", func() {}, ToolbarButtonOptions{Icon: icons.Must("copy")}) })
	viewPanics(t, unnamed, func() { ToolbarButton((*ui.Signal[string])(nil), func() {}, ToolbarButtonOptions{}) })
	viewPanics(t, `mujica: ToolbarButton "Copy" requires non-nil onClick`, func() { ToolbarButton("Copy", nil, ToolbarButtonOptions{}) })
	viewPanics(t, `mujica: Toolbar "Format" requires non-nil fn`, func() { Toolbar(ToolbarOptions{Label: "Format"}, nil) })
	viewPanics(t, "mujica: ToolbarGroup requires non-nil fn", func() { ToolbarGroup(nil) })
}

func TestToolbarSnapshot(t *testing.T) {
	l := &toolbarLog{}
	snapshot(t, "toolbar", 520, 140, func() {
		ui.Column().Style(s.Padding(16), s.Gap(16)).Children(func() {
			l.view(180)
			l.view(420)
		})
	})
}
