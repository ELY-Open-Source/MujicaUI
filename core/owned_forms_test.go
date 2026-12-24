package core

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// ownedSeven repeats the names, so that none leaves unseen.
var ownedSeven = strings.Fields("OnClick OnHover OnPress OnPointerMove ObserveInput Draw DrawOver")

// MADE is an element; every form reports a component's.
var ownedForms = []struct {
	name, decls, body string
	fine              bool // when a listed constructor made it
}{
	{"chain", "", "MADE.Label(\"a\").Disabled(off).OnClick(fn)", true},
	{"parentheses", "", "((MADE).Label(\"a\")).OnClick(fn)", true},
	{"method with a type argument", "", "MADE.Selected[bool](off).OnClick(fn)", true},
	{"deferred call", "", "defer MADE.OnClick(fn)", true},
	{"inside a container", "", "ui.Row().Children(func() { MADE.OnClick(fn) })", true},
	{"variable", "", "b := MADE\nb.OnClick(fn)", true},
	{"variable with a type", "", "var b ui.Element = MADE\nb.OnClick(fn)", true},
	{"variable in parentheses", "", "b := (MADE)\n(b).Label(\"a\").OnClick(fn)", true},
	{"variable in an if", "", "if b := MADE.Label(\"a\"); b.Valid() {\n\tb.OnClick(fn)\n}", true},
	{"variable of a pair", "", "a, b := ui.Row(), MADE\na.Focus()\nb.OnClick(fn)", true},
	{"variable assigned later", "", "var b ui.Element\nb = MADE\nb.OnClick(fn)", true},
	{"variable assigned in a closure", "", "var b ui.Element\nui.Row().Children(func() { b = MADE })\nb.OnClick(fn)", true},
	{"variable used in a closure", "", "b := MADE\nui.Row().Children(func() { b.OnClick(fn) })", true},
	{"variable in a closure", "", "ui.Row().Children(func() {\n\tb := MADE\n\tb.OnClick(fn)\n})", true},
	{"helper of the foundation", "", "PRESS(MADE.Label(\"a\")).Label(\"b\").OnClick(fn)", true},
	{"helper around a helper", "", "PRESS(PRESS(MADE)).OnClick(fn)", true},
	{"helper around a variable", "", "b := MADE\nPRESS(b).OnClick(fn)", true},
	{"helper in a variable", "", "b := PRESS(MADE)\nb.OnClick(fn)", true},

	{"variable of a variable", "", "a := MADE\nb := a.Label(\"a\")\nb.OnClick(fn)", false},
	{"variable of itself", "", "var b ui.Element\nb = b.Label(\"a\")\nb.OnClick(fn)\nMADE.Focus()", false},
	{"variable never set", "", "var b ui.Element\nb.OnClick(fn)\nMADE.Focus()", false},
	{"variable set twice", "", "b := ui.Box()\nb = MADE\nb.OnClick(fn)", false},
	{"variable set again later", "", "b := ui.Box()\nb.OnClick(fn)\nb = MADE", false},
	{"variable set again in a closure", "", "b := ui.Box()\nui.Row().Children(func() { b = MADE })\nb.OnClick(fn)", false},
	{"variable set again in parentheses", "", "b := ui.Box()\n(b) = MADE\nb.OnClick(fn)", false},
	{"variable set again beside another", "", "b := ui.Box()\na, b := ui.Row(), MADE\na.Focus()\nb.OnClick(fn)", false},
	{"variable set again by a range", "", "b := ui.Box()\nfor _, b = range []ui.Element{MADE} {\n}\nb.OnClick(fn)", false},
	{"variable set again by a range's key", "func seq(yield func(ui.Element) bool) { yield(MADE) }\n", "b := ui.Box()\nfor b = range seq {\n}\nb.OnClick(fn)", false},
	{"variable whose address is taken", "", "b := ui.Box()\nset(&b)\nb.OnClick(fn)\nMADE.Focus()", false},
	{"variable whose address is taken in parentheses", "", "b := ui.Box()\np := &(b)\n*p = MADE\nb.OnClick(fn)", false},
	{"variable set through a pointer", "", "var b ui.Element\np := &b\n*p = MADE\nb.OnClick(fn)", false},
	{"variable of the package", "var kept = MADE\n", "kept.OnClick(fn)", false},
	{"variable of the package, set in a func", "var kept ui.Element\n", "kept = MADE\nkept.OnClick(fn)", false},
	{"variable of a range", "", "for _, b := range []ui.Element{MADE} {\n\tb.OnClick(fn)\n}", false},
	{"variable of a map's entry", "", "all := map[string]ui.Element{\"a\": MADE}\nif b, ok := all[\"a\"]; ok {\n\tb.OnClick(fn)\n}", false},
	{"variable of a type switch", "", "var v any = MADE\nswitch b := v.(type) {\ncase ui.Element:\n\tb.OnClick(fn)\n}", false},
	{"pointer", "", "b := MADE\np := &b\np.OnClick(fn)", false},
	{"what a pointer points to", "", "p := new(ui.Element)\n*p = MADE\n(*p).OnClick(fn)", false},

	{"parameter", "func wire(b ui.Element) { b.OnClick(nil) }\n", "wire(MADE)", false},
	{"parameter set once", "func wire(b ui.Element) {\n\tb = ui.Box()\n\tb.OnClick(nil)\n}\n", "wire(MADE)", false},
	{"parameters", "func wire(all ...ui.Element) { all[0].OnClick(nil) }\n", "wire(MADE)", false},
	{"parameter of a closure", "", "func(b ui.Element) { b.OnClick(fn) }(MADE)", false},
	{"named result", "func mk() (b ui.Element) {\n\tb = MADE\n\tb.OnClick(nil)\n\treturn\n}\n", "mk()", false},

	{"field", "type bar struct{ save ui.Element }\n", "d := bar{save: MADE}\nd.save.OnClick(fn)", false},
	{"field assigned", "type bar struct{ save ui.Element }\n", "var d bar\nd.save = MADE\nd.save.OnClick(fn)", false},
	{"field of a literal", "type bar struct{ save ui.Element }\n", "bar{MADE}.save.OnClick(fn)", false},
	{"field of the same name in another type", "type toolbar struct{ save ui.Element }\ntype dialog struct{ save ui.Element }\n",
		"t, d := toolbar{MADE}, dialog{ui.Box()}\nt.save.Focus()\nd.save.OnClick(fn)", false},
	{"field of a type that embeds itself", "type Node struct{ *Node }\n", "var n Node\nn.Node.OnClick(fn)\nMADE.Focus()", false},
	{"type that embeds itself", "type Node struct{ *Node }\n", "var n Node\nn.OnClick(fn)\nMADE.Focus()", false},
	{"list's element", "", "MADE.Element.OnClick(fn)", false},
	{"embedded field", "type part struct{ ui.Element }\n", "d := part{MADE}\nd.OnClick(fn)", false},
	{"embedded field of a literal", "type part struct{ ui.Element }\n", "part{MADE}.OnClick(fn)", false},

	{"index of a slice", "", "all := []ui.Element{MADE}\nall[0].OnClick(fn)", false},
	{"index of a literal", "", "[]ui.Element{MADE}[0].OnClick(fn)", false},
	{"index of an array", "", "var all [1]ui.Element\nall[0] = MADE\nall[0].OnClick(fn)", false},
	{"index of a map", "", "all := map[string]ui.Element{}\nall[\"a\"] = MADE\nall[\"a\"].OnClick(fn)", false},
	{"index of an append", "", "append([]ui.Element{}, MADE)[0].OnClick(fn)", false},

	{"helper's result", "func mk() ui.Element { return MADE }\n", "mk().OnClick(fn)", false},
	{"helper's result in a variable", "func mk() ui.Element { return MADE }\n", "b := mk().Label(\"a\")\nb.OnClick(fn)", false},
	{"generic helper's result", "func mk[T any](v T) ui.Element { return MADE }\n", "mk[int](1).OnClick(fn)", false},
	{"first of two results", "func pair() (a, b ui.Element) { return ui.Row(), MADE }\n", "a, b := pair()\na.OnClick(fn)\nb.Focus()", false},
	{"second of two results", "func pair() (a, b ui.Element) { return ui.Row(), MADE }\n", "a, b := pair()\na.Focus()\nb.OnClick(fn)", false},
	{"wrap of a component, then of a box", "func wrap(b ui.Element) ui.Element { return b.Label(\"a\") }\n",
		"wrap(MADE)\nwrap(ui.Box()).OnClick(fn)", false},
	{"method's result", "type bar struct{}\nfunc (bar) save() ui.Element { return MADE }\n", "var d bar\nd.save().OnClick(fn)", false},
	{"closure's result", "", "mk := func() ui.Element { return MADE }\nmk().OnClick(fn)", false},
	{"closure called at once", "", "func() ui.Element { return MADE }().OnClick(fn)", false},
	{"closure of a map", "", "all := map[string]func() ui.Element{\"a\": func() ui.Element { return MADE }}\nall[\"a\"]().OnClick(fn)", false},
	{"ui.Untrack", "", "ui.Untrack(func() ui.Element { return MADE }).OnClick(fn)", false},
	{"ui.Untrack in a variable", "", "b := ui.Untrack(func() ui.Element { return MADE })\nb.OnClick(fn)", false},
	{"ui.NewSignal", "", "ui.NewSignal(MADE).Peek().OnClick(fn)", false},
	{"ui.NewMemo", "", "ui.NewMemo(func() ui.Element { return MADE }).Get().OnClick(fn)", false},

	{"type asserted", "", "var v any = MADE\nv.(ui.Element).OnClick(fn)", false},
	{"type converted", "type own ui.Element\n", "own(MADE).OnClick(fn)", false},
	{"method value", "", "on := MADE.OnClick\non(fn)", false},
	{"method value of a variable", "", "b := MADE\non := b.OnClick\non(fn)", false},
	{"method value handed on", "func wire(on func(func()) ui.Element) { on(nil) }\n", "wire(MADE.OnClick)", false},
	{"method of MyGo's type", "", "ui.Element.OnClick(MADE, fn)", false},
	{"method of an own type", "type own = ui.Element\n", "own.OnClick(MADE, fn)", false},
	{"method of a type declared inside", "", "type own = ui.Element\nown.OnClick(MADE, fn)", false},
	{"method of a type's pointer", "", "(*ui.Element).OnClick(new(MADE), fn)", false},
	{"method of a generic type", "type own[T any] = ui.Element\n", "own[int].OnClick(MADE, fn)", false},
	{"method of a struct type", "", "struct{ ui.Element }.OnClick(struct{ ui.Element }{MADE}, fn)", false},
	{"method of an interface type", "", "interface{ OnClick(func()) ui.Element }.OnClick(MADE, fn)", false},
}

