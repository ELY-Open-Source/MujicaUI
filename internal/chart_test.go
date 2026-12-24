package internal

import (
	"fmt"
	"math"
	"reflect"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestNiceAndTicks(t *testing.T) {
	for _, tc := range []struct {
		lo, hi        float64
		n             int
		nlo, nhi, stp float64
	}{
		{0, 97, 5, 0, 100, 20},
		{-3.2, 7.9, 4, -5, 10, 5},
		{0.012, 0.087, 5, 0, 0.1, 0.02},
		{5, 5, 4, 4, 6, 0.5},
	} {
		lo, hi, step := Nice(tc.lo, tc.hi, tc.n)
		if math.Abs(lo-tc.nlo) > 1e-9 || math.Abs(hi-tc.nhi) > 1e-9 || math.Abs(step-tc.stp) > 1e-9 {
			t.Errorf("Nice(%v, %v, %d) = %v %v %v", tc.lo, tc.hi, tc.n, lo, hi, step)
		}
	}
	if got := fmt.Sprint(Ticks(-5, 10, 5)); got != "[-5 0 5 10]" {
		t.Errorf("ticks %s", got)
	}
	if FormatTick(0.30000000000000004, 0.1) != "0.3" || FormatTick(1500, 500) != "1500" || FormatTick(-1e-17, 0.5) != "0.0" {
		t.Error("FormatTick")
	}
}

// ticksInTime fails instead of hanging when Ticks does not return.
func ticksInTime(t *testing.T, lo, hi, step float64) []float64 {
	t.Helper()
	done, bad := make(chan []float64, 1), make(chan any, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				bad <- r
			}
		}()
		done <- Ticks(lo, hi, step)
	}()
	select {
	case out := <-done:
		return out
	case r := <-bad:
		t.Fatalf("Ticks(%v, %v, %v) panics: %v", lo, hi, step, r)
	case <-time.After(time.Second):
		t.Fatalf("Ticks(%v, %v, %v) does not return", lo, hi, step)
	}
	return nil
}

