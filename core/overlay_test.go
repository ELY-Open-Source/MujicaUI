package core

import (
	"fmt"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// layers are the three ways a component shows one.
var layers = map[string]func(anchor ui.Element, shown *ui.Signal[bool], body func()){
	"PopoverBase": func(anchor ui.Element, shown *ui.Signal[bool], body func()) {
		ui.PopoverBase(anchor, shown, func(ui.Element) { body() })
	},
	"DialogBase": func(_ ui.Element, shown *ui.Signal[bool], body func()) {
		ui.DialogBase(shown, func(_, _ ui.Element) { body() })
	},
	"Overlay": func(_ ui.Element, shown *ui.Signal[bool], body func()) {
		ui.Show(shown, func() {
			ui.Overlay(func() {
				ui.Column().Style(s.Position(s.Absolute), s.Top(60)).OverlayShortcut(0, ui.KeyEscape, func() { shown.Set(false) }).Children(body)
			})
		})
	},
}

// TestAutoFocusBuildsTheFocusedFrame holds MyGo to what core.AutoFocus did before 1.0: the content sees its focus, the opener gets it back.
func TestAutoFocusBuildsTheFocusedFrame(t *testing.T) {
	for name, layer := range layers {
		shown := ui.NewSignal(false)
		tt := open(t, 300, 200, func() {
			opener := ui.Button("Open").OnClick(func() { shown.Set(true) })
			layer(opener, shown, func() {
				ui.Button("First")
				b := ui.ButtonBase().Label("Seal")
				b.Children(func() {
					ui.Text(func() string {
						if b.Focused() {
							return "focused"
						}
						return "idle"
					})
				}).AutoFocus()
			})
		})
		focus(t, tt, "Open")
		tt.Key(0, ui.KeyEnter)
		if !tt.Focused("Seal") || !tt.HasText("focused") {
			t.Fatalf("%s: focused %v, texts %q: the view never saw its focus", name, tt.Focused("Seal"), tt.Texts())
		}
		tt.Key(0, ui.KeyEscape)
		if shown.Peek() || !tt.Focused("Open") {
			t.Errorf("%s: open %v, focus back on the opener %v", name, shown.Peek(), tt.Focused("Open"))
		}
	}
}

// TestEscapeClosesTheTopLayer holds MyGo to what core.OverlayLayer and OverlayEscape did before 1.0.
func TestEscapeClosesTheTopLayer(t *testing.T) {
	for below, first := range layers {
		for above, second := range layers {
			a, b := ui.NewSignal(false), ui.NewSignal(false)
			tt := open(t, 300, 300, func() {
				anchor := ui.Button("Anchor")
				first(anchor, a, func() { ui.Button("Below") })
				second(anchor, b, func() { ui.Button("Above") })
			})
			a.Set(true)
			tt.Frame()
			b.Set(true)
			tt.Frame()
			tt.Key(0, ui.KeyEscape)
			if !a.Peek() || b.Peek() {
				t.Errorf("%s over %s: after one Escape below is open %v, above %v", above, below, a.Peek(), b.Peek())
			}
			tt.Key(0, ui.KeyEscape)
			if a.Peek() {
				t.Errorf("%s over %s: two Escapes left it open", above, below)
			}
		}
	}
}

// TestAttachToPlacesLikePlaceOverlay holds MyGo to what core.PlaceOverlay did before 1.0: below, above without room, 4 DIPs inside the window.
func TestAttachToPlacesLikePlaceOverlay(t *testing.T) {
	const ww, wh, w, h, gap = 300, 200, 80, 100, 6
	for at, want := range map[ui.Rect]ui.Point{
		{X: 10, Y: 10, W: 40, H: 20}:   {X: 10, Y: 36},
		{X: 280, Y: 10, W: 15, H: 20}:  {X: 216, Y: 36},
		{X: 100, Y: 170, W: 40, H: 20}: {X: 100, Y: 64},
		{X: 0, Y: 0}:                   {X: 4, Y: 6},
		{X: 299, Y: 199}:               {X: 216, Y: 93},
	} {
		x, y := ui.NewSignal(float32(150)), ui.NewSignal(float32(20))
		var panel ui.Element
		tt := open(t, ww, wh, func() {
			target := ui.Box().Style(s.Position(s.Absolute), s.Left(x), s.Top(y), s.Size(s.Length(at.W), s.Length(at.H)))
			ui.AttachTo(target, ui.Placement{Offset: gap}, func(p ui.Element) { panel = p.Style(s.Size(w, h)) })
		})
		x.Set(at.X)
		y.Set(at.Y)
		tt.Frame()
		if b := panel.LayoutBounds(); b.X != want.X || b.Y != want.Y || b.H != h {
			t.Errorf("target %v: panel at %v, want %v", at, b, want)
		}
	}
	// With room on neither side MyGo shortens the panel, where PlaceOverlay covered the target.
	var panel ui.Element
	open(t, ww, wh, func() {
		target := ui.Box().Style(s.Position(s.Absolute), s.Top(90), s.Size(40, 20))
		ui.AttachTo(target, ui.Placement{Offset: gap}, func(p ui.Element) { panel = p.Style(s.Size(w, h)) })
	})
	if b := panel.LayoutBounds(); b.Y != 116 || b.Y+b.H != wh-4 {
		t.Errorf("without room: panel at %v, want it from 116 to %v", b, wh-4)
	}
}

// TestOverlaySiteKeepsThePlace closes a layer whose opener is gone, then goes on with Tab.
func TestOverlaySiteKeepsThePlace(t *testing.T) {
	run := func(layer func(ui.Element, *ui.Signal[bool], func()), site, gone, escape bool) *ui.Tester {
		shown, there := ui.NewSignal(false), ui.NewSignal(true)
		tt := open(t, 300, 300, func() {
			ui.Button("Before")
			anchor := ui.Row().Children(func() {
				ui.Show(there, func() { ui.Button("Opener").OnClick(func() { shown.Set(true) }) })
			})
			if site {
				OverlaySite(shown)
			}
			layer(anchor, shown, func() {
				ui.Button("Done").OnClick(func() {
					there.Set(!gone)
					shown.Set(escape)
				})
			})
			ui.Button("After")
			ui.Button("Last")
		})
		focus(t, tt, "Opener")
		tt.Key(0, ui.KeyEnter)
		focus(t, tt, "Done")
		tt.Key(0, ui.KeyEnter)
		if escape {
			tt.Key(0, ui.KeyEscape)
		}
		tt.Frame()
		if shown.Peek() {
			t.Fatal("still open")
		}
		return tt
	}
	for name, layer := range layers {
		for _, escape := range []bool{false, true} {
			tt := run(layer, true, true, escape)
			if tt.Key(0, ui.KeyTab); !tt.Focused("After") {
				t.Errorf("%s, by Escape %v: Tab did not go on from the layer's place", name, escape)
			}
			tt = run(layer, true, false, escape)
			if !tt.Focused("Opener") {
				t.Errorf("%s, by Escape %v: the site took the focus from the opener", name, escape)
			}
		}
		tt := run(layer, false, true, false)
		if tt.Key(0, ui.KeyTab); !tt.Focused("Before") {
			t.Errorf("%s: MyGo keeps the place by itself: OverlaySite can go", name)
		}
	}
}

func TestOverlaySiteTakesNoRoomAndNoTab(t *testing.T) {
	var row ui.Element
	tt := open(t, 300, 100, func() {
		shown := ui.NewSignal(false)
		row = ui.Row().Style(s.Gap(10), s.Align(s.Start)).Children(func() {
			ui.Button("A").Style(s.Width(30))
			OverlaySite(shown)
			ui.Button("B").Style(s.Width(30))
		})
	})
	a, _ := tt.Find("A")
	b, _ := tt.Find("B")
	if b.X-a.X != 40 {
		t.Errorf("B is %v after A, want 40, in %v", b.X-a.X, row.LayoutBounds())
	}
	tt.Key(0, ui.KeyTab)
	if tt.Key(0, ui.KeyTab); !tt.Focused("B") {
		t.Error("Tab stopped at the site")
	}
}

func TestCloseBlocked(t *testing.T) {
	anchors := map[string]func() ui.Element{
		"button": func() ui.Element { return ui.Button("Anchor") },
		"row":    func() ui.Element { return ui.Row().Children(func() { ui.Text("Anchor") }) },
		"input":  func() ui.Element { return ui.TextInput(ui.NewSignal("")).Label("Anchor") },
		"unseen": func() ui.Element { return ui.Button("Anchor").Style(s.Opacity(0)) },
	}
	for kind, anchor := range anchors {
		for _, by := range []string{"blocked", "around", "anchor"} {
			for _, away := range []bool{false, true} {
				shown, stop := ui.NewSignal(true), ui.NewSignal(false)
				is := func(what string) func() bool { return func() bool { return by == what && stop.Get() } }
				var scroll ui.Element
				tt := open(t, 300, 200, func() {
					scroll = ui.ScrollView().Style(s.Size(200, 100)).Children(func() {
						ui.Column().Disabled(is("around")).Children(func() {
							el := anchor().Disabled(is("anchor"))
							CloseBlocked(el, shown, is("blocked"), func() {
								ui.PopoverBase(el, shown, func(ui.Element) { ui.Text("Inside") })
							})
						})
						ui.Box().Style(s.Size(10, 2000), s.NoShrink(true))
					})
				})
				tt.Frame()
				if away {
					scroll.ScrollTo(0, 1000)
				}
				step := func(what string, on bool) {
					t.Helper()
					tt.Frame()
					tt.Frame()
					if shown.Peek() != on || tt.HasText("Inside") != on {
						t.Errorf("%s, by %s, scrolled away %v: %s, open %v, want %v", kind, by, away, what, shown.Peek(), on)
					}
				}
				step("no reason", true)
				stop.Set(true)
				step("a reason came", false)
				shown.Set(true)
				step("opened meanwhile", false)
				stop.Set(false)
				shown.Set(true)
				step("the reason went", true)
				if tt.FrameRequested() {
					t.Errorf("%s, by %s, scrolled away %v: it asks for frames at rest", kind, by, away)
				}
			}
		}
	}
}

// TestCloseBlockedBuildsNothing opens over an anchor that is off, or that the same click turns on or off, before or after it opens.
func TestCloseBlockedBuildsNothing(t *testing.T) {
	for _, by := range []string{"blocked", "around", "anchor", "watch before", "watch after"} {
		for _, c := range []struct{ was, off, openFirst bool }{
			{true, true, true}, {true, false, true}, {true, false, false}, {false, true, true}, {false, true, false}, {false, false, true},
		} {
			for name, layer := range layers {
				made, blurs := 0, 0
				shown, stop := ui.NewSignal(false), ui.NewSignal(c.was)
				is := func(what string) func() bool { return func() bool { return by == what && stop.Get() } }
				tt := open(t, 300, 200, func() {
					ui.Button("Go").OnClick(func() {
						if c.openFirst {
							shown.Set(true)
						}
						stop.Set(c.off)
						shown.Set(true)
					}).OnFocus(func(on bool) {
						if !on {
							blurs++
						}
					})
					ui.Column().Disabled(is("around")).Children(func() {
						off := ui.NewSignal(false)
						follow := func(when string) {
							if by == when {
								ui.Watch(stop.Get, func(on, _ bool) { off.Set(on) })
							}
						}
						el := ui.Button("Anchor").Disabled(func() bool { return by == "anchor" && stop.Get() || off.Get() })
						follow("watch before")
						defer follow("watch after")
						CloseBlocked(el, shown, is("blocked"), func() {
							layer(el, shown, func() {
								made++
								ui.Button("Inside").AutoFocus()
							})
						})
					})
				})
				focus(t, tt, "Go")
				tt.Key(0, ui.KeyEnter)
				tt.Frame()
				want := 1
				if c.off {
					want = 0
				}
				if made != want || blurs != want || shown.Peek() == c.off {
					t.Errorf("%s, by %s, %+v: content made %d times, focus lost %d times, open %v; want %d, %d, %v", name, by, c, made, blurs, shown.Peek(), want, want, !c.off)
				}
			}
		}
	}
}

// TestCloseBlockedChainedDisabled opens from the start over a root its caller turns off after the call: it shows for one frame, where v0.8.3 never closed it.
func TestCloseBlockedChainedDisabled(t *testing.T) {
	for name, layer := range layers {
		made, shown := 0, ui.NewSignal(true)
		field := func() ui.Element {
			root := ui.Button("Anchor")
			CloseBlocked(root, shown, nil, func() {
				layer(root, shown, func() {
					made++
					ui.Text("Inside")
				})
			})
			return root
		}
		tt := open(t, 300, 200, func() { field().Disabled(true) })
		if tt.Frame(); shown.Peek() || tt.HasText("Inside") || made != 1 {
			t.Errorf("%s: a frame later open %v, texts %q, content made %d times; want it closed, made once", name, shown.Peek(), tt.Texts(), made)
		}
	}
}

// TestCloseBlockedLeavesTheAnchor wants the anchor's drawing, children, handlers, box, focus order and names as without it.
func TestCloseBlockedLeavesTheAnchor(t *testing.T) {
	type look struct {
		row, last         ui.Rect
		clicks, keys      int
		names             string
		under, over, wide color.RGBA
	}
	see := func(guard bool) (v look) {
		var row, last ui.Element
		tt := open(t, 300, 100, func() {
			row = ui.Row().Label("Anchor").Style(s.Gap(10), s.Padding(4), s.Justify(s.SpaceBetween), s.Width(200), s.Height(60)).
				Draw(func(p *ui.Painter, r ui.Rect) { p.Fill(r, s.RGB(255, 0, 0), 0) }).
				DrawOver(func(p *ui.Painter, r ui.Rect) { p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 10, H: 10}, s.RGB(0, 0, 255), 0) }).
				OnClick(func() { v.clicks++ }).OnKey(func(ui.KeyEvent) bool { v.keys++; return false }).
				Children(func() {
					ui.Button("First")
					last = ui.Button("Last")
				})
			if guard {
				CloseBlocked(row, ui.NewSignal(false), nil, func() {})
			}
			ui.Button("After")
		})
		tt.ClickAt(ui.Point{X: 100, Y: 30})
		tt.ClickAt(ui.Point{X: 0.5, Y: 0.5})
		focus(t, tt, "Last")
		tt.Key(0, ui.KeyF5)
		if tt.Key(0, ui.KeyTab); !tt.Focused("After") {
			t.Errorf("guarded %v: Tab after the last child does not leave the anchor", guard)
		}
		img := tt.Image()
		v.row, v.last, v.names = row.LayoutBounds(), last.LayoutBounds(), fmt.Sprint(tt.AccessAll())
		v.over, v.under, v.wide = img.RGBAAt(5, 5), img.RGBAAt(100, 30), img.RGBAAt(250, 30)
		return v
	}
	without, with := see(false), see(true)
	if without != with {
		t.Errorf("with a guard %+v, without %+v", with, without)
	}
	if with.clicks != 2 || with.keys == 0 || with.over != rgba(s.RGB(0, 0, 255)) || with.under != rgba(s.RGB(255, 0, 0)) {
		t.Errorf("the anchor lost something of its own: %+v", with)
	}
}

