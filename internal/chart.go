package internal

import (
	"fmt"
	"math"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Linear maps domain D0..D1 onto pixels R0..R1.
type Linear struct{ D0, D1, R0, R1 float64 }

// Map returns the pixel of v.
func (l Linear) Map(v float64) float32 {
	if l.D1 == l.D0 {
		return float32((l.R0 + l.R1) / 2)
	}
	return float32(l.R0 + (v-l.D0)/(l.D1-l.D0)*(l.R1-l.R0))
}

// Invert returns the value at pixel px.
func (l Linear) Invert(px float32) float64 {
	if l.R1 == l.R0 {
		return l.D0
	}
	return l.D0 + (float64(px)-l.R0)/(l.R1-l.R0)*(l.D1-l.D0)
}

// Nice widens lo..hi to round steps of about n ticks.
func Nice(lo, hi float64, n int) (nlo, nhi, step float64) {
	if n < 1 || !finite(hi-lo) || lo > hi {
		panic("internal: bad Nice domain")
	}
	size := max(math.Abs(lo), math.Abs(hi))
	grain := 4 * (size - math.Nextafter(size, 0)) // a finer step gives equal ticks
	if hi-lo <= grain {
		pad := max(1, grain)
		lo, hi = max(lo-pad, -math.MaxFloat64), min(hi+pad, math.MaxFloat64)
	}
	raw := max((hi-lo)/float64(n), grain)
	mag := math.Pow(10, math.Floor(math.Log10(raw)))
	step = mag
	for _, m := range []float64{2, 5, 10} {
		if step >= raw || !finite(m*mag) {
			break
		}
		step = m * mag
	}
	nlo, nhi = min(lo, math.Floor(lo/step)*step), max(hi, math.Ceil(hi/step)*step) // the products are rounded
	if !finite(nlo) {
		nlo = lo
	}
	if !finite(nhi) {
		nhi = hi
	}
	if !finite(nhi - nlo) {
		return lo, hi, step
	}
	return nlo, nhi, step
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// Ticks lists the multiples of step from lo to hi.
func Ticks(lo, hi, step float64) []float64 {
	if !finite(lo) || !finite(hi) || !finite(step) || step <= 0 {
		panic(fmt.Sprintf("internal: Ticks invalid domain %v..%v step %v (finite; step > 0)", lo, hi, step))
	}
	var out []float64
	slack := step * 1e-9
	first, last := math.Floor(lo/step)-1, math.Ceil(hi/step)+1 // the quotients are rounded
	fits := last-first <= 10003                                // 10000 ticks with both ends
	for k := 0.0; fits && k <= last-first; k++ {               // first+1 can equal first
		v := (first+k)*step + 0 // +0 turns -0 into 0
		if lo-v <= slack && v-hi <= slack && (len(out) == 0 || v > out[len(out)-1]) {
			out = append(out, v)
		}
	}
	if !fits || len(out) > 10000 {
		panic(fmt.Sprintf("internal: Ticks too many ticks for %v..%v step %v (max 10000)", lo, hi, step))
	}
	return out
}

// FormatTick writes v with as many decimals as step needs.
func FormatTick(v, step float64) string {
	if !finite(step) || step <= 0 {
		panic(fmt.Sprintf("internal: FormatTick invalid step %v (must be finite > 0)", step))
	}
	d := max(0, int(-math.Floor(math.Log10(step)+1e-9)))
	if math.Abs(v) < step*1e-9 {
		v = 0
	}
	return strconv.FormatFloat(v, 'f', d, 64)
}

// timeSteps are the tick spacings a time axis chooses from.
var timeSteps = []struct {
	d      time.Duration
	layout string
}{
	{time.Second, "15:04:05"}, {5 * time.Second, "15:04:05"}, {15 * time.Second, "15:04:05"}, {30 * time.Second, "15:04:05"},
	{time.Minute, "15:04"}, {5 * time.Minute, "15:04"}, {15 * time.Minute, "15:04"}, {30 * time.Minute, "15:04"},
	{time.Hour, "15:04"}, {3 * time.Hour, "15:04"}, {6 * time.Hour, "Jan 2 15:04"}, {12 * time.Hour, "Jan 2 15:04"},
	{24 * time.Hour, "Jan 2"}, {7 * 24 * time.Hour, "Jan 2"}, {30 * 24 * time.Hour, "Jan 2006"}, {365 * 24 * time.Hour, "2006"},
}

// TimeTicks returns about n round times and their layout.
func TimeTicks(lo, hi time.Time, n int) ([]time.Time, string) {
	if n < 1 || hi.Before(lo) {
		panic("internal: bad TimeTicks domain")
	}
	span := hi.Sub(lo) / time.Duration(n)
	step := timeSteps[len(timeSteps)-1]
	for _, ts := range timeSteps {
		if ts.d >= span {
			step = ts
			break
		}
	}
	var out []time.Time
	for t := lo.Truncate(step.d); !t.After(hi); t = t.Add(step.d) {
		if !t.Before(lo) {
			out = append(out, t)
		}
	}
	return out, step.layout
}

// Band splits R0..R1 into N bands, each Pad empty.
type Band struct {
	N      int
	R0, R1 float32
	Pad    float32
}

// Step is the room one band takes.
func (b Band) Step() float32 { return (b.R1 - b.R0) / float32(max(b.N, 1)) }

// Width is a band's drawn width.
func (b Band) Width() float32 { return b.Step() * (1 - b.Pad) }

// Start is where band i is drawn from.
func (b Band) Start(i int) float32 { return b.R0 + b.Step()*float32(i) + b.Step()*b.Pad/2 }

// Center is the middle of band i.
func (b Band) Center(i int) float32 { return b.R0 + b.Step()*(float32(i)+0.5) }

// Palette returns six series colors at 3:1 against Surface, from resolved tokens.
func Palette(k theme.Tokens) []s.Color {
	if c := theme.Contrast(k.Text, k.Surface); c < 3 {
		panic(fmt.Sprintf("internal: Palette Text/Surface contrast %.2f (<3; must be >=3)", c))
	}
	out := []s.Color{k.AccentText, k.Info, k.Success, k.Warning, k.Ornament, k.TextMuted}
	for i, col := range out {
		for t := float32(0.1); theme.Contrast(col, k.Surface) < 3; t += 0.1 {
			col = out[i].Mix(k.Text, t)
		}
		out[i] = col
	}
	return out
}

// Ramp is the sequential color for t in 0..1, from resolved tokens.
func Ramp(k theme.Tokens, t float64) s.Color {
	if k.Surface.Themed() || k.AccentText.Themed() {
		panic("internal: Ramp of colors the theme decides")
	}
	return k.Surface.Mix(k.AccentText, float32(0.12+0.88*max(0, min(t, 1))))
}

// Marker draws series shape i centered at (cx, cy).
func Marker(p *ui.Painter, i int, cx, cy, size float32, col s.Color) {
	h := size / 2
	var path ui.Path
	switch i % 5 {
	case 0:
		path.Circle(cx, cy, h)
	case 1:
		h *= 0.85
		path.MoveTo(cx-h, cy-h).LineTo(cx+h, cy-h).LineTo(cx+h, cy+h).LineTo(cx-h, cy+h).Close()
	case 2:
		p.FillPath(Diamond(cx, cy, size*1.2), col)
		return
	case 3:
		path.MoveTo(cx, cy-h).LineTo(cx+h, cy+h*0.8).LineTo(cx-h, cy+h*0.8).Close()
	default:
		path.MoveTo(cx-h, cy-h*0.8).LineTo(cx+h, cy-h*0.8).LineTo(cx, cy+h).Close()
	}
	p.FillPath(&path, col)
}

// Arc appends a polyline from a0 to a1, clockwise radians.
func Arc(path *ui.Path, cx, cy, r float32, a0, a1 float64, move bool) {
	if !finite(a0) || !finite(a1) {
		panic(fmt.Sprintf("internal: Arc invalid angles %v..%v (must be finite radians)", a0, a1))
	}
	start, sweep := reduced(a0), a1-a0
	if math.Abs(sweep) > 2*math.Pi {
		turn, rest := math.Copysign(2*math.Pi, sweep), math.Remainder(reduced(a1)-start, 2*math.Pi)
		if rest*turn < 0 {
			rest += turn
		}
		sweep = turn + rest // more turns draw over the first
	}
	n := max(2, int(math.Ceil(math.Abs(sweep)/(math.Pi/48))))
	for i := 0; i <= n; i++ {
		x, y := Polar(cx, cy, r, start+sweep*float64(i)/float64(n))
		if i == 0 && move {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
}

// reduced returns a within half a turn, for Sin alike.
func reduced(a float64) float64 { return math.Atan2(math.Sin(a), math.Cos(a)) }

// Polar returns the point r from center at angle a.
func Polar(cx, cy, r float32, a float64) (float32, float32) {
	return cx + r*float32(math.Sin(a)), cy - r*float32(math.Cos(a))
}

// Sector returns a ring slice; zero r0 makes a wedge.
func Sector(cx, cy, r0, r1 float32, a0, a1 float64) *ui.Path {
	var path ui.Path
	Arc(&path, cx, cy, r1, a0, a1, true)
	if r0 > 0 {
		Arc(&path, cx, cy, r0, a1, a0, false)
	} else {
		path.LineTo(cx, cy)
	}
	path.Close()
	return &path
}

// AxisY draws grid lines and tick labels left of plot.
func AxisY(p *ui.Painter, plot ui.Rect, l Linear, ticks []float64, label func(float64) string, size float32, k theme.Tokens) {
	if label == nil {
		panic("internal: AxisY requires non-nil label func")
	}
	ys := make([]float32, len(ticks))
	labels := make([]string, len(ticks))
	for i, t := range ticks {
		ys[i], labels[i] = l.Map(t), label(t)
		Rule(p, plot.X, plot.X+plot.W, ys[i], k.Border)
	}
	LabelsY(p, plot.X-6, ys, labels, false, size, k)
}

// AxisX draws a baseline and labels centered at xs.
func AxisX(p *ui.Painter, plot ui.Rect, xs []float32, labels []string, size float32, k theme.Tokens) {
	Rule(p, plot.X, plot.X+plot.W, plot.Y+plot.H, k.ControlBorder)
	LabelsX(p, plot, plot.Y+plot.H+6, xs, labels, false, size, k)
}

// RuleV draws a pixel-aligned 1 DIP vertical line at x.
func RuleV(p *ui.Painter, x, y0, y1 float32, c s.Color) {
	xx := ruleY(p, x)
	p.Line(xx, y0, xx, y1, 1, c)
}

// labelSize measures text as a rich text's line, no lower than one of the theme's size.
func labelSize(p *ui.Painter, text string, size float32) (w, h float32) {
	l := p.ShapeRichText([]ui.Span{{Text: text, Style: s.FontSize(size)}}, s.Attr{}, 0)
	return l.Width, l.Height
}

func checkLabels(name string, labels []string, at []float32) {
	if len(labels) != len(at) {
		panic(fmt.Sprintf("internal: %s label count %d != position count %d", name, len(labels), len(at)))
	}
}

// LabelsY writes labels centered on ys, ending at x, or starting there if after.
func LabelsY(p *ui.Painter, x float32, ys []float32, labels []string, after bool, size float32, k theme.Tokens) {
	checkLabels("LabelsY", labels, ys)
	for i, y := range ys {
		w, h := labelSize(p, labels[i], size)
		at := x - w
		if after {
			at = x
		}
		p.Text(p.ShapeText(labels[i], s.FontSize(size), 0), at, y-h/2, k.TextMuted)
	}
}

// LabelsX writes labels centered at xs from y, or ending at y if above; overlaps are skipped.
func LabelsX(p *ui.Painter, plot ui.Rect, y float32, xs []float32, labels []string, above bool, size float32, k theme.Tokens) {
	checkLabels("LabelsX", labels, xs)
	right := float32(math.Inf(-1))
	for i, x := range xs {
		w, h := labelSize(p, labels[i], size)
		at := min(max(x-w/2, plot.X-12), plot.X+plot.W+12-w)
		if at < right+6 {
			continue
		}
		top := y
		if above {
			top = y - h
		}
		p.Text(p.ShapeText(labels[i], s.FontSize(size), 0), at, top, k.TextMuted)
		right = at + w
	}
}

// Nearest returns the closest point within reach, or -1.
func Nearest(n int, at func(i int) (float32, float32), x, y, reach float32, byX bool) int {
	best, dist := -1, reach*reach
	for i := range n {
		px, py := at(i)
		d := (px - x) * (px - x)
		if !byX {
			d += (py - y) * (py - y)
		}
		if d <= dist {
			best, dist = i, d
		}
	}
	return best
}

// Columns keeps first, lowest, highest and last per pixel column; a NaN y is neither lowest nor highest.
func Columns(n int, x func(i int) float32, y func(i int) float64) []int {
	if n < 1 {
		return nil
	}
	column := func(i int) float64 {
		col := math.Floor(float64(x(i)))
		if math.IsNaN(col) {
			panic(fmt.Sprintf("internal: Columns x(%d) is NaN", i))
		}
		return col
	}
	var out []int
	for i, col := 0, column(0); i < n; {
		first := y(i)
		lo, hi, low, high := i, i, first, first
		j, next := i+1, col
		for ; j < n; j++ {
			if next = column(j); next != col {
				break
			}
			v := y(j)
			if v < low || math.IsNaN(low) {
				lo, low = j, v
			}
			if v > high || math.IsNaN(high) {
				hi, high = j, v
			}
		}
		out = append(out, i)
		for _, k := range []int{min(lo, hi), max(lo, hi), j - 1} {
			if k != out[len(out)-1] {
				out = append(out, k)
			}
		}
		i, col = j, next
	}
	return out
}
