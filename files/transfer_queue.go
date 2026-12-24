package files

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/code"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TransferStatus is where a transfer is.
type TransferStatus int

const (
	TransferQueued TransferStatus = iota
	TransferActive
	TransferPaused
	TransferFailed
	TransferDone
)

// QueuedTransfer is one upload or download the caller runs.
type QueuedTransfer struct {
	ID, Name    string
	Upload      bool
	Status      TransferStatus
	Done, Total int64
	// Error explains a failure.
	Error string
}

// TransferAction is what the user asked of a transfer.
type TransferAction int

const (
	TransferNone TransferAction = iota
	TransferPause
	TransferResume
	TransferRetry
	TransferRemove
)

// TransferQueueOptions configure a TransferQueue.
type TransferQueueOptions struct {
	// OnAction gets what the user asked of the transfer id.
	OnAction func(a TransferAction, id string)
}

// transferMap is the queue by ID, in order.
type transferMap struct {
	ids            []string
	byID           map[string]QueuedTransfer
	active, failed int
}

func transferIndex(items []QueuedTransfer) transferMap {
	m := transferMap{byID: make(map[string]QueuedTransfer, len(items))}
	for _, t := range items {
		if _, twin := m.byID[t.ID]; t.ID == "" || twin {
			panic("mujica: Transfer needs a unique ID")
		}
		m.byID[t.ID] = t
		m.ids = append(m.ids, t.ID)
		if t.Status < TransferQueued || t.Status > TransferDone || t.Done < 0 || t.Total < 0 || t.Total > 0 && t.Done > t.Total {
			panic("mujica: Transfer " + t.ID + " has an invalid status or size")
		}
		switch t.Status {
		case TransferActive, TransferQueued:
			m.active++
		case TransferFailed:
			m.failed++
		}
	}
	return m
}

// TransferQueue virtualizes uploads, downloads and their available actions.
func TransferQueue[V ui.ListValue[QueuedTransfer]](items V, opts TransferQueueOptions) ui.Element {
	read := core.List[QueuedTransfer](items)
	if read == nil {
		panic("mujica: TransferQueue requires non-nil items")
	}
	all := ui.NewMemoFunc(func() transferMap { return transferIndex(read()) }, nil)
	ui.Effect(func() { all.Get() })
	d := core.Density()
	summary, empty := core.Msg("transfer_queue.summary"), core.Msg("transfer_queue.empty")
	act := func(a TransferAction, id string) {
		slog.Debug("mujica: transfer_queue action", "action", a, "id", id)
		if opts.OnAction != nil {
			opts.OnAction(a, id)
		}
	}
	root := code.CodePanel()
	return root.Children(func() {
		code.CodeHeader(func() {
			ui.Text(func() string { return fmt.Sprintf(summary, all.Get().active, all.Get().failed) }).Role(ui.RoleStatus)
		})
		ui.Show(func() bool { return len(all.Get().ids) == 0 }, func() {
			code.CodeCaption(empty).Style(s.Padding(d.Unit() * 4))
		}, func() {
			ui.List(func() []string { return all.Get().ids }, func(id string) string { return id }, func(id string, _ ui.ListRow) {
				last := all.Peek().byID[id]
				transferRow(func() QueuedTransfer {
					// A row on its way out keeps what it showed.
					if t, ok := all.Get().byID[id]; ok {
						last = t
					}
					return last
				}, func(a TransferAction) { act(a, id) })
			}).RowLabel(func(id string) string { return all.Get().byID[id].Name }).Style(s.Grow(1), s.MinHeight(d.ControlHeight()*3))
		})
	})
}

