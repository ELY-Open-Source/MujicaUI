package chat

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// PastedImage contains a caller-decoded clipboard or dropped image.
type PastedImage struct {
	// ID is the image's stable identity; required.
	ID     string
	Source ui.ImageSource
	// Name describes it for assistive technology and the remove button.
	Name string
}

// pasteImageSize is the thumbnail's edge in DIPs.
const pasteImageSize float32 = 72

// PasteImagePreview displays removable image thumbnails; onRemove takes the ID to remove.
func PasteImagePreview[V ui.ListValue[PastedImage]](images V, onRemove func(id string)) ui.Element {
	if core.IsNil(images) {
		panic("mujica: PasteImagePreview requires non-nil images")
	}
	if onRemove == nil {
		panic("mujica: PasteImagePreview requires non-nil onRemove")
	}
	read := core.List[PastedImage](images)
	key := func(im PastedImage) string { return im.ID }
	shown := func() []PastedImage {
		all := read()
		for _, im := range all {
			if im.ID == "" || im.Source == nil {
				panic("mujica: PastedImage needs ID and Source")
			}
		}
		core.Unique(all, key, "mujica: PasteImagePreview")
		return all
	}
	u := core.Density().Unit()
	k := core.Tokens()
	root := ui.Row().Style(s.Gap(u*2), s.Wrap(true)).Role(ui.RoleList).Label(core.Msg("paste_image_preview.label"))
	return root.Children(func() {
		ui.For(shown, key, func(im PastedImage) {
			ui.Box().Style(s.Size(pasteImageSize)).Role(ui.RoleListItem).Children(func() {
				pic := ui.Image(func() ui.ImageSource { return im.Source }).Fit(ui.Cover).Label(im.Name)
				pic.Style(s.Size(pasteImageSize), s.Radius(theme.ControlRadius))
				pic.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Border(r, k.Border, theme.BorderWidth, theme.ControlRadius) })
				x := core.IconAction(icons.Must("x"), fmt.Sprintf(core.Msg("paste_image_preview.remove"), im.Name), func() {
					slog.Debug("mujica: paste_image_preview remove", "id", im.ID)
					onRemove(im.ID)
				})
				x.Style(s.Position(s.Absolute), s.Top(-u*3), s.Right(-u*3), s.Radius(theme.MinHitSize/2))
				// A 20 DIP disc inside the 28 DIP hit area.
				x.Draw(func(p *ui.Painter, r ui.Rect) {
					d := ui.Rect{X: r.X + 4, Y: r.Y + 4, W: r.W - 8, H: r.H - 8}
					p.Fill(d, k.Surface, d.W/2)
					p.Border(d, k.ControlBorder, theme.BorderWidth, d.W/2)
				})
			})
		})
	})
}
