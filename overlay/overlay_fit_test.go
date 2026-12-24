package overlay

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

// overlayLongText is about 372 characters of description.
var overlayLongText = strings.Repeat("The east wing stays sealed until the court returns. ", 7)

// overlayInWindow fails unless every label lies fully inside a w×h window.
func overlayInWindow(t *testing.T, tt *ui.Tester, w, h float32, labels ...string) {
	t.Helper()
	for _, l := range labels {
		r, ok := tt.Find(l)
		if !ok || r.W == 0 || r.H == 0 || r.Y < 0 || r.X < 0 || r.Y+r.H > h || r.X+r.W > w {
			t.Errorf("%q at %+v (found %v) outside the %v×%v window", l, r, ok, w, h)
		}
	}
}

func TestDialogActionsStayInWindowAtLargeText(t *testing.T) {
	tt := open(t, 800, 600, func() {
		name := ui.NewSignal("Ophelia")
		Dialog(ui.NewSignal(true), DialogOptions{Title: fixed("Rename"), Description: fixed(overlayLongText), Actions: func() {
			button("Cancel", input.Secondary)
			button("Save", input.Primary)
		}}, func() { ui.TextInput(name).Label("Name") })
	})
	tt.SetPreferences(ui.Preferences{TextScale: 2})
	tt.Frame()
	overlayInWindow(t, tt, 800, 600, "Cancel", "Save")
}

func TestAlertDialogActionsStayInWindowAtLargeText(t *testing.T) {
	tt := open(t, 800, 600, func() {
		AlertDialog(ui.NewSignal(true), AlertDialogOptions{Title: fixed("Burn?"), Description: fixed(overlayLongText), ConfirmText: fixed("letters")})
	})
	tt.SetPreferences(ui.Preferences{TextScale: 2})
	tt.Frame()
	overlayInWindow(t, tt, 800, 600, "Cancel", "Delete", "Type “letters” to confirm")
}

func TestOverlayPanelFitsWindow(t *testing.T) {
	for _, modal := range []bool{true, false} {
		tt := open(t, 600, 400, func() {
			Overlay(ui.NewSignal(true), OverlayOptions{Modal: modal, Label: "Panel"}, func() {
				ui.Text(strings.Repeat(overlayLongText, 6))
				button("Done", input.Primary)
			})
		})
		tt.Frame()
		panel := bounds(t, tt, ui.RoleDialog, "Panel")
		if panel.W == 0 || panel.X < 16 || panel.Y < 16 || panel.X+panel.W > 584 || panel.Y+panel.H > 384 {
			t.Errorf("modal %v: panel %+v outside the window minus Inset", modal, panel)
		}
	}
}