// transferRow builds one transfer with its actions.
func transferRow(t func() QueuedTransfer, act func(TransferAction)) {
	k, d := core.Tokens(), core.Density()
	u := d.Unit()
	frac := func() float32 {
		v := t()
		switch {
		case v.Status == TransferDone:
			return 1
		case v.Total > 0:
			return float32(v.Done) / float32(v.Total)
		}
		return 0
	}
	ui.Row().Style(s.MinHeight(d.ControlHeight()+2*u), s.Padding(u, u*3), s.Gap(u*3), s.Align(s.Center)).Children(func() {
		name := func() string { return t().Name }
		FileIcon(name, FileIconOptions{})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(u)).Children(func() {
			ui.Row().Style(s.Gap(u), s.Align(s.Center)).Children(func() {
				ui.DynamicOn(func() bool { return t().Upload }, func(upload bool) {
					dir, key := "arrow-down", "transfer_queue.download"
					if upload {
						dir, key = "arrow-up", "transfer_queue.upload"
					}
					ui.Icon(icons.Must(dir)).Style(s.Size(14, 14), s.NoShrink(true), s.TextColor(k.TextMuted)).Label(core.Msg(key)).Role(ui.RoleImage)
				})
				ui.Text(name).Style(s.SingleLine(true), s.MinWidth(0))
			})
			bar := ui.Box().Style(s.Height(4), s.NoShrink(true)).Role(ui.RoleNone)
			bar.Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, k.Border, 2)
				part, fill := ui.Untrack(frac), k.AccentText
				if ui.Untrack(t).Status == TransferFailed {
					fill = k.Danger
				}
				if part > 0 {
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.W*part, r.H), H: r.H}, fill, 2)
				}
			})
			ui.Effect(func() {
				frac()
				t()
				bar.Repaint()
			})
			transferStatusText(t, frac)
		})
		first := func() TransferAction {
			switch t().Status {
			case TransferActive, TransferQueued:
				return TransferPause
			case TransferPaused:
				return TransferResume
			case TransferFailed:
				return TransferRetry
			}
			return TransferNone
		}
		ui.Show(func() bool { return first() != TransferNone }, func() { transferButton(first, name, act) })
		transferButton(func() TransferAction { return TransferRemove }, name, act)
	})
}

func transferButton(a func() TransferAction, name func() string, act func(TransferAction)) {
	core.IconAction(func() *ui.SVG {
		icon, _ := transferActionIcon(a())
		return icon
	}, func() string {
		_, key := transferActionIcon(a())
		return fmt.Sprintf(core.Msg(key), name())
	}, func() { act(a()) })
}

func transferStatusText(t func() QueuedTransfer, frac func() float32) {
	k := core.Tokens()
	queued, paused := core.Msg("transfer_queue.queued"), core.Msg("transfer_queue.paused")
	failed, done := core.Msg("transfer_queue.failed"), core.Msg("transfer_queue.done")
	ui.Text(func() string {
		v := t()
		switch v.Status {
		case TransferQueued:
			return queued
		case TransferActive:
			return fmt.Sprintf("%.0f%% · %s / %s", frac()*100, code.ProcessListBytes(uint64(v.Done)), code.ProcessListBytes(uint64(v.Total)))
		case TransferPaused:
			return fmt.Sprintf(paused, frac()*100)
		case TransferFailed:
			return fmt.Sprintf(failed, v.Error)
		}
		return done
	}).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.SingleLine(true), s.Dynamic(func() s.Attr {
		switch t().Status {
		case TransferFailed:
			return s.TextColor(k.Danger)
		case TransferDone:
			return s.TextColor(k.Success)
		}
		return s.TextColor(k.TextMuted)
	}))
}

var transferPauseIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M9 5v14M15 5v14"/></svg>`))
var transferPlayIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round"><path d="M8 5l11 7-11 7z"/></svg>`))

func transferActionIcon(a TransferAction) (*ui.SVG, string) {
	switch a {
	case TransferPause:
		return transferPauseIcon, "transfer_queue.pause"
	case TransferResume:
		return transferPlayIcon, "transfer_queue.resume"
	case TransferRetry:
		return icons.Must("refresh-cw"), "transfer_queue.retry"
	}
	return icons.Must("x"), "transfer_queue.remove"
}