// TestCloseBlockedTakesItsProbeAway makes the caller anew beside an anchor that stays, and counts what turning the anchor off restyles.
func TestCloseBlockedTakesItsProbeAway(t *testing.T) {
	turn, off := ui.NewSignal(0), ui.NewSignal(false)
	tt := open(t, 300, 200, func() {
		anchor := ui.Button("Anchor").Disabled(off)
		ui.DynamicOn(turn.Get, func(int) { CloseBlocked(anchor, ui.NewSignal(false), nil, func() {}) })
	})
	restyled := func() int {
		before := tt.Stats().Restyled
		off.Set(!off.Peek())
		tt.Frame()
		return tt.Stats().Restyled - before
	}
	once := restyled()
	for range 100 {
		turn.Set(turn.Peek() + 1)
		tt.Frame()
	}
	if again := restyled(); once == 0 || again != once {
		t.Errorf("the anchor restyles %d elements after 100 callers, %d after one", again, once)
	}
}

// TestOverlayStyleFadesIn wants the theme's surface, reached over PopupDuration, and nothing left once closed.
func TestOverlayStyleFadesIn(t *testing.T) {
	shown := ui.NewSignal(false)
	var panel ui.Element
	tt := open(t, 200, 200, func() {
		Use(nil, func() {
			anchor := ui.Button("Open").OnClick(func() { shown.Set(true) })
			ui.PopoverBase(anchor, shown, func(p ui.Element) { panel = p.Style(OverlayStyle(), s.Size(60, 60)) })
		})
	})
	click(t, tt, "Open")
	at := panel.LayoutBounds().Center()
	red := func() int { return int(tt.Image().RGBAAt(int(at.X), int(at.Y)).R) }
	from, to := int(theme.Light().Background.R), int(theme.Light().Surface.R)
	tt.Advance(theme.PopupDuration / 4)
	if v := red(); v <= from || v >= to {
		t.Errorf("a quarter in, the panel shows %d, want between %d and %d", v, from, to)
	}
	tt.Advance(theme.PopupDuration)
	if v := red(); v != to || tt.Animating() {
		t.Errorf("settled at %d, animating %v; want %d", v, tt.Animating(), to)
	}
	shown.Set(false)
	tt.Frame()
	if v := red(); v != from {
		t.Errorf("closed, its place shows %d, want %d", v, from)
	}
}

