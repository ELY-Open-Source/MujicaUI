package code

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func commandHistorySample() []HistoryEntry {
	at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	return []HistoryEntry{
		{ID: "0", Command: "git status", Time: at},
		{ID: "1", Command: "go test ./...", Time: at.Add(time.Minute), ExitCode: 1},
		{ID: "2", Command: "go build", Time: at.Add(2 * time.Minute)},
	}
}

func commandHistoryTester(t *testing.T, entries []HistoryEntry, query *ui.Signal[string], disabled bool, got *[]string) *ui.Tester {
	t.Helper()
	return open(t, 420, 320, func() {
		CommandHistory(entries, query, func(e HistoryEntry) { *got = append(*got, e.Command) }).Disabled(disabled).Style(s.Grow(1))
	})
}

func TestCommandHistoryNewestFirstAndReplay(t *testing.T) {
	query := ui.NewSignal("")
	var got []string
	tt := commandHistoryTester(t, commandHistorySample(), query, false, &got)
	first, _ := tt.Find("go build")
	last, _ := tt.Find("git status")
	if first.Y >= last.Y {
		t.Fatal("newest command is not on top")
	}
	if !tt.HasText("exit 1") {
		t.Fatal("failed command shows no exit code")
	}
	if err := tt.Click("Run git status again"); err != nil {
		t.Fatal(err)
	}
	tt.ClickAt(ui.Point{X: first.X, Y: first.Y + 2})
	tt.ClickCount(ui.Point{X: first.X, Y: first.Y + 2}, 2)
	if len(got) != 2 || got[0] != "git status" || got[1] != "go build" {
		t.Fatalf("replayed %q", got)
	}
}

func TestCommandHistorySearchAndKeys(t *testing.T) {
	query := ui.NewSignal("")
	var got []string
	tt := commandHistoryTester(t, commandHistorySample(), query, false, &got)
	tt.Key(0, ui.KeyTab)
	tt.Type("go ")
	if tt.HasText("git status") || !tt.HasText("go build") || !tt.HasText("go test ./...") {
		t.Fatalf("filter shows %q", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if len(got) != 1 || got[0] != "go test ./..." {
		t.Fatalf("keyboard replay %q", got)
	}
	query.Set("zzz")
	tt.Frame()
	if !tt.HasText("No matching commands") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestCommandHistoryDisabledAndEmpty(t *testing.T) {
	var got []string
	tt := commandHistoryTester(t, commandHistorySample(), ui.NewSignal(""), true, &got)
	_ = tt.Click("Run git status again")
	if len(got) != 0 {
		t.Fatalf("disabled replayed %q", got)
	}
	tt = commandHistoryTester(t, nil, ui.NewSignal(""), false, &got)
	if !tt.HasText("No commands yet") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestCommandHistoryLargeIsVirtual(t *testing.T) {
	entries := make([]HistoryEntry, 100_000)
	for i := range entries {
		entries[i].ID = fmt.Sprint(i)
		entries[i].Command = fmt.Sprintf("echo %d", i)
	}
	tt := open(t, 420, 320, func() {
		CommandHistory(entries, ui.NewSignal(""), func(HistoryEntry) {})
	})
	rows := 0
	for _, s := range tt.Texts() {
		if strings.HasPrefix(s, "echo ") {
			rows++
		}
	}
	if !tt.HasText("echo 99999") || rows == 0 || rows > 60 {
		t.Fatalf("built %d rows of 100000", rows)
	}
}

func TestCommandHistoryOnChange(t *testing.T) {
	changed := 0
	tt := open(t, 420, 320, func() {
		CommandHistory(commandHistorySample(), ui.NewSignal(""), func(HistoryEntry) {}).OnChange(func() { changed++ })
	})
	tt.Key(0, ui.KeyTab)
	tt.Type("g")
	if changed != 1 {
		t.Fatalf("changed %d", changed)
	}
}

func TestCommandHistorySnapshot(t *testing.T) {
	snapshot(t, "command_history", 420, 240, func() {
		ui.Column().Style(s.Padding(12), s.Height(240)).Children(func() {
			CommandHistory(commandHistorySample(), ui.NewSignal(""), func(HistoryEntry) {}).Style(s.Grow(1))
		})
	})
}
