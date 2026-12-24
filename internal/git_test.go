package internal

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/internal/reports"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestAnsiPaletteReadable(t *testing.T) {
	for i := range 16 {
		col, ok := AnsiResolve(AnsiColor{Kind: AnsiIndexed, Index: uint8(i)})
		if !ok {
			t.Fatalf("index %d unresolved", i)
		}
		light, dark, ok := col.Pair()
		if !ok {
			t.Fatalf("index %d does not follow the theme", i)
		}
		for _, tc := range []struct {
			k   theme.Tokens
			col s.Color
		}{{theme.Light(), light}, {theme.Dark(), dark}} {
			if r := theme.Contrast(tc.col, tc.k.Surface); r < 4.5 {
				t.Errorf("dark=%v color %d contrast %.2f", tc.k.Dark, i, r)
			}
		}
	}
	if c, _ := AnsiResolve(AnsiColor{Kind: AnsiIndexed, Index: 196}); c.R != 255 || c.G != 0 || c.B != 0 {
		t.Errorf("cube 196 = %v", c)
	}
	if c, _ := AnsiResolve(AnsiColor{Kind: AnsiIndexed, Index: 244}); c.R != 128 {
		t.Errorf("gray 244 = %v", c)
	}
	if _, ok := AnsiResolve(AnsiColor{}); ok {
		t.Error("default color resolved")
	}
}

// picture draws spans as a paragraph.
func picture(t *testing.T, spans []ui.Span) []byte {
	t.Helper()
	tt := ui.NewTester(func() { ui.Spans(spans) }, 200, 40)
	defer tt.Close()
	if err := reports.Of(tt); err != nil {
		t.Error(err)
	}
	return tt.Image().Pix
}

func TestCodeSpansColorKeywords(t *testing.T) {
	k := theme.Light()
	spans, _ := CodeSpans(k, "go", "func main() // hi", false)
	if spans[0].Text != "func" || spans[len(spans)-1].Text != "// hi" {
		t.Fatalf("spans %+v", spans)
	}
	keyword := []ui.Span{{Text: "func", Style: s.Of(s.TextColor(k.AccentText), s.FontWeight(600))}}
	comment := []ui.Span{{Text: "// hi", Style: s.Of(s.TextColor(k.TextMuted), s.Italic(true))}}
	if !bytes.Equal(picture(t, spans[:1]), picture(t, keyword)) {
		t.Error("the keyword is not AccentText at weight 600")
	}
	if !bytes.Equal(picture(t, spans[len(spans)-1:]), picture(t, comment)) {
		t.Error("the comment is not TextMuted in italics")
	}
	for name, other := range map[string]s.Attr{
		"color": s.Of(s.TextColor(k.Text), s.FontWeight(600)), "weight": s.TextColor(k.AccentText),
	} {
		if bytes.Equal(picture(t, spans[:1]), picture(t, []ui.Span{{Text: "func", Style: other}})) {
			t.Errorf("the picture does not tell another %s", name)
		}
	}
	if bytes.Equal(picture(t, spans[len(spans)-1:]), picture(t, []ui.Span{{Text: "// hi", Style: s.TextColor(k.TextMuted)}})) {
		t.Error("the picture does not tell italics")
	}
}