// ownedNames are cases of names; COMPONENT makes a component's element.
var ownedNames = []struct {
	name, imports, decls, body string
	reports                    int
}{
	{"ui by another name", "import el \"github.com/egoist/mygo/ui\"\n", "", "el.Box().OnClick(fn)", 0},
	{"ui by another name, an unlisted func", "import el \"github.com/egoist/mygo/ui\"\n", "", "el.Untrack(mk).OnClick(fn)", 1},
	{"another package named ui", "import ui \"MODULE/input\"\n", "", "ui.Box().OnClick(fn)", 1},
	{"another module's package named ui", "import \"example.com/other/ui\"\n", "", "ui.Box().OnClick(fn)", 1},
	{"variable named ui", "", "type shelf struct{}\nfunc (shelf) Box() ui.Element { return COMPONENT }\n",
		"var ui shelf\nui.Box().OnClick(fn)", 1},
	{"parameter named ui", "", "type shelf struct{}\nfunc (shelf) Box() ui.Element { return COMPONENT }\n",
		"func(ui shelf) { ui.Box().OnClick(fn) }(shelf{})", 1},
	{"component of the same name inside", "", "", "b := ui.Box()\nfunc() {\n\tb := COMPONENT\n\tb.Focus()\n}()\nb.OnClick(fn)", 0},
	{"box of the same name inside", "", "", "b := COMPONENT\nfunc() {\n\tb := ui.Box()\n\tb.OnClick(fn)\n}()\nb.Focus()", 0},
	{"around a component", "", "", "ui.Row().Children(func() { COMPONENT }).OnClick(fn)", 0},
	{"handed in", "", "", "COMPONENT.Label(\"a\").OnChange(fn)", 0},
	{"func set in options", "", "", "var o options\no.OnClick = fn\no.Draw, o.OnHover = nil, nil", 0},
	{"func set in options, in parentheses", "", "", "var o options\n(o.OnClick) = fn", 0},
	{"funcs in parentheses", "", "", "(ui.Box().OnClick)(fn)\n(ui.Text)[string](\"a\").OnClick(fn)", 0},
	{"helper of the foundation around nothing", "", "", "PRESS().OnClick(fn)", 1},
	{"method of the foundation's type", "", "", "core.El.OnClick(COMPONENT, fn)", 1},
	{"method of another module's type", "import (\n\t\"example.com/other\"\n\t\"MODULE/input\"\n)\n", "", "other.El.OnClick(COMPONENT, fn)", 1},
	{"axis with a plot, or nothing", "", "", "x := axis()\nx.Draw(p, plot)\n(x).Draw(p, plot)\naxis().Draw(p, plot, 1, 2)\nx.Draw()", 0},
	{"func of another package", "import \"image/draw\"\n", "", "draw.Draw(a)\nuse(draw.Draw)", 0},
	{"constructor of the foundation", "", "", "CARD.Label(\"a\").OnClick(fn)\nb := CARD\nb.Draw(nil)", 0},
	{"element that another func hands out", "", "", "ui.Tabs(at, \"a\").Choice(0).OnClick(fn)", 1},
	{"element that draws itself", "", "", "ui.Image(photo).Draw(nil)", 1},
	{"both of two", "", "", "a, b := COMPONENT, COMPONENT\na.OnClick(fn)\nb.OnHover(nil)", 2},
}

