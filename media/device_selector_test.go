package media

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

var deviceTestList = MediaDevices{
	Microphones: []MediaDevice{{"m1", "Built-in Microphone"}, {"m2", "Studio Mic"}},
	Cameras:     []MediaDevice{},
	Speakers:    []MediaDevice{{"s1", "Headphones"}},
}

func deviceTester(t *testing.T, sel *ui.Signal[DeviceSelection], devices MediaDevices, disabled bool, n *int) *ui.Tester {
	return snaptest.Open(t, 500, 400, core.Settings{}, ui.TesterOptions{}, func() {
		ui.Column().Style(s.Padding(20), s.Width(420)).Disabled(disabled).Children(func() {
			DeviceSelector(sel, fixed(devices)).OnChange(func() { *n++ })
		})
	})
}

func TestDeviceSelectorChoose(t *testing.T) {
	sel, n := ui.NewSignal(DeviceSelection{Microphone: "m1"}), 0
	tt := deviceTester(t, sel, deviceTestList, false, &n)
	if !tt.HasText("Built-in Microphone") || !tt.HasText("No devices found") {
		t.Fatalf("texts %v", tt.Texts())
	}
	if err := tt.Click("Built-in Microphone"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Studio Mic"); err != nil {
		t.Fatal(err)
	}
	if sel.Peek().Microphone != "m2" || n != 1 {
		t.Fatalf("selection %+v changes %d", sel.Peek(), n)
	}
	sel.Set(DeviceSelection{Microphone: "m1"})
	tt.Frame()
	if !tt.HasText("Built-in Microphone") || n != 1 {
		t.Fatalf("the app's choice: texts %v changes %d", tt.Texts(), n)
	}
}

func TestDeviceSelectorHidesNilListsAndDisabled(t *testing.T) {
	sel, n := ui.NewSignal(DeviceSelection{}), 0
	tt := deviceTester(t, sel, MediaDevices{Speakers: deviceTestList.Speakers}, true, &n)
	if tt.HasText("Camera") || tt.HasText("Microphone") {
		t.Fatalf("nil lists shown: %v", tt.Texts())
	}
	_ = tt.Click("Choose a device")
	_ = tt.Click("Headphones")
	if sel.Peek().Speaker != "" || n != 0 {
		t.Fatal("disabled selector chose")
	}
}

func TestDeviceSelectorBadLists(t *testing.T) {
	sel := ui.NewSignal(DeviceSelection{})
	mediaPanics(t, "duplicate", func() {
		DeviceSelector(sel, fixed(MediaDevices{Cameras: []MediaDevice{{"a", "A"}, {"a", "B"}}}))
	})
	gone := ui.NewSignal(DeviceSelection{Camera: "x"})
	mediaPanics(t, "unknown selection", func() {
		DeviceSelector(gone, fixed(MediaDevices{Cameras: []MediaDevice{{"a", "A"}}}))
	})
}

func TestDeviceSelectorSnapshot(t *testing.T) {
	sel := ui.NewSignal(DeviceSelection{Microphone: "m2", Speaker: "s1"})
	devices := ui.NewSignalFunc(deviceTestList, nil)
	snapshot(t, "device_selector", 460, 190, func() {
		ui.Column().Style(s.Padding(20), s.Width(420)).Children(func() {
			DeviceSelector(sel, devices.Get)
		})
	})
}
