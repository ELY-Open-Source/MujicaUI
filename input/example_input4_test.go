//go:build mujica_old

package input_test

import (
	"log"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func ExampleSwitch() {
	wifi := true
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if input.Switch(c, &wifi, "Wi-Fi", input.SwitchOptions{}).Changed() {
			log.Println("Wi-Fi:", wifi)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCascader() {
	var path []string
	level := func(p []string) input.CascaderLevel {
		if len(p) == 0 {
			return input.CascaderLevel{Nodes: []input.CascaderNode{{Value: "fr", Label: "France"}}}
		}
		return input.CascaderLevel{Nodes: []input.CascaderNode{{Value: "paris", Label: "Paris", Leaf: true}}}
	}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.Cascader(c, &path, input.CascaderOptions{Level: level, Label: "City"})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMaskedInput() {
	phone := ""
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.MaskedInput(c, &phone, input.MaskedInputOptions{Mask: "(999) 999-9999", Label: "Phone"})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMasonry() {
	titles := []string{"Sea", "Forest", "Desert", "Glacier"}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.Masonry(c, len(titles), input.MasonryOptions{
			Key: func(i int) string { return titles[i] },
		}, func(i int) {
			ui.Text(c, titles[i])
		}).Size(380, 280)
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleQRCode() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.QRCode(c, "https://example.com/mujica", input.QRCodeOptions{Level: input.QRQuartile})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTransfer() {
	chosen := []string{"uika"}
	items := []input.TransferItem{{ID: "uika", Label: "Uika"}, {ID: "mutsumi", Label: "Mutsumi"}, {ID: "nyamu", Label: "Nyamu", Disabled: true}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		input.Transfer(c, &chosen, items, input.TransferOptions{})
	}
	ui.Render(view, 400, 300, 1)
}