// TestOverlayStyleSkipsTheFade wants the popup whole in its first frame under Reduce Motion, and the fade back once the desktop allows it.
func TestOverlayStyleSkipsTheFade(t *testing.T) {
	shown := ui.NewSignal(false)
	var panel ui.Element
	tt := open(t, 200, 200, func() {
		Use(nil, func() {
			ui.PopoverBase(ui.Button("Open"), shown, func(p ui.Element) { panel = p.Style(OverlayStyle(), s.Size(60, 60)) })
		})
	})
	want := rgba(theme.Light().Surface)
	for _, reduce := range []bool{true, false, true} {
		tt.SetReduceMotion(reduce)
		shown.Set(true)
		tt.Frame()
		at := panel.LayoutBounds().Center()
		got := tt.Image().RGBAAt(int(at.X), int(at.Y))
		if (got == want) != reduce || tt.Animating() == reduce {
			t.Errorf("Reduce Motion %v: opened at %v, animating %v; the surface is %v", reduce, got, tt.Animating(), want)
		}
		if !reduce {
			// Asked for less motion halfway, it goes to its end.
			tt.SetReduceMotion(true)
			tt.Frame()
			if got := tt.Image().RGBAAt(int(at.X), int(at.Y)); got != want || tt.Animating() {
				t.Errorf("halfway: %v, animating %v; the surface is %v", got, tt.Animating(), want)
			}
		}
		shown.Set(false)
		tt.Frame()
	}
}

func TestTooltipKeepsTheLineHeight(t *testing.T) {
	tt := open(t, 300, 200, func() {
		Use(nil, func() { ui.Button("Seal").Tooltip("one\ntwo") })
	})
	if err := tt.Hover("Seal"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(2 * time.Second)
	if tip, ok := tt.Find("one\ntwo"); !ok || tip.H != 39 {
		t.Errorf("two lines are %v high (found %v), want 39 as in v0.8.3", tip.H, ok)
	}
}
