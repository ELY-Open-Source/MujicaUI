package finance

import (
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func TestNewsFeedReadSourceSymbolsAndKeyboard(t *testing.T) {
	read := ui.NewSignalFunc(map[string]bool{}, nil)
	opened, symbol, changes := "", "", 0
	rows := []NewsItem{{ID: "a", Title: "Alpha", Source: "Wire", Time: mktNow, Symbols: []string{"AAPL"}}, {ID: "b", Title: "Beta", Source: "Wire", Time: mktNow}}
	tt := chatTester(t, 640, 420, func() {
		NewsFeed(read, rows, NewsFeedOptions{Today: core.DateOf(mktNow), OnOpen: func(id string) { opened = id }, OnSymbol: func(c string) { symbol = c }}).
			Style(s.Height(s.Length(380))).OnChange(func() { changes++ })
	})
	if !tt.HasText("2 unread") {
		t.Fatalf("count %q", tt.Texts())
	}
	_ = tt.Click("AAPL")
	if symbol != "AAPL" || read.Peek()["a"] {
		t.Fatalf("symbol %q read %v", symbol, read.Peek())
	}
	r, ok := tt.Find("Alpha") // the list row; its inner clickable row takes the press
	if !ok {
		t.Fatal("no Alpha row")
	}
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if !read.Peek()["a"] || opened != "a" || changes != 1 {
		t.Fatalf("read %v opened %q changes %d", read.Peek(), opened, changes)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if !read.Peek()["b"] {
		t.Fatal("keyboard read missing")
	}
	tt.Frame()
	if !tt.HasText("0 unread") {
		t.Fatalf("count %q", tt.Texts())
	}
	read.Set(map[string]bool{"a": true})
	tt.Frame()
	if !tt.HasText("1 unread") || changes != 2 {
		t.Fatalf("set from outside: %d %q", changes, tt.Texts())
	}
	if err := tt.Click("Mark all read"); err != nil {
		t.Fatal(err)
	}
	if !read.Peek()["b"] || changes != 3 {
		t.Fatalf("mark all: %v %d", read.Peek(), changes)
	}
}

func TestNewsFeedSnapshot(t *testing.T) {
	read := ui.NewSignalFunc(map[string]bool{}, nil)
	snapshot(t, "news_feed", 560, 360, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			NewsFeed(read, []NewsItem{{ID: "1", Title: "Apple unveils new chips", Source: "Reuters", Time: mktNow, Symbols: []string{"AAPL"}},
				{ID: "2", Title: "Oil falls as supply grows", Source: "Bloomberg", Time: mktNow.Add(-26 * 3600e9), Symbols: []string{"XOM", "CVX"}}},
				NewsFeedOptions{Today: core.DateOf(mktNow)}).Style(s.Height(s.Length(300)))
		})
	})
}

func TestNewsFeedAncestorDisabledAndLarge(t *testing.T) {
	read := ui.NewSignalFunc(map[string]bool{}, nil)
	disabled := ui.NewSignal(false)
	opened := ""
	items := []NewsItem{{ID: "a", Title: "Alpha", Source: "Wire", Time: mktNow}, {ID: "b", Title: "Beta", Source: "Wire", Time: mktNow}}
	tt := chatTester(t, 640, 400, func() {
		ui.Column().Style(s.Height(s.Length(360))).Disabled(disabled.Get).Children(func() {
			NewsFeed(read, items, NewsFeedOptions{Today: core.DateOf(mktNow), OnOpen: func(id string) { opened = id }})
		})
	})
	_ = tt.Click("Alpha")
	disabled.Set(true)
	tt.Frame()
	opened = ""
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if read.Peek()["b"] || opened != "" {
		t.Fatal("ancestor-disabled feed changed reads")
	}
	news := make([]NewsItem, 100_000)
	for i := range news {
		id := strconv.Itoa(i)
		news[i] = NewsItem{ID: id, Title: "Headline " + id, Time: mktNow}
	}
	large := chatTester(t, 960, 400, func() {
		NewsFeed(ui.NewSignalFunc(map[string]bool{}, nil), news, NewsFeedOptions{}).Style(s.Height(s.Length(350)))
	})
	large.Frame()
	if n := len(large.Texts()); n > 300 {
		t.Fatalf("built %d texts", n)
	}
}

func TestNewsFeedMarkAllKeepsFocus(t *testing.T) {
	const markAll = "Mark all read"
	read := ui.NewSignalFunc(map[string]bool{}, nil)
	opened, changes := "", 0
	rows := []NewsItem{{ID: "a", Title: "Alpha", Source: "Wire", Time: mktNow}}
	tt := chatTester(t, 640, 420, func() {
		NewsFeed(read, rows, NewsFeedOptions{Today: core.DateOf(mktNow), OnOpen: func(id string) { opened = id }}).
			Style(s.Height(s.Length(380))).OnChange(func() { changes++ })
	})
	tt.Key(0, ui.KeyTab)
	tt.KeyPress(0, ui.KeyEnter)
	tt.KeyRepeat(0, ui.KeyEnter)
	tt.KeyRelease(0, ui.KeyEnter)
	if !tt.Focused(markAll) || changes != 1 || opened != "" {
		t.Fatalf("Mark all read dropped the focus: changes %d opened %q", changes, opened)
	}
	if info, ok := tt.AccessNamed(markAll); !ok || !info.Disabled {
		t.Fatalf("%s does not read as off: %+v", markAll, info)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if opened != "a" {
		t.Fatalf("Tab did not go on to the list: opened %q", opened)
	}
}
