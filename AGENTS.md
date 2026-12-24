# AGENTS.md

MujicaUI: 488 court-gothic components for MyGo native UI. Go library, module `github.com/ELY-Open-Source/MujicaUI`, one package per component category. IDs run 001–501; 13 are unused.
Progress truth: section "v1.0" of CrychicUI's `TASKS.md`, one file for the three libraries. `TASKS.md`, `PRD.md` and `docs/prd/` are git-ignored here; a clone has none.

## Stack

| Item | Value |
| --- | --- |
| Go | 1.27.3 (MyGo's minimum) |
| MyGo | `github.com/egoist/mygo v1.0.0-beta.15` (commit 646d637), pinned in go.mod |
| Icons | Lucide 1.52.0, ISC, copied into `icons/svg` |
| Diagrams | `github.com/Broderick-Westrope/pele-go v0.2.0` (MIT), pinned: Pele 1.10.0 in Go, Mermaid source to SVG, 33 types; only `diagram` imports it |
| Web mirror | `examples/gallery -web :8080`: Go stdlib server drives the Gallery through a `ui.Tester` and streams frames to a canvas. The browser shows pixels; Go runs the components. |

Read MyGo source before using an API: `go env GOMODCACHE`/github.com/egoist/mygo@v1.0.0-beta.15 (`ui/*.go`, `style/*.go`, `docs/ui/*.md`, migration guide `docs/ui/migration.md`). Never guess.

## Layout

```text
core/                Use, Tokens, Density, FontSize, Msg and helpers categories share;
                     messages_<group>.go built-in copy (en-US, zh-CN) via addMessages; docs tests
<category>/          one component per file, package = folder name
<category>/*_test.go tests beside the component; example_<unit>_test.go compiled doc examples
theme/               tokens, density, type, motion, contrast
icons/               embedded Lucide icons: icons.Must("check")
internal/            ornaments, chart math, diff, highlight, markdown, ansi; internal/snaptest runs snapshot goldens, internal/reports reads MyGo's four reports of a Tester
examples/gallery/    native Gallery; pages_<group>.go per group
docs/components/     NNN-name.md, one page per component
testdata/snapshots/  <os>/<name>-<light|dark>.png, shared by every package
```

Imports point down only; no test checks it. Order: icons, theme · internal · core · display, layout, navigation · input · data, datetime, overlay · chart, code, media · feedback · account, agent, diagram, files, project · chat, devtools, git · finance, messaging · examples. A piece two categories need moves to core or internal.

Gallery categories go to the package of the same name, plural aside, but: Inputs, Choices, Forms, Essentials -> input; Date & Time, Calendar -> datetime; Agent Ops & Motion -> feedback; Charts I, Charts II, Market Charts -> chart; Trading, Markets -> finance; Chat Messages, Chat Input, Chat Sessions -> chat; Terminal & Code -> code; Files & Collaboration -> files; Messaging & Mail -> messaging; Dashboards & Dev Tools -> devtools; Settings & Account -> account.

## Component rules

API:
- Signature: `func Name(value *ui.Signal[T], ..., opts NameOptions) ui.Element`. No context parameter: `c := ui.Current()` inside, only for a window service. Zero `Options` gives the default look. No `map[string]any` config.
- A view runs once: read what changes in a binding, and change structure through `Show`, `For`, `DynamicOn`, `List` and overlays.
- The caller owns the edited signal; for slices and maps it makes `ui.NewSignalFunc`. An edit sets the signal, then calls `root.SetChanged()` once, not when the value is unchanged. A click that ends a mixed state is an edit even if the signal already held the result. `OnChange` does not bubble: around a MyGo input, forward with `inner.OnChange(func() { root.SetChanged() })`. A root that is itself a MyGo base or input reports its own edits: no `SetChanged` for those. An edit the component adds to that root (typing, clearing) calls it.
- The component owns `OnClick`, `OnHover`, `OnPress`, `OnPointerMove`, `ObserveInput`, `Draw` and `DrawOver` of every element it returns: each holds one func, so a caller's would replace it. The action is a required func parameter when it is the component's purpose, else `OnX func(...)` in Options. In examples, tools and docs a test allows them only on a chain from a constructor it names, or on a local variable set once to such a chain.
- Return the root, and another element after it only when the caller needs it for layout or focus, never one made inside `Show`, `For` or `Dynamic`. No polled results. A component whose root is a dialog or a `ui.ToastViewportBase` returns nothing: it reports through `OnAction func(id string)` and `OnClose func()`, for toasts `func(id string)`. `OnClose` hears only a close by the user.
- Options state (`Loading`, `Open`, `Error`, `ReadOnly`, ...) is `func() T`, nil is the zero. Leave out `Disabled` for the whole root: callers chain `.Disabled(v)`. A component that returns nothing keeps it. A component never calls `.Disabled` on the root it returns: `Loading` and `Busy` guard the handler and set `.Busy(v)`, which the caller leaves alone. They go into no `.Disabled` of an inner part either: a part that turns off drops the focus for good. A parameter whose change the v0.8.3 component showed (it animated it, or a demo, test or other component changes it) takes `ui.StringValue`, `ui.FloatValue`, another constraint of `ui/reactive.go`, or `ui.ListValue[T]`, else `func() T`. Names, variants, sizes, icons and fixed choices are plain, read once, unless that holds for them. Unsure: follow it.
- A port adds no option, key, sound or state that v0.8.3 lacks, and drops none. Parameter order and panic texts stay.
- An item type of the library carries an `ID` and takes no key func; a generic `T` takes one.
- Lists take items and a key, as `ui.For` does. No index-only APIs, fixed lists included. A key is an ID that lasts as long as its item, never a label or text. Twin keys, and a key that Go cannot compare or that differs from itself, panic in the binding. An item with a func field never equals itself: `For` goes over its key and signals.
- Fail fast: panic on programmer errors, with component name and caller label; never swallow errors. Checked first in the body: a nil signal, a nil required func or pointer, an invalid required element, an empty required slice, a fixed value outside its domain. Checked in the binding (where a MyGo widget takes the signal itself, in a `ui.Effect`): a followed value, and a caller func's result that feeds an index or a range. A helper that would hang or draw wrong in silence checks too. Never a panic: an option whose nil or zero has a meaning, and runtime data.

Look:
- `core.Use(settings func() Settings, view func())` wraps the view once (nil settings are the zero) and remakes it with `DynamicOn` on density, locale, messages, contrast and text scale, and when a caller's own token set changes a token `ui.Theme` lacks. That closes popups and resets private state, which README must state. A toast's body can outlive `core.Use`, and these getters panic then: read `core.Tokens`, `core.Density` and `core.Msg` in the component's body.
- So metrics are plain values in `Style`: `theme.*` consts, `core.Density().Unit()` / `.ControlHeight()`, `core.FontSize(theme.CaptionSize)` (applies the desktop text scale). Never `BaseStyle`: MyGo scales it by `Spacing` again.
- Light and dark do not remake the view. Colors are `s.Palette` symbols, their `Alpha`, or `s.LightDark` pairs made once per package: `k := core.Tokens()`. Never `Mix` a palette symbol, it blends as black. Contrast and ramps take `core.Resolved()`: a pair's own channels are 0. A test counts the pairs of the full Gallery against MyGo's limit of 224.
- Never branch on `Tokens().Dark`, which is always false: use a pair, `core.Resolved().Dark` in a binding, or `p.Theme().Dark` in `Draw`.
- `s.Palette.Border` is the token `ControlBorder` and `s.Palette.AccentText` is `OnAccent`. The tokens `Border` and `AccentText` are other colors.
- State marks (checked, selected, progress) use `OnAccent` on `Accent`, or `AccentText`, never `Accent` alone on dark surfaces (2.44:1).
- Ornament color only for dividers, corners, panel titles. No gradients, glow, glass or texture.
- The 2 DIP focus ring with 2 DIP gap is MyGo's, set in the theme by `core.Use`. A part that shows the focus itself takes `FocusRing(false)` and draws `p.FocusRing(r, radius)`.
- MyGo dims disabled elements and blocks their input; do not add opacity.
- Shared helpers: `core.IconAction` (borderless icon button; icon and label follow; a toast takes `ToastParts`' own buttons, as only they stop its time while focused), `core.Str` and `core.Num` (read a generic value), `core.Disabled(el)` (whether an element is disabled now, itself or by one around it: a field that confirms as it loses the focus asks it one post later, since turning off takes the focus too), `core.IsNil` (a nil func, signal, memo or async in one), `core.List[T](items)` (reads any `ui.ListValue`), `core.Unique(items, key, name)` (panics on a nil key func, on twin keys and on a key that Go cannot compare or that differs from itself, as NaN does; name is the head of the message, as in `mujica: Select "Plan"`), `core.OverlayStyle` and `core.OverlaySite` (popup look and place), `core.CloseBlocked(anchor, open, blocked, layer)` (makes a popup in `layer` and keeps it closed while its anchor is off or `blocked` holds; the anchor cannot be a `Text` or `RichText`; what turns the anchor off is a signal, a memo or a `Watch` beside the call, never a `Watch` in a `Show`, `For` or `Dynamic` below it), `core.UseTrend(trend, view)` (rise and fall colors, one value per window: call it once, inside `core.Use` and around everything that shows a trend), `internal.RuleDiamond` / `internal.Frame` (ornaments).

Behavior:
- Build on MyGo Bases (`ui.ButtonBase`, `ui.CheckboxBase`, `ui.SelectBase`, ...) or restyled MyGo widgets; a check state derived from other signals is a `ButtonBase` with `Role`, `Checked` and `AccessMixed`; a base that is the root takes `s.Width(s.MaxContent)` where v0.8.3 hugged its content; split panes, tables, trees and menus on `Split`, `Table`, `TreeBase`, `MenuBase`. Never reach into MyGo internals.
- Every field, button and plot has an accessible name.
- One `ui.Animate` per element, with `theme.StateDuration`, or `theme.PopupDuration` for popups. Under Reduce Motion MyGo stops only pose, position and size: `core.Ease()` for state colors and `core.Motion(t)` for other fades switch at once, `core.ColorFade` fades either way: use it where v0.8.3 did, the other two where v0.8.3 dropped the fade. Only a `Draw` with its own clock asks `p.ReduceMotion()`.
- `Draw` peeks; an `Effect` reads the same signals and calls `Repaint`; none is needed where MyGo's own layout repaints on that change, as `ui.Split` does with its size. An element that draws its own focus needs none; a part that draws another element's focus does. Geometry in `Draw` comes from `r` and `LayoutBounds`, never from `c.Direction()` or a spacing computed again.
- Cancel `c.After` in `ui.OnCleanup`. Time is `c.Now()` or `p.Now()`, never `time.Now`. Randomness is seeded. Demos too.
- `DialogBase` and `PopoverBase` close on Escape and an outside press and give the focus back to the opener; content takes it with `.AutoFocus()`. Content is made anew on each opening: state that must last lives outside.
- An `ui.Element` lasts as long as its node; handlers may keep it. The absent element is `ui.Element{}`; test it with `.Valid()`. Goroutines reach the UI only through `c.Post`.
- `OnKey` returns true only for keys it takes. Lone modifiers arrive as `ui.KeyUnknown`; taking one keeps Alt from the menu bar.
- Copy shown by a component comes from `core.Msg(key)`; business copy comes from the caller.
- Log state transitions in composites with `slog.Debug("mujica: <component> <event>", ...)`, in the handler. Never log passwords.
- Files under 500 lines. Comments: one line, only when needed. No `TODO(mygo 1.0)`, no dead code, no old and new form side by side.

Diagram:
- `diagram` walks pele-go's SVG into paths and text once (`parse`), with Mujica's tokens for Pele's (`tokens`). An element, attribute, transform or Pele token (`--_*`, `--pele-*`) the walker does not know is an error, never a guess, fallback or not: add it when pele-go moves. `testdata/corpus.json` holds Mermaid's documentation examples for all 33 types.
- Pele passes a diagram's own `style` values through, and the walker reads them as a CSS user agent of this subset: colors as hex, names, `rgb()`, `hsl()` in degrees, `color-mix(in srgb)` and `var()`; opacity as a number or a percentage; lengths in px, pt, pc, in, cm, mm, q, em and rem; font-size keywords and percentages. A style beats an attribute, a later declaration an earlier one, em reads the element's final font size, and `var()` resolves in one place (`plain`, and `color` for colors). A value outside the subset (`calc()`, `inherit`, other units and color spaces) drops as CSS drops an invalid one and leaves the earlier value.
- `diagram.Mermaid` keeps its scene and renders again only when the source, the tokens or the font size changes. A source Pele rejects shows `feedback.Alert` with Pele's message, as given, after its line and column; nothing panics on a diagram's text. Its log holds byte counts, sizes and Pele's code, line and column, never the source.

## Tests

- `ui.NewTester` drives click, keys, typing. Assert values, not existence. The clock is virtual and starts in 1970: `tt.Advance(d)` and `tt.Now()`, never `time.Sleep`. After a test sets a signal it calls `tt.Frame()`.
- Output with `[no tests to run]` is a failure, though Go exits 0: run one package a call. A table test with `t.Run` counts the cases that ran and fails at zero.
- Every value-bound component: one test edits as a user and asserts the caller's `OnChange`; one sets the signal from outside and asserts the new look.
- `tt.Untracked`, `OwnedWrites`, `StaticEffects` and `StoreWrites` stay empty: `snaptest.Clean(t, tt)` checks them.
- Until V34 a file not ported waits behind the tag `mujica_old`: delete the tag line and the blank line after it once it is ported.
- Every component: one `snapshot(t, name, w, h, view)` call (light and dark; each package wraps `internal/snaptest`). `snaptest.Open` opens a view in `core.Use` and checks the four reports as the test ends. Refresh with `go test -run <Name> ./<category> -update`: the flag is the test's own, so it goes after the package.
- `tt.Click(label)` returns an error when something covers the label's center: click it with `tt.Find` and `tt.ClickAt`. On a disabled element it returns nil and does nothing.
- A snapshot is taken 400 ms after its input (`settle` in `internal/snaptest`): MyGo fades colors under Reduce Motion too, and the caret blinks off at 530 ms.
- Goldens are kept per OS; `darwin` and `linux` are committed, `windows` is not yet. A change in pixels is refreshed on all. A MyGo upgrade moves path edges and rounding: refresh every golden with `-update` and review what changed before committing.
- Before reporting done: `gofmt`, `go vet ./...`, `go test -timeout 60m ./<category>`, `go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.15 vet <dir>` (it skips tests), the `silent` linter, the owned-func check; before and after pictures looked at.

## Gallery page

Each component adds one `page` to its group slice in `examples/gallery/pages_<group>.go`: ID, Name, ZhName, Category, Demo, Code, Keys. `go run ./tools/site` (docs site) reads the first four by regular expression: write string literals, or a constant for Category. Demo state is signals made in the demo. Demos call `log` for every event. The first Go block of a docs page holds code and stays, line by line and in order, comments aside, inside a compiled Example.

## Review

Each TASKS.md item is reviewed in the Herdr pane `mygo-reviewer` (Codex, read-only), at most 3 rounds. After a third FAIL the item is marked `[!]` with what is unsolved.