// TestNiceIntoTicks holds that every range Nice accepts gives a few distinct ticks.
func TestNiceIntoTicks(t *testing.T) {
	a, b, top := 0.1, 0.2, math.MaxFloat64
	ranges := map[string][2]float64{
		"constant 1e16":    {1e16, 1e16},
		"constant 1e18":    {1e18, 1e18},
		"constant 5e15":    {5e15, 5e15},
		"least float":      {0, 5e-324},
		"rounding noise":   {0.3, a + b},
		"up to 1.7e308":    {0, 1.7e308},
		"top overflows":    {1.1e308, 1.7e308},
		"bottom overflows": {-1.7e308, -1.1e308},
		"both sides 1e308": {-0.8e308, 0.9e308},
		"five floats":      {1 << 53, 1<<53 + 10},
		"rounded quotient": {-2.4393000012307524e-140, -2.439300001230741e-140},
		"rounded product":  {238187.99109782584, 238187.99109782642},
	}
	for _, v := range []float64{0, 5e-324, 1e-320, 1e-300, 0.3, 1, 1e12, 1 << 52, 1 << 53, 9.1e15, 1.7e18, 1e300, 1.5e308, top} {
		up := math.Nextafter(v, 0)
		ranges[fmt.Sprintf("constant %g", v)], ranges[fmt.Sprintf("constant -%g", v)] = [2]float64{v, v}, [2]float64{-v, -v}
		ranges[fmt.Sprintf("noise at %g", v)], ranges[fmt.Sprintf("noise at -%g", v)] = [2]float64{up, v}, [2]float64{-v, -up}
		ranges[fmt.Sprintf("0 to %g", v)], ranges[fmt.Sprintf("-%g to 0", v)] = [2]float64{0, v}, [2]float64{-v, 0}
	}
	ran := 0
	for name, r := range ranges {
		for _, n := range []int{1, 4, 12} {
			t.Run(fmt.Sprintf("%s by %d", name, n), func(t *testing.T) {
				ran++
				lo, hi, step := Nice(r[0], r[1], n)
				if !finite(lo) || !finite(hi) || !finite(hi-lo) || !finite(step) || step <= 0 {
					t.Fatalf("Nice = %v %v %v", lo, hi, step)
				}
				if lo > r[0] || hi < r[1] || lo >= hi {
					t.Errorf("%v..%v does not hold %v..%v", lo, hi, r[0], r[1])
				}
				if lo+step == lo || hi-step == hi {
					t.Errorf("step %v is lost in %v..%v", step, lo, hi)
				}
				ticks := ticksInTime(t, lo, hi, step)
				if len(ticks) < 1 || len(ticks) > n+3 {
					t.Fatalf("%d ticks in %v..%v step %v", len(ticks), lo, hi, step)
				}
				for i, v := range ticks {
					if !finite(v) || i > 0 && v <= ticks[i-1] {
						t.Fatalf("ticks %v", ticks)
					}
				}
			})
		}
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

// TestTicksFinerThanFloats holds that Ticks ends when i+1 equals i.
func TestTicksFinerThanFloats(t *testing.T) {
	a, b := 0.1, 0.2
	for _, c := range []struct {
		lo, hi, step float64
		want         string
	}{
		{0.3, a + b, 2e-17, "[0.3 0.30000000000000004]"},
		{1.7e18, 1.7e18 + 400, 100, "[1.7e+18 1.7000000000000003e+18 1.7000000000000005e+18]"},
	} {
		if got := fmt.Sprint(ticksInTime(t, c.lo, c.hi, c.step)); got != c.want {
			t.Errorf("Ticks(%v, %v, %v) = %s, want %s", c.lo, c.hi, c.step, got, c.want)
		}
	}
}

// TestChartMathRefuses holds the messages of values outside their domain.
func TestChartMathRefuses(t *testing.T) {
	nan, inf, day := math.NaN(), math.Inf(1), time.Date(2026, 10, 5, 0, 0, 0, 0, time.UTC)
	themed := theme.Light()
	themed.Surface = s.LightDark(themed.Surface, theme.Dark().Surface)
	accent := theme.Light()
	accent.AccentText = s.Palette.Accent
	pale := theme.Light()
	pale.Text = pale.Ornament
	draw := func(fn func(p *ui.Painter)) func() {
		return func() {
			tt := ui.NewTester(func() { ui.Box().Style(s.Size(100, 100)).Draw(func(p *ui.Painter, _ ui.Rect) { fn(p) }) }, 100, 100)
			defer tt.Close()
			tt.Image()
		}
	}
	box, k, line, two, one := ui.Rect{W: 100, H: 100}, theme.Light(), Linear{0, 1, 0, 100}, []float32{10, 60}, []string{"a"}
	gap := func(at int) func() {
		return func() {
			Columns(3, func(i int) float32 {
				if i == at {
					return float32(nan)
				}
				return float32(i)
			}, func(i int) float64 { return 0 })
		}
	}
	for name, c := range map[string]struct {
		want string
		fn   func()
	}{
		"Nice inverted":        {"internal: bad Nice domain", func() { Nice(2, 1, 4) }},
		"Nice without ticks":   {"internal: bad Nice domain", func() { Nice(1, 2, 0) }},
		"Nice from NaN":        {"internal: bad Nice domain", func() { Nice(nan, 2, 4) }},
		"Nice to NaN":          {"internal: bad Nice domain", func() { Nice(1, nan, 4) }},
		"Nice to infinity":     {"internal: bad Nice domain", func() { Nice(1, inf, 4) }},
		"Nice from infinity":   {"internal: bad Nice domain", func() { Nice(-inf, 1, 4) }},
		"Nice at infinity":     {"internal: bad Nice domain", func() { Nice(inf, inf, 4) }},
		"Nice, endless range":  {"internal: bad Nice domain", func() { Nice(-1e308, 1e308, 4) }},
		"Ticks from NaN":       {"internal: Ticks invalid domain NaN..1 step 1 (finite; step > 0)", func() { Ticks(nan, 1, 1) }},
		"Ticks from infinity":  {"internal: Ticks invalid domain -Inf..1 step 1 (finite; step > 0)", func() { Ticks(-inf, 1, 1) }},
		"Ticks to NaN":         {"internal: Ticks invalid domain 0..NaN step 1 (finite; step > 0)", func() { Ticks(0, nan, 1) }},
		"Ticks to infinity":    {"internal: Ticks invalid domain 0..+Inf step 1 (finite; step > 0)", func() { Ticks(0, inf, 1) }},
		"Ticks, one too many":  {"internal: Ticks too many ticks for 0..10000 step 1 (max 10000)", func() { Ticks(0, 10000, 1) }},
		"Ticks, one by slack":  {"internal: Ticks too many ticks for 1e-11..10000 step 1 (max 10000)", func() { Ticks(1e-11, 10000, 1) }},
		"Ticks without end":    {"internal: Ticks too many ticks for 0..1e+300 step 1 (max 10000)", func() { Ticks(0, 1e300, 1) }},
		"Ticks, step too fine": {"internal: Ticks too many ticks for 1e+300..1e+300 step 1e-300 (max 10000)", func() { Ticks(1e300, 1e300, 1e-300) }},
		"Ticks, step 0":        {"internal: Ticks invalid domain 0..1 step 0 (finite; step > 0)", func() { Ticks(0, 1, 0) }},
		"Ticks, step back":     {"internal: Ticks invalid domain 0..1 step -1 (finite; step > 0)", func() { Ticks(0, 1, -1) }},
		"Ticks, step NaN":      {"internal: Ticks invalid domain 0..1 step NaN (finite; step > 0)", func() { Ticks(0, 1, nan) }},
		"Ticks, endless step":  {"internal: Ticks invalid domain 0..1 step +Inf (finite; step > 0)", func() { Ticks(0, 1, inf) }},
		"FormatTick, step 0":   {"internal: FormatTick invalid step 0 (must be finite > 0)", func() { FormatTick(1, 0) }},
		"FormatTick, back":     {"internal: FormatTick invalid step -0.5 (must be finite > 0)", func() { FormatTick(1, -0.5) }},
		"FormatTick, NaN":      {"internal: FormatTick invalid step NaN (must be finite > 0)", func() { FormatTick(1, nan) }},
		"FormatTick, endless":  {"internal: FormatTick invalid step +Inf (must be finite > 0)", func() { FormatTick(1, inf) }},
		"Palette, pale Text":   {"internal: Palette Text/Surface contrast 2.80 (<3; must be >=3)", func() { Palette(pale) }},
		"Arc from NaN":         {"internal: Arc invalid angles NaN..1 (must be finite radians)", func() { Arc(&ui.Path{}, 0, 0, 1, nan, 1, true) }},
		"Arc to infinity":      {"internal: Arc invalid angles 0..+Inf (must be finite radians)", func() { Arc(&ui.Path{}, 0, 0, 1, 0, inf, true) }},
		"Sector to infinity":   {"internal: Arc invalid angles 0..-Inf (must be finite radians)", func() { Sector(0, 0, 1, 2, 0, -inf) }},
		"AxisY without label":  {"internal: AxisY requires non-nil label func", draw(func(p *ui.Painter) { AxisY(p, box, line, []float64{0}, nil, 10, k) })},
		"AxisX, few labels":    {"internal: LabelsX label count 1 != position count 2", draw(func(p *ui.Painter) { AxisX(p, box, two, one, 10, k) })},
		"LabelsX, few labels":  {"internal: LabelsX label count 1 != position count 2", draw(func(p *ui.Painter) { LabelsX(p, box, 0, two, one, false, 10, k) })},
		"LabelsX, many labels": {"internal: LabelsX label count 1 != position count 0", draw(func(p *ui.Painter) { LabelsX(p, box, 0, nil, one, false, 10, k) })},
		"LabelsY, few labels":  {"internal: LabelsY label count 1 != position count 2", draw(func(p *ui.Painter) { LabelsY(p, 0, two, one, false, 10, k) })},
		"LabelsY, many labels": {"internal: LabelsY label count 1 != position count 0", draw(func(p *ui.Painter) { LabelsY(p, 0, nil, one, false, 10, k) })},
		"Columns, NaN first":   {"internal: Columns x(0) is NaN", gap(0)},
		"Columns, NaN later":   {"internal: Columns x(1) is NaN", gap(1)},
		"CheckBox, state 3":    {"internal: CheckBox invalid state 3 (0 to 2)", draw(func(p *ui.Painter) { CheckBox(p, box, 3, k, false) })},
		"CheckBox, state -1":   {"internal: CheckBox invalid state -1 (0 to 2)", draw(func(p *ui.Painter) { CheckBox(p, box, -1, k, false) })},
		"TimeTicks inverted":   {"internal: bad TimeTicks domain", func() { TimeTicks(day, day.Add(-1), 4) }},
		"TimeTicks without n":  {"internal: bad TimeTicks domain", func() { TimeTicks(day, day.Add(time.Hour), 0) }},
		"Ramp, themed Surface": {"internal: Ramp of colors the theme decides", func() { Ramp(themed, 0.5) }},
		"Ramp, themed accent":  {"internal: Ramp of colors the theme decides", func() { Ramp(accent, 0.5) }},
		"Palette, themed":      {"theme: Contrast of a color the theme decides", func() { Palette(themed) }},
	} {
		func() {
			defer func() {
				if got := recover(); got != c.want {
					t.Errorf("%s: panic %v, want %q", name, got, c.want)
				}
			}()
			c.fn()
		}()
	}
}

// arcPoints returns a path's points and their clockwise angle.
func arcPoints(p *ui.Path) (pts [][2]float64, turned float64) {
	list := reflect.ValueOf(p).Elem().FieldByName("pts")
	for i := range list.Len() {
		pts = append(pts, [2]float64{list.Index(i).Index(0).Float(), list.Index(i).Index(1).Float()})
		if i > 0 {
			a, b := pts[i-1], pts[i]
			turned += math.Atan2(a[0]*b[1]-a[1]*b[0], a[0]*b[0]+a[1]*b[1])
		}
	}
	return pts, turned
}

// TestArcKeepsItsEnds holds start, end, direction and turns of any arc.
func TestArcKeepsItsEnds(t *testing.T) {
	const turn = 2 * math.Pi
	near := func(p [2]float64, a float64) bool {
		x, y := Polar(0, 0, 1, a)
		return math.Hypot(p[0]-float64(x), p[1]-float64(y)) < 1e-6
	}
	for _, from := range []float64{0, -1, 3, 1e9, 1 << 50, 1 << 60, -(1 << 60), 1e308, -1e308} {
		for _, to := range []float64{
			from, from + 1, from - 1, from + turn, from - turn, from + 2.5*math.Pi, from - 2.5*math.Pi, from + 1024, from - 1024,
			0.25, -0.25, 1e9, -1e9, 1 << 60, -(1 << 60), 1e308, -1e308,
		} {
			var p ui.Path
			Arc(&p, 0, 0, 1, from, to, true)
			pts, turned := arcPoints(&p)
			if !near(pts[0], from) || !near(pts[len(pts)-1], to) {
				t.Errorf("arc %v..%v goes from %v to %v", from, to, pts[0], pts[len(pts)-1])
			}
			sweep := to - from
			if len(pts) > 194 || float64(len(pts)) < 48*min(math.Abs(sweep)/math.Pi, 2) {
				t.Errorf("arc %v..%v has %d points", from, to, len(pts))
			}
			if math.Abs(sweep) <= turn {
				if math.Abs(turned-sweep) > 1e-5 {
					t.Errorf("arc %v..%v turns %v", from, to, turned)
				}
				continue
			}
			if turned*math.Copysign(1, sweep) < turn-1e-5 {
				t.Errorf("arc %v..%v turns %v, want a full turn or more its way", from, to, turned)
			}
			if b := p.Bounds(); math.Abs(float64(b.W)-2) > 0.01 || math.Abs(float64(b.H)-2) > 0.01 {
				t.Errorf("arc %v..%v spans %v, want a ring of 2", from, to, b)
			}
		}
	}
}

// TestArcDrawsOneTurnOnce rounds a full turn up and down.
func TestArcDrawsOneTurnOnce(t *testing.T) {
	for _, from := range []float64{0, 0.012, -math.Pi / 2, math.Pi, 100} {
		for _, turn := range []float64{2 * math.Pi, -2 * math.Pi} {
			for _, to := range []float64{from + turn, math.Nextafter(from+turn, 1e9), math.Nextafter(from+turn, -1e9)} {
				var p ui.Path
				Arc(&p, 0, 0, 1, from, to, true)
				if pts, turned := arcPoints(&p); len(pts) > 98 || math.Abs(turned-turn) > 1e-5 {
					t.Errorf("arc %v..%v turns %v over %d points, want %v", from, to, turned, len(pts), turn)
				}
			}
		}
	}
}

func TestTicksUpToTheLimit(t *testing.T) {
	for _, lo := range []float64{0, 0.5} {
		if got := len(Ticks(lo, lo+9999.5, 1)); got != 10000 {
			t.Errorf("Ticks from %v gives %d ticks, want 10000", lo, got)
		}
	}
}

func TestColumnsReadsEachPointOnce(t *testing.T) {
	xs, ys := make([]int, 6), make([]int, 6)
	got := Columns(6, func(i int) float32 { xs[i]++; return float32(i / 3) }, func(i int) float64 { ys[i]++; return float64(i) })
	if once := "[1 1 1 1 1 1]"; fmt.Sprint(xs) != once || fmt.Sprint(ys) != once || fmt.Sprint(got) != "[0 2 3 5]" {
		t.Errorf("Columns = %v after reads of x %v and y %v, want [0 2 3 5] after one each", got, xs, ys)
	}
	nan := math.NaN()
	for want, ys := range map[string][]float64{
		"[0 1 2 3]": {nan, -1, 2, 0},
		"[0 1 3 4]": {0, -1, nan, 2, nan},
		"[0 2]":     {nan, nan, nan},
	} {
		if got := fmt.Sprint(Columns(len(ys), func(int) float32 { return 0 }, func(i int) float64 { return ys[i] })); got != want {
			t.Errorf("Columns over %v = %s, want %s", ys, got, want)
		}
	}
	if got := Columns(0, nil, nil); got != nil {
		t.Errorf("Columns without points = %v", got)
	}
}

func TestTimeTicks(t *testing.T) {
	lo := time.Date(2026, 10, 5, 9, 7, 0, 0, time.UTC)
	ticks, layout := TimeTicks(lo, lo.Add(2*time.Hour), 4)
	if layout != "15:04" || len(ticks) != 4 || ticks[0].Format("15:04") != "09:30" || ticks[3].Format("15:04") != "11:00" {
		t.Fatalf("ticks %v layout %s", ticks, layout)
	}
}

func TestLinearAndBand(t *testing.T) {
	l := Linear{D0: 0, D1: 10, R0: 100, R1: 0}
	if l.Map(5) != 50 || l.Invert(25) != 7.5 {
		t.Fatal("Linear")
	}
	b := Band{N: 4, R0: 0, R1: 200, Pad: 0.5}
	if b.Step() != 50 || b.Width() != 25 || b.Start(1) != 62.5 || b.Center(3) != 175 {
		t.Fatal("Band")
	}
}

func TestPaletteContrast(t *testing.T) {
	for _, k := range []theme.Tokens{theme.Light(), theme.Dark()} {
		pal := Palette(k)
		seen := map[[3]uint8]bool{}
		for i, c := range pal {
			if r := theme.Contrast(c, k.Surface); r < 3 {
				t.Errorf("dark=%v color %d contrast %.2f", k.Dark, i, r)
			}
			seen[[3]uint8{c.R, c.G, c.B}] = true
		}
		if len(pal) != 6 || len(seen) != 6 {
			t.Errorf("dark=%v palette not six distinct colors", k.Dark)
		}
	}
}

func TestNearest(t *testing.T) {
	pts := [][2]float32{{0, 0}, {10, 10}, {20, 0}}
	at := func(i int) (float32, float32) { return pts[i][0], pts[i][1] }
	if Nearest(3, at, 9, 2, 30, false) != 1 || Nearest(3, at, 18, 50, 30, true) != 2 || Nearest(3, at, 100, 100, 5, false) != -1 {
		t.Fatal("Nearest")
	}
}

func TestColumnsBounded(t *testing.T) {
	const n = 100_000
	x := func(i int) float32 { return float32(i) * 400 / n }
	y := func(i int) float64 { return math.Sin(float64(i)) }
	got := Columns(n, x, y)
	if len(got) > 4*400+4 || got[0] != 0 || got[len(got)-1] != n-1 {
		t.Fatalf("%d points kept, first %d last %d", len(got), got[0], got[len(got)-1])
	}
	for i := 1; i < len(got); i++ {
		if got[i] <= got[i-1] {
			t.Fatal("indices out of order")
		}
	}
}
