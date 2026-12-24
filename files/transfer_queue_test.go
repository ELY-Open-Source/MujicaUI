package files

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func transferSample() []QueuedTransfer {
	return []QueuedTransfer{
		{ID: "a", Name: "ledger.zip", Upload: true, Status: TransferActive, Done: 30 << 20, Total: 120 << 20},
		{ID: "b", Name: "crest.png", Status: TransferPaused, Done: 1 << 20, Total: 4 << 20},
		{ID: "c", Name: "deed.pdf", Upload: true, Status: TransferFailed, Done: 0, Total: 2 << 20, Error: "network lost"},
		{ID: "d", Name: "hymn.mp3", Status: TransferDone, Done: 5 << 20, Total: 5 << 20},
	}
}

type transferProbe struct {
	items    []QueuedTransfer
	disabled bool
	got      []string
}

func (p *transferProbe) view() {
	TransferQueue(p.items, TransferQueueOptions{OnAction: func(a TransferAction, id string) {
		p.got = append(p.got, fmt.Sprintf("%d:%s", a, id))
	}}).Style(s.Height(380)).Disabled(p.disabled)
}

func TestTransferQueueActions(t *testing.T) {
	p := &transferProbe{items: transferSample()}
	tt := show(t, 560, 400, p.view)
	for _, s := range []string{"1 in progress, 1 failed", "25% · 30.0 MB / 120.0 MB", "Paused at 25%", "Failed: network lost", "Done"} {
		if !tt.HasText(s) {
			t.Fatalf("missing %q in %q", s, tt.Texts())
		}
	}
	for _, name := range []string{"Pause ledger.zip", "Resume crest.png", "Retry deed.pdf", "Remove hymn.mp3"} {
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
	}
	want := "1:a 2:b 3:c 4:d"
	if strings.Join(p.got, " ") != want {
		t.Fatalf("actions %v, want %s", p.got, want)
	}
	if tt.HasText("Pause hymn.mp3") || tt.HasText("Retry ledger.zip") {
		t.Fatal("actions shown for the wrong status")
	}
}

func TestTransferQueueKeyboardAndDisabled(t *testing.T) {
	p := &transferProbe{items: transferSample()}
	tt := show(t, 560, 400, p.view)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if len(p.got) != 1 {
		t.Fatalf("keyboard actions %v", p.got)
	}
	p = &transferProbe{items: transferSample(), disabled: true}
	tt = show(t, 560, 400, p.view)
	_ = tt.Click("Pause ledger.zip")
	if len(p.got) != 0 {
		t.Fatal("disabled queue acted")
	}
}

func TestTransferQueueEmptyAndInvalid(t *testing.T) {
	tt := show(t, 560, 400, (&transferProbe{}).view)
	if !tt.HasText("No transfers") {
		t.Fatalf("texts %q", tt.Texts())
	}
	defer func() {
		if recover() == nil {
			t.Fatal("Done above Total did not panic")
		}
	}()
	ui.NewTester(func() { core.Use(nil, (&transferProbe{items: []QueuedTransfer{{ID: "x", Done: 9, Total: 1}}}).view) }, 560, 400)
}

func TestTransferQueueSnapshot(t *testing.T) {
	snapshot(t, "transfer_queue", 520, 330, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			TransferQueue(transferSample(), TransferQueueOptions{}).Style(s.Height(306))
		})
	})
}

func TestTransferQueueLargeAndRevision(t *testing.T) {
	items := make([]QueuedTransfer, 100000)
	for i := range items {
		items[i] = QueuedTransfer{ID: fmt.Sprint(i), Name: fmt.Sprintf("f-%d.txt", i), Status: TransferActive, Total: 100}
	}
	list := ui.NewSignalFunc(items, nil)
	tt := show(t, 500, 250, func() { TransferQueue(list, TransferQueueOptions{}).Style(s.Height(220)) })
	n := 0
	for _, text := range tt.Texts() {
		if strings.HasPrefix(text, "f-") {
			n++
		}
	}
	if n == 0 || n > 60 {
		t.Fatalf("built %d transfers", n)
	}
	next := slices.Clone(items)
	next[0].Status = TransferFailed
	list.Set(next)
	tt.Frame()
	if !tt.HasText("99999 in progress, 1 failed") || !tt.HasText("Failed: ") {
		t.Fatalf("revised texts %q", tt.Texts())
	}
}
