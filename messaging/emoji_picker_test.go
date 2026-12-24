package messaging

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func emojiRecent(v ...string) *ui.Signal[[]string] {
	return ui.NewSignalFunc(v, slices.Equal[[]string])
}

func TestEmojiPickerPickSearchToneRecent(t *testing.T) {
	recent, tone := emojiRecent(), ui.NewSignal(0)
	var picked []string
	changes := 0
	tt := mediaOpen(t, 400, 500, func() {
		EmojiPicker(func(v string) { picked = append(picked, v) }, EmojiPickerOptions{Recent: recent, Tone: tone}).
			OnChange(func() { changes++ })
	})
	if err := tt.Click("People"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Skin tone 3"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("thumbs up"); err != nil {
		t.Fatal(err)
	}
	if len(picked) != 1 || picked[0] != "👍\U0001F3FD" || tone.Peek() != 3 || changes != 2 {
		t.Fatalf("picked %q tone %d changes %d", picked, tone.Peek(), changes)
	}
	if err := tt.Click("Search emoji"); err != nil {
		t.Fatal(err)
	}
	tt.Type("wine")
	if err := tt.Click("wine glass"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(recent.Peek(), []string{"🍷", "👍\U0001F3FD"}) {
		t.Fatalf("recent %q", recent.Peek())
	}
	if err := tt.Click("Search emoji"); err != nil {
		t.Fatal(err)
	}
	tt.Type("zzzz")
	if !tt.HasText("No emoji found") {
		t.Fatal("no empty search state")
	}
}

func TestEmojiPickerFollowsOutside(t *testing.T) {
	recent, tone := emojiRecent(), ui.NewSignal(0)
	tt := mediaOpen(t, 400, 500, func() { EmojiPicker(func(string) {}, EmojiPickerOptions{Recent: recent, Tone: tone}) })
	tone.Set(2)
	recent.Set([]string{"🦇"})
	tt.Frame()
	if _, ok := tt.Find("Recent"); !ok {
		t.Fatal("history set outside shows no Recent tab")
	}
	if err := tt.Click("People"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("👍\U0001F3FC") {
		t.Fatalf("tone set outside not shown: %q", tt.Texts())
	}
}

func TestEmojiPickerKeyboardAndDisabled(t *testing.T) {
	var got string
	pick := func(v string) { got = v }
	tt := mediaOpen(t, 400, 500, func() { EmojiPicker(pick, EmojiPickerOptions{}) })
	if err := tt.Click("grinning face"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if got != "😄" {
		t.Fatalf("Right, Enter picked %q", got)
	}
	got = ""
	off := mediaOpen(t, 400, 500, func() { EmojiPicker(pick, EmojiPickerOptions{}).Disabled(true) })
	_ = off.Click("grinning face")
	if got != "" {
		t.Fatal("disabled picker picked")
	}
	mediaPanics(t, "mujica: EmojiPicker Tone outside 0..5", func() { EmojiPicker(pick, EmojiPickerOptions{Tone: ui.NewSignal(9)}) })
}

func TestEmojiPickerSnapshot(t *testing.T) {
	recent, tone := emojiRecent("🌹", "🍷"), ui.NewSignal(0)
	snapshot(t, "emoji_picker", 360, 400, func() {
		ui.Column().Style(s.Padding(20)).Children(func() { EmojiPicker(func(string) {}, EmojiPickerOptions{Recent: recent, Tone: tone}) })
	})
}

func TestEmojiPickerKeepsCategoryAfterFirstPick(t *testing.T) {
	recent := emojiRecent()
	tt := mediaOpen(t, 400, 400, func() { EmojiPicker(func(string) {}, EmojiPickerOptions{Recent: recent}) })
	if err := tt.Click("People"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("thumbs up"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("waving hand"); !ok {
		t.Fatal("first pick changed the category")
	}
	if err := tt.Click("Recent"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("👍"); !ok {
		t.Fatal("recent pick missing")
	}
}

func TestEmojiPickerChineseSearch(t *testing.T) {
	picked := ""
	tt := snaptest.Open(t, 400, 400, core.Settings{Locale: core.ZhCN}, ui.TesterOptions{}, func() {
		EmojiPicker(func(v string) { picked = v }, EmojiPickerOptions{})
	})
	if err := tt.Click("搜索表情"); err != nil {
		t.Fatal(err)
	}
	tt.Type("小提琴")
	if err := tt.Click("小提琴"); err != nil {
		t.Fatal(err)
	}
	if picked != "🎻" {
		t.Fatal("localized search did not choose violin")
	}
}

func TestEmojiPickerInitialHistory(t *testing.T) {
	recent := emojiRecent("🌹", "🍷")
	tt := mediaOpen(t, 400, 400, func() { EmojiPicker(func(string) {}, EmojiPickerOptions{Recent: recent}) })
	if got := mediaTextCount(tt, "🌹"); got != 2 {
		t.Fatalf("initial history rose occurrences=%d, want 2", got)
	}
}
