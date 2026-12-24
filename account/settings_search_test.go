package account

import (
	"reflect"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

var settingEntries = []SettingEntry{
	{ID: "sound", Page: "general", Label: "Sound", Description: "Chime on new messages.", Keywords: []string{"audio"}},
	{ID: "track", Page: "privacy", Label: "Usage reports", Description: "Send anonymous usage."},
}

func TestSettingsSearchFindsHighlightsAndReveals(t *testing.T) {
	page, query := ui.NewSignal("privacy"), ui.NewSignal("")
	sound, track, n, edits := ui.NewSignal(false), ui.NewSignal(false), 0, 0
	var chosen SettingEntry
	tt := accountTester(t, 1000, 600, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
			ui.Column().Style(s.Width(300), s.Align(s.Stretch)).Children(func() {
				SettingsSearch(query, settingEntries, SettingsSearchOptions{OnChoose: func(e SettingEntry) {
					chosen = e
					page.Set(e.Page)
				}}).OnChange(func() { edits++ })
			})
			ui.Column().Style(s.Grow(1), s.Align(s.Stretch)).Children(func() { settingsView(page, sound, track, &n) })
		})
	})
	_ = tt.Click("Search settings")
	tt.Type("AUD")
	if _, ok := tt.Find("Sound"); !ok || tt.HasText("Send anonymous usage.") {
		t.Fatalf("keyword search: %q", tt.Texts())
	}
	_ = tt.Click("Search settings")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("ou")
	if !tt.HasText("ou") || !tt.HasText("nd") || !tt.HasText("Usage reports") {
		t.Fatalf("match not split for marking: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if chosen.ID != "sound" || page.Peek() != "general" || edits == 0 {
		t.Fatalf("chose %q page %q", chosen.ID, page.Peek())
	}
	tt.Frame()
	if !tt.Focused("Sound") || query.Peek() != "" {
		t.Fatalf("row not revealed, query %q", query.Peek())
	}
	_ = tt.Click("Search settings")
	tt.Type("zzz")
	if !tt.HasText("No settings match") {
		t.Fatal("no empty result")
	}
	before := edits
	query.Set("usage")
	tt.Frame()
	if tt.HasText("No settings match") || !tt.HasText("Usage reports") || edits != before {
		t.Fatalf("outside set: %q", tt.Texts())
	}
}

func TestSettingsSearchSnapshot(t *testing.T) {
	snapshot(t, "settings_search", 360, 220, func() {
		q := ui.NewSignal("us")
		padded(func() { SettingsSearch(q, settingEntries, SettingsSearchOptions{}) })
	})
}

func TestSettingsSearchHighlightsUnicodeCaseMapping(t *testing.T) {
	var spans []ui.Span
	var marked s.Attr
	tt := accountTester(t, 400, 220, func() {
		spans, marked = settingsSearchSpans("İstanbul", "i", 14), settingsSearchMarked(14)
		SettingsSearch(ui.NewSignal("i"), []SettingEntry{{ID: "language", Page: "general", Label: "İstanbul"}}, SettingsSearchOptions{})
	})
	if len(spans) != 2 || spans[0].Text != "İ" || !reflect.DeepEqual(s.Resolve(spans[0].Style), s.Resolve(marked)) || spans[1].Text != "stanbul" || !tt.HasText("İstanbul") {
		t.Fatal("Unicode case mapping loses match highlighting")
	}
}

func TestSettingsSearchPlainSpansHaveReadableColor(t *testing.T) {
	accountTester(t, 400, 220, func() {
		for _, span := range settingsSearchSpans("Usage reports", "us", 14) {
			got := s.Resolve(span.Style)
			if !reflect.DeepEqual(got, s.Resolve(settingsSearchPlain(14))) && !reflect.DeepEqual(got, s.Resolve(settingsSearchMarked(14))) {
				t.Error("search text does not use the readable Text token")
			}
		}
	})
}

func TestSettingsSearchFollowsEntries(t *testing.T) {
	entry := func(word string) []SettingEntry {
		return []SettingEntry{{ID: "theme", Page: "general", Label: "Appearance", Keywords: []string{word}}}
	}
	entries := ui.NewSignalFunc(entry("theme"), nil)
	tt := accountTester(t, 400, 300, func() { SettingsSearch(ui.NewSignal("theme"), entries, SettingsSearchOptions{}) })
	if _, ok := tt.Find("Appearance"); !ok {
		t.Fatal("initial keyword fails")
	}
	entries.Set(entry("color"))
	tt.Frame()
	if _, ok := tt.Find("Appearance"); ok || !tt.HasText("No settings match") {
		t.Fatalf("search misses the keyword change: %q", tt.Texts())
	}
}

func TestSettingsSearchDisabledAndLimit(t *testing.T) {
	q, chosen := ui.NewSignal("o"), 0
	tt := accountTester(t, 600, 500, func() {
		ui.Column().Disabled(true).Children(func() {
			SettingsSearch(q, settingEntries, SettingsSearchOptions{Limit: 1, OnChoose: func(SettingEntry) { chosen++ }})
		})
	})
	if err := tt.Click("Sound"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Type("edited")
	if q.Peek() != "o" || chosen != 0 || tt.HasText("Send anonymous usage.") {
		t.Fatal("disabled or limited search acts incorrectly")
	}
	accountPanics(t, func() { SettingsSearch(q, settingEntries, SettingsSearchOptions{Limit: -1}) })
}

func settingsSearchPlain(size float32) s.Attr {
	return s.Of(s.FontSize(core.FontSize(size)), s.TextColor(core.Tokens().Text))
}

func settingsSearchMarked(size float32) s.Attr {
	return s.Of(settingsSearchPlain(size), s.FontWeight(700), s.Background(core.Tokens().Selection))
}