// TestOwnedForms tries a component, then free elements, in each form.
func TestOwnedForms(t *testing.T) {
	const uses = "import (\n\t\"github.com/egoist/mygo/ui\"\n\t\"" + ownedModule + "core\"\n\t\"" + ownedModule + "input\"\n)\n"
	ran := 0
	check := func(name, imports, decls, body, made string, reports int) {
		fill := strings.NewReplacer("MADE", made, "COMPONENT", "input.Button(\"Save\", nil)", "PRESS", "core.DatetimeField", "CARD", "core.DatetimeError(\"a\")", "MODULE/", ownedModule)
		if imports == "" {
			imports = uses
		}
		t.Run(name, func(t *testing.T) {
			ran++
			bad, _, _ := ownedSweep(nil, map[string]string{
				"x/a.go": "package main\n" + fill.Replace(imports+"func demo(fn func()) {\n"+body+"\n}\n"),
				"x/b.go": "package main\n" + uses + "func undo() { input.Button(\"Undo\", nil) }\n" + fill.Replace(decls),
			})
			for _, b := range bad {
				if !strings.HasSuffix(b, " set on what no listed constructor made") {
					t.Errorf("other fault: %s", b)
				}
			}
			if len(bad) != reports {
				t.Errorf("found %q, want %d", bad, reports)
			}
		})
	}
	for _, f := range ownedForms {
		check(f.name, "", f.decls, f.body, "input.Button(\"Save\", nil)", 1)
		free := 1
		if f.fine {
			free = 0
		}
		check(f.name+" of a free element", "", f.decls, f.body, "ui.Box()", free)
	}
	for _, f := range ownedNames {
		check(f.name, f.imports, f.decls, f.body, "", f.reports)
	}
	for from, names := range ownedMakers {
		short := from[strings.LastIndex(from, "/")+1:]
		for _, name := range names {
			check("free "+short+"."+name, "", "", short+"."+name+"().Label(\"a\").OnClick(fn)", "", 0)
		}
	}
	for _, name := range ownedSeven {
		check(name+" on a component", "", "", "COMPONENT."+name+"(nil)", "", 1)
		check(name+" on a box", "", "", "ui.Box()."+name+"(nil)", "", 0)
	}
	if ran == 0 {
		t.Error("no case ran")
	}
}

