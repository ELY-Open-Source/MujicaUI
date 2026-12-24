package messaging

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ReceiptState tracks delivery; its zero value means sent.
type ReceiptState int

const (
	ReceiptSent ReceiptState = iota
	ReceiptDelivered
	ReceiptRead
)

// ReadReceiptOptions configure a ReadReceipt.
type ReadReceiptOptions struct {
	// Readers follows and supplies avatars for the read state; nil is none.
	Readers func() []display.AvatarItem
	// Max follows: avatars shown before "+N"; nil or zero means 3.
	Max func() int
}

// receiptReader is one shown avatar and whether it leads the stack.
type receiptReader struct {
	display.AvatarItem
	first bool
}

// ReadReceipt displays delivery marks, text and reader avatars.
func ReadReceipt(state func() ReceiptState, opts ReadReceiptOptions) ui.Element {
	if state == nil {
		panic("mujica: ReadReceipt requires non-nil state")
	}
	k := core.Tokens()
	u := core.Density().Unit()
	words := [3]string{core.Msg("read_receipt.sent"), core.Msg("read_receipt.delivered"), core.Msg("read_receipt.read")}
	readBy := core.Msg("read_receipt.readBy")
	limit := ui.NewMemo(func() int {
		n := 0
		if opts.Max != nil {
			n = opts.Max()
		}
		if st := state(); st < ReceiptSent || st > ReceiptRead || n < 0 {
			panic(fmt.Sprintf("mujica: bad ReadReceipt state %d or Max %d", st, n))
		}
		if n == 0 {
			return 3
		}
		return n
	})
	at := ui.NewMemo(func() ReceiptState {
		limit.Get()
		return state()
	})
	readers := ui.NewMemoFunc(func() []display.AvatarItem {
		if at.Get() != ReceiptRead || opts.Readers == nil {
			return nil
		}
		all := opts.Readers()
		core.Unique(all, func(r display.AvatarItem) string { return r.ID }, "mujica: ReadReceipt")
		return all
	}, nil)
	word := func() string { return words[at.Get()] }
	label := func() string {
		all := readers.Get()
		if len(all) == 0 {
			return word()
		}
		names := make([]string, len(all))
		for i, r := range all {
			names[i] = r.Name
		}
		return fmt.Sprintf(readBy, strings.Join(names, ", "))
	}
	read := func() bool { return at.Get() == ReceiptRead }
	ink := s.When(read, s.TextColor(k.AccentText))
	row := ui.Row().Style(s.Gap(u*1.5), s.Align(s.Center), s.NoShrink(true)).Role(ui.RoleStatus).Label(label).Tooltip(label)
	return row.Children(func() {
		marks := ui.Box().Style(s.Size(18, 12), s.NoShrink(true))
		marks.Draw(func(p *ui.Painter, r ui.Rect) {
			col := k.TextMuted
			if at.Peek() == ReceiptRead {
				col = k.AccentText
			}
			receiptChecks(p, r, at.Peek() != ReceiptSent, col)
		})
		ui.Effect(func() {
			at.Get()
			marks.Repaint()
		})
		small := s.FontSize(core.FontSize(theme.CaptionSize))
		ui.Text(word).Style(small, s.TextColor(k.TextMuted), ink, s.SingleLine(true))
		ui.Show(func() bool { return len(readers.Get()) > 0 }, func() {
			ui.Row().Children(func() {
				ui.For(func() []receiptReader {
					all := readers.Get()
					var out []receiptReader
					for i, r := range all[:min(limit.Get(), len(all))] {
						out = append(out, receiptReader{r, i == 0})
					}
					return out
				}, func(r receiptReader) string { return r.ID }, func(r receiptReader) {
					cell := ui.Box().Style(s.Padding(1), s.Radius(9), s.Background(k.Background))
					if !r.first {
						cell.Style(s.MarginLeft(-5))
					}
					cell.Children(func() {
						display.Avatar(r.Name, display.AvatarOptions{Image: func() *ui.Bitmap { return r.Image }, Size: 16})
					})
				})
			})
			ui.Show(func() bool { return len(readers.Get()) > limit.Get() }, func() {
				ui.Text(func() string { return fmt.Sprintf("+%d", len(readers.Get())-limit.Get()) }).Style(small, s.TextColor(k.TextMuted))
			})
		})
	})
}

// receiptChecks draws one check, or two overlapping checks.
func receiptChecks(p *ui.Painter, r ui.Rect, double bool, col s.Color) {
	check := func(x float32) {
		var path ui.Path
		path.MoveTo(presenceSnap(p, x), presenceSnap(p, r.Y+r.H*0.55))
		path.LineTo(presenceSnap(p, x+r.H*0.35), presenceSnap(p, r.Y+r.H*0.9))
		path.LineTo(presenceSnap(p, x+r.H*0.95), presenceSnap(p, r.Y+r.H*0.15))
		p.StrokePath(&path, 1.6, col)
	}
	check(r.X)
	if double {
		check(r.X + r.H*0.5)
	}
}
