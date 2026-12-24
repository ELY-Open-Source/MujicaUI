// Package theme holds MujicaUI's design tokens: colors, type, metrics and motion.
package theme

import (
	"time"

	s "github.com/egoist/mygo/style"
)

// Tokens are the colors of one appearance.
type Tokens struct {
	Dark          bool
	Background    s.Color
	Surface       s.Color
	SurfaceHover  s.Color
	Text          s.Color
	TextMuted     s.Color
	Border        s.Color
	ControlBorder s.Color
	Accent        s.Color
	AccentHover   s.Color
	AccentPressed s.Color
	OnAccent      s.Color
	AccentText    s.Color
	Selection     s.Color
	Focus         s.Color
	Ornament      s.Color
	Success       s.Color
	Warning       s.Color
	Danger        s.Color
	Info          s.Color
	DangerFill    s.Color
	OnDanger      s.Color
}

// Light returns the ivory appearance.
func Light() Tokens {
	return Tokens{
		Background:    s.Hex("#F2EBDD"),
		Surface:       s.Hex("#FBF7EF"),
		SurfaceHover:  s.Hex("#E8DFD0"),
		Text:          s.Hex("#211C1D"),
		TextMuted:     s.Hex("#6A5B55"),
		Border:        s.Hex("#D2C3AF"),
		ControlBorder: s.Hex("#877662"),
		Accent:        s.Hex("#7D2034"),
		AccentHover:   s.Hex("#651729"),
		AccentPressed: s.Hex("#511020"),
		OnAccent:      s.Hex("#FFF8EE"),
		AccentText:    s.Hex("#7D2034"),
		Selection:     s.Hex("#EAD7D9"),
		Focus:         s.Hex("#7D2034"),
		Ornament:      s.Hex("#AD9164"),
		Success:       s.Hex("#326247"),
		Warning:       s.Hex("#805714"),
		Danger:        s.Hex("#A12635"),
		Info:          s.Hex("#355E80"),
		DangerFill:    s.Hex("#A12635"),
		OnDanger:      s.Hex("#FFF8EE"),
	}
}

// Dark returns the charcoal appearance.
func Dark() Tokens {
	return Tokens{
		Dark:          true,
		Background:    s.Hex("#191618"),
		Surface:       s.Hex("#242024"),
		SurfaceHover:  s.Hex("#342C32"),
		Text:          s.Hex("#F2EBDD"),
		TextMuted:     s.Hex("#BCAEAA"),
		Border:        s.Hex("#51424A"),
		ControlBorder: s.Hex("#968278"),
		Accent:        s.Hex("#9C3C53"),
		AccentHover:   s.Hex("#AA425C"),
		AccentPressed: s.Hex("#813047"),
		OnAccent:      s.Hex("#FFF8EE"),
		AccentText:    s.Hex("#E4A0AE"),
		Selection:     s.Hex("#492A36"),
		Focus:         s.Hex("#E4A0AE"),
		Ornament:      s.Hex("#BDA172"),
		Success:       s.Hex("#94C6A4"),
		Warning:       s.Hex("#DFC080"),
		Danger:        s.Hex("#F0A1AA"),
		Info:          s.Hex("#9DBDDA"),
		DangerFill:    s.Hex("#A12635"),
		OnDanger:      s.Hex("#FFF8EE"),
	}
}

// HighContrast returns t with secondary text and borders raised for readability.
func (t Tokens) HighContrast() Tokens {
	t.TextMuted = t.Text
	t.Border = t.ControlBorder
	return t
}

// Density sets control heights and the spacing unit.
type Density int

const (
	Default Density = iota
	Compact
	Comfortable
)

// Unit is the base spacing unit in DIPs.
func (d Density) Unit() float32 {
	switch d {
	case Compact:
		return 3
	case Comfortable:
		return 5
	}
	return 4
}

// ControlHeight is the minimum height of single-line controls and data rows.
func (d Density) ControlHeight() float32 {
	switch d {
	case Compact:
		return 28
	case Comfortable:
		return 44
	}
	return 36
}

func (d Density) String() string {
	switch d {
	case Compact:
		return "Compact"
	case Comfortable:
		return "Comfortable"
	}
	return "Default"
}

// Type sizes and families.
const (
	H1Size      float32 = 28
	H2Size      float32 = 22
	H3Size      float32 = 18
	BodySize    float32 = 14
	CaptionSize float32 = 12
	LineHeight  float32 = 1.5

	SerifFont = "Georgia, Songti SC, SimSun, Noto Serif CJK SC, serif"
	MonoFont  = "monospace"
)

// Shape metrics in DIPs.
const (
	ControlRadius float32 = 2
	CardRadius    float32 = 4
	PopupRadius   float32 = 6
	BorderWidth   float32 = 1
	FocusWidth    float32 = 2
	FocusGap      float32 = 2
	MinHitSize    float32 = 28
)

// Motion durations.
const (
	StateDuration = 120 * time.Millisecond
	PopupDuration = 160 * time.Millisecond
)