// ownedListFault tells why fn may not stand on a list.
func ownedListFault(fn *ast.FuncDecl, given bool) string {
	if fn == nil {
		return "is gone"
	}
	element := func(l *ast.FieldList) bool {
		return l.NumFields() > 0 && strings.TrimPrefix(types.ExprString(l.List[0].Type), "ui.") == "Element"
	}
	sets := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok && ownedFuncs[sel.Sel.Name] {
			sets = true
		}
		return true
	})
	switch {
	case !element(fn.Type.Results) || fn.Type.Results.NumFields() > 1:
		return "returns other than one element"
	case given && !element(fn.Type.Params):
		return "takes no element first"
	case sets:
		return "sets one of the seven itself"
	}
	return ""
}

func TestOwnedListFault(t *testing.T) {
	const other, first, sets = "returns other than one element", "takes no element first", "sets one of the seven itself"
	for _, c := range []struct {
		src   string
		given bool
		want  string
	}{
		{"func F(n int) ui.Element { return ui.Box() }", false, ""},
		{"func F(el ui.Element, n int) ui.Element { return el }", true, ""},
		{"func F() {}", false, other},
		{"func F() (ui.Element, bool) { return ui.Box(), true }", false, other},
		{"func F() (a, b ui.Element) { return }", false, other},
		{"func F() ui.Element { return ui.Box() }", true, first},
		{"func F(n int, el ui.Element) ui.Element { return el }", true, first},
		{"func F() ui.Element { return ui.Box().Draw(nil) }", false, sets},
		{"func F(el ui.Element) ui.Element { return el.OnClick(nil) }", true, sets},
		{"func OnClick(el ui.Element) ui.Element { return el.OnClick(nil) }", true, sets},
	} {
		f, err := parser.ParseFile(token.NewFileSet(), "a.go", "package a\n"+c.src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		if got := ownedListFault(f.Decls[0].(*ast.FuncDecl), c.given); got != c.want {
			t.Errorf("%s, given %v: %q, want %q", c.src, c.given, got, c.want)
		}
	}
}

// ownedListSource maps a folder's funcs, and Element's methods, by name.
func ownedListSource(t *testing.T, dir string) map[string]*ast.FuncDecl {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	funcs := map[string]*ast.FuncDecl{}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			switch {
			case ok && fn.Recv == nil:
				funcs[fn.Name.Name] = fn
			case ok && types.ExprString(fn.Recv.List[0].Type) == "Element":
				funcs["Element."+fn.Name.Name] = fn
			}
		}
	}
	return funcs
}

