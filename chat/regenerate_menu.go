package chat

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
)

// RegenerateKind is what a RegenerateMenu choice asks for.
type RegenerateKind int

const (
	// RegenerateAgain retries with the same model.
	RegenerateAgain RegenerateKind = iota
	// RegenerateModel retries with Choice.Model.
	RegenerateModel
	// RegenerateVariant retries asking for Choice.Variant, such as longer or shorter.
	RegenerateVariant
)

// RegenerateChoice is the retry the user picked.
type RegenerateChoice struct {
	Kind    RegenerateKind
	Model   string
	Variant string
}

// RegenerateMenuOptions configure a RegenerateMenu.
type RegenerateMenuOptions struct {
	// Models lists models to retry with; Current is left out.
	Models  []string
	Current string
	// Variants replaces the built-in Longer, Shorter, Simpler and More detailed.
	Variants []string
}

// RegenerateMenu offers retry, another model, and rewrite variants.
func RegenerateMenu(onChoose func(choice RegenerateChoice), opts RegenerateMenuOptions) ui.Element {
	if onChoose == nil {
		panic("mujica: RegenerateMenu requires non-nil onChoose")
	}
	variants := opts.Variants
	if variants == nil {
		for _, key := range []string{"regenerate_menu.longer", "regenerate_menu.shorter", "regenerate_menu.simpler", "regenerate_menu.detailed"} {
			variants = append(variants, core.Msg(key))
		}
	}
	pick := func(ch RegenerateChoice) {
		slog.Debug("mujica: regenerate_menu choose", "kind", ch.Kind, "model", ch.Model, "variant", ch.Variant)
		onChoose(ch)
	}
	return overlay.DropdownMenu(core.Msg("regenerate_menu.regenerate"), overlay.DropdownMenuOptions{Icon: icons.Must("refresh-cw")}, func(m *overlay.PopupMenu) {
		m.Item(core.Msg("regenerate_menu.again"), overlay.PopupMenuItemOptions{}, func() { pick(RegenerateChoice{Kind: RegenerateAgain}) })
		others := 0
		for _, model := range opts.Models {
			if model != opts.Current {
				others++
			}
		}
		m.Submenu(core.Msg("regenerate_menu.model"), overlay.PopupMenuItemOptions{Disabled: func() bool { return others == 0 }}, func(m *overlay.PopupMenu) {
			for _, model := range opts.Models {
				if model != opts.Current {
					m.Item(model, overlay.PopupMenuItemOptions{}, func() { pick(RegenerateChoice{Kind: RegenerateModel, Model: model}) })
				}
			}
		})
		m.Separator()
		m.Group(core.Msg("regenerate_menu.variants"), func() {
			for _, variant := range variants {
				m.Item(variant, overlay.PopupMenuItemOptions{}, func() { pick(RegenerateChoice{Kind: RegenerateVariant, Variant: variant}) })
			}
		})
	}).Style(s.AlignSelf(s.Start))
}
