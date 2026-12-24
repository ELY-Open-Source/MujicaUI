package core

import (
	"strings"
	"testing"
)

// ownedDemo is a Gallery file with body inside a func.
func ownedDemo(body string) string {
	return ownedFile("func demo(fn func()) {\n" + body + "\n}\n")
}

func ownedFile(body string) string {
	src := "package main\nimport \"github.com/egoist/mygo/ui\"\n"
	for _, name := range []string{"chart", "core", "input"} {
		src += "import \"" + ownedModule + name + "\"\n"
	}
	return src + body
}

func TestOwnedCases(t *testing.T) {
	dirs := ownedDirs(map[string]string{"../input/a.go": "", "../core/a.go": "", "../chart/a.go": ""})
	const save, blind = `input.Button("Save", fn)`, "read no call of a component"
	type ownedCase struct{ name, file, src, want string }
	demo := func(name, body, want string) ownedCase { return ownedCase{name, "a.go", ownedDemo(body), want} }
	cases := []ownedCase{
		demo("handed in", save+`.Label("a").OnChange(fn)`, ""),
		demo("core's button", `core.IconAction(icon, "a", fn).OnClick(fn)`, "a.go:7: OnClick set"),
		demo("core's button in a variable", "b := core.IconAction(icon, \"a\", fn)\nb.OnHover(fn)", "a.go:8: OnHover set"),
		demo("core's trigger", `core.DatetimeTrigger("a", "b", "c", fn).OnClick(fn)`, "a.go:7: OnClick set"),
		demo("core's spinner", `core.Spinner(o).Draw(fn)`, "a.go:7: Draw set"),
		demo("core's field", save+`; core.DatetimeField(ui.Row(), nil, nil).OnClick(fn)`, ""),
		demo("a part that draws", save+`; x := chart.ChartAxis(); x.Draw(p, plot); chart.ChartAxis().Draw(p, plot)`, ""),
		demo("a func in options", save+`; o := input.SearchOptions{}; o.OnClick = fn`, ""),
		demo("after properties", save+".Label(\"a\").\nDisabled(off).OnClick(fn)", "a.go:8: OnClick set"),
		{"renamed import", "a.go", "package main\nimport in \"" + ownedModule + "input\"\nfunc f() { in.Button(\"a\", fn).OnClick(fn) }\n", "a.go:3: OnClick set"},
		{"snippet", "a.md", "# A\n\n```go\n" + save + "\nrow := ui.Row()\nrow.OnClick(fn)\n```\n", ""},
		{"chained in a snippet", "a.md", "# A\n\n```go\n" + save + ".OnClick(fn)\n```\n", "a.md:4: OnClick set"},
		{"a snippet's unknown name", "a.md", "```go\n" + save + "\nroot.OnClick(fn)\n```\n", "a.md:3: OnClick set"},
		{"a snippet's unknown name with two arguments", "a.md", "```go\n" + save + "\nown.OnClick(b, fn)\n```\n", "a.md:3: OnClick set"},
		{"a snippet's variable named like a package", "a.md", "```go\n" + save + "\ninput.OnClick(fn)\n```\n", "a.md:3: OnClick set"},
		{"chained in the second block", "a.md", "```go\n" + save + "\n```\n\n```go\nfunc f() {\n" + save + ".OnClick(fn)\n}\n```\n", "a.md:7: OnClick set"},
		{"chained in a program", "a.md", "```go\n" + ownedDemo(save+".OnClick(fn)") + "```\n", "a.md:8: OnClick set"},
		{"broken block", "a.md", "```go\n" + save + "\n```\n```go\nx := (\n```\n", "a.md:7:1: expected"},
		{"open block", "a.md", "```go\n" + save + "\n```\n```go\nx()\n", "a.md: 1 of 2 Go blocks end"},
		{"broken file", "a.go", "package\n", blind},
		{"no component", "a.go", ownedDemo("ui.Box()"), blind},
		{"packages that make no element", "a.go", "package main\nimport (\n\"" + ownedModule + "icons\"\n\"" + ownedModule + "internal\"\n\"" + ownedModule + "theme\"\n)\n" +
			"var a, b, c = icons.Must(\"x\"), internal.Frame, theme.Light()\n", blind},
		{"no Go", "a.md", "# A\n", blind},
		{"behind the tag", "a.go", oldTag + "\n" + ownedDemo(save+".OnClick(fn)"), blind},
	}
	ran := 0
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ran++
			bad, _, waiting := ownedSweep(dirs, map[string]string{c.file: c.src})
			if got := strings.Join(bad, "\n"); c.want == "" && got != "" || !strings.Contains(got, c.want) || c.want != blind && len(bad) > 1 {
				t.Errorf("got %q, want %q", got, c.want)
			}
			if tagged := strings.HasPrefix(c.src, oldTag); tagged != (waiting == 1) {
				t.Errorf("%d waiting", waiting)
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
	if len(ownedFuncs) != 7 {
		t.Errorf("%d owned funcs, want 7", len(ownedFuncs))
	}
}

// TestOwnedPackagesApart gives axis and demo another meaning in each package.
func TestOwnedPackagesApart(t *testing.T) {
	main := ownedDemo("b := ui.Box()\nb.OnClick(fn)\naxis.Draw(p, plot)") + "var axis = chart.ChartAxis()\n"
	bad, _, _ := ownedSweep(nil, map[string]string{
		"x/a.go": main, "x/a_test.go": strings.Replace(main, "package main", "package main_test", 1),
		"y/a.go": ownedDemo("axis.OnClick(input.Button(\"Save\", fn), fn)") + "type axis = ui.Element\n",
	})
	if len(bad) != 1 || !strings.HasPrefix(bad[0], "y/a.go:7: OnClick set") {
		t.Errorf("found %q, want the one in y", bad)
	}
}