// TestOwnedListedFuncs catches a listed func that was renamed or changed.
func TestOwnedListedFuncs(t *testing.T) {
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/egoist/mygo").Output()
	if err != nil {
		t.Fatal(err)
	}
	sources := map[string]map[string]*ast.FuncDecl{
		ownedUI:              ownedListSource(t, filepath.Join(strings.TrimSpace(string(out)), "ui")),
		ownedModule + "core": ownedListSource(t, "."),
	}
	for _, name := range ownedSeven {
		if sources[ownedUI]["Element."+name] == nil {
			t.Errorf("ui.Element has no %s", name)
		}
	}
	for _, l := range []struct {
		names map[string][]string
		given bool
	}{{ownedMakers, false}, {ownedPassers, true}} {
		for from, names := range l.names {
			for _, name := range names {
				if fault := ownedListFault(sources[from][name], l.given); fault != "" {
					t.Errorf("%s.%s %s", from, name, fault)
				}
			}
		}
	}
	for from, names := range map[string]string{ownedUI: "Untrack List Tabs NewSignal Show Gone", ownedModule + "core": "IconAction DatetimeTrigger Spinner Gone"} {
		for _, name := range strings.Fields(names) {
			if ownedListFault(sources[from][name], false) == "" {
				t.Errorf("%s.%s could stand on the list", from, name)
			}
		}
	}
}
