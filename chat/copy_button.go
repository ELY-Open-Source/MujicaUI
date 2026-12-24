package chat

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
)

// codeBlockCopiedFor is how long the copy button shows its check.
const codeBlockCopiedFor = 2 * time.Second

// chatCopyButton runs write on a press and shows a check for a while.
func chatCopyButton(label func() string, write func()) ui.Element {
	c := ui.Current()
	copied := ui.NewSignal(false)
	var stop func()
	ui.OnCleanup(func() {
		if stop != nil {
			stop()
		}
	})
	icon := func() *ui.SVG {
		if copied.Get() {
			return icons.Must("check")
		}
		return icons.Must("copy")
	}
	name := func() string {
		if copied.Get() {
			return core.Msg("code_block.copied")
		}
		return label()
	}
	return core.IconAction(icon, name, func() {
		write()
		copied.Set(true)
		if stop != nil {
			stop()
		}
		stop = c.After(codeBlockCopiedFor, func() { copied.Set(false) })
		c.Announce(core.Msg("code_block.copied"))
	})
}
