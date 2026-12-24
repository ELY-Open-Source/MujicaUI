package input_test

import (
	"log"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func ExampleSwitch() {
	wifi := ui.NewSignal(true)
	view := func() {
		input.Switch(wifi, "Wi-Fi", input.SwitchOptions{}).OnChange(func() {
			log.Println("Wi-Fi:", wifi.Peek())
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleCascader() {
	path := ui.NewSignalFunc([]string(nil), slices.Equal)
	level := func(p []string) input.CascaderLevel {
		if len(p) == 0 {
			return input.CascaderLevel{Nodes: []input.CascaderNode{{Value: "fr", Label: "France"}}}
		}
		return input.CascaderLevel{Nodes: []input.CascaderNode{{Value: "paris", Label: "Paris", Leaf: true}}}
	}
	view := func() {
		input.Cascader(path, input.CascaderOptions{Level: level, Label: "City"})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleMaskedInput() {
	phone := ui.NewSignal("")
	mask := func() string { return "(999) 999-9999" }
	view := func() {
		input.MaskedInput(phone, input.MaskedInputOptions{Mask: mask, Label: "Phone"})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleMasonry() {
	titles := []string{"Sea", "Forest", "Desert", "Glacier"}
	key := func(title string) string { return title }
	view := func() {
		input.Masonry(titles, key, input.MasonryOptions{}, func(title string) {
			ui.Text(title)
		}).Style(s.Size(380, 280))
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleQRCode() {
	level := func() input.QRLevel { return input.QRQuartile }
	view := func() {
		input.QRCode("https://example.com/mujica", input.QRCodeOptions{Level: level})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleTransfer() {
	chosen := ui.NewSignalFunc([]string{"uika"}, slices.Equal)
	items := []input.TransferItem{{ID: "uika", Label: "Uika"}, {ID: "mutsumi", Label: "Mutsumi"}, {ID: "nyamu", Label: "Nyamu", Disabled: true}}
	view := func() {
		input.Transfer(chosen, items, input.TransferOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}
