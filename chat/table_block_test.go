package chat

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"testing"
)

var (
	tableBlockHeader = []string{"Guest", "Title", "Seat"}
	tableBlockRows   = [][]string{{"Marie", "Queen", "1"}, {"Louis", "King", "2"}, {"Axel", "Count\tof Fersen", "14"}}
)

func TestTableBlockCopiesTSVAndScrolls(t *testing.T) {
	copies := 0
	var block ui.Element
	tt := open(t, 400, 300, func() {
		ui.Column().Style(s.Width(160)).Children(func() {
			block = TableBlock(tableBlockHeader, tableBlockRows, TableBlockOptions{Align: []s.Alignment{s.Start, s.Start, s.End}, OnCopy: func() { copies++ }})
		})
	})
	tt.Frame()
	if w := block.Bounds().W; w > 160 {
		t.Fatalf("table widened its message to %v", w)
	}
	if err := tt.Click("Copy as TSV"); err != nil {
		t.Fatal(err)
	}
	want := "Guest\tTitle\tSeat\nMarie\tQueen\t1\nLouis\tKing\t2\nAxel\tCount of Fersen\t14\n"
	if tt.Clipboard() != want || copies != 1 {
		t.Fatalf("copies %d clipboard %q", copies, tt.Clipboard())
	}
}

func TestTableBlockBadRows(t *testing.T) {
	mustPanic(t, "mujica: TableBlock row width differs from the header", func() {
		render(func() { TableBlock([]string{"a", "b"}, [][]string{{"1"}}, TableBlockOptions{}) })
	})
}

func TestTableBlockSnapshot(t *testing.T) {
	snapshot(t, "table_block", 400, 220, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			TableBlock(tableBlockHeader, tableBlockRows, TableBlockOptions{Align: []s.Alignment{s.Start, s.Start, s.End}})
		})
	})
}
