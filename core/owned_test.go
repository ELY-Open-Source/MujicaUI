package core

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

const (
	ownedModule = "github.com/ELY-Open-Source/MujicaUI/"
	ownedUI     = "github.com/egoist/mygo/ui"
)

// ownedFuncs hold one func each, which the component sets.
var ownedFuncs = map[string]bool{"OnClick": true, "OnHover": true, "OnPress": true, "OnPointerMove": true, "ObserveInput": true, "Draw": true, "DrawOver": true}

// ownedMakers return a new element with none of ownedFuncs set.
var ownedMakers = map[string][]string{
	ownedUI: strings.Fields("Box Row Column ZStack Spacer ScrollView Button PrimaryButton ButtonBase Text Textf RichText Spans " +
		"Badge Form Fieldset RadioGroup Themed"),
	ownedModule + "core": {"DatetimeError"},
}

// ownedPassers return the element they are given first.
var ownedPassers = map[string][]string{ownedModule + "core": {"DatetimeField"}}

// ownedPlain packages make no element.
var ownedPlain = []string{"icons", "internal", "theme"}

// ownedDirs lists the packages of the module's files.
func ownedDirs(files map[string]string) map[string]bool {
	dirs := map[string]bool{}
	for name := range files {
		dirs[path.Base(path.Dir(filepath.ToSlash(name)))] = true
	}
	return dirs
}

// checkOwned wants ownedFuncs set only where a maker's chain shows.
func checkOwned(fset *token.FileSet, dirs map[string]bool, files []*ast.File) (bad []string, calls int) {
	c := newOwnedChains(fset, dirs, files)
	for _, f := range files {
		called, fields := map[ast.Expr]*ast.CallExpr{}, map[ast.Expr]bool{}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				for _, to := range n.Lhs {
					fields[ast.Unparen(to)] = true
				}
			case *ast.CallExpr:
				called[ownedCallee(n)] = n
			case *ast.SelectorExpr:
				if dir, ok := strings.CutPrefix(c.packageOf(n.X), ownedModule); ok && !slices.Contains(ownedPlain, dir) {
					calls++
				}
				if ownedFuncs[n.Sel.Name] && !fields[n] && !c.allows(n, called[n]) {
					at := fset.Position(n.Sel.Pos())
					bad = append(bad, fmt.Sprintf("%s:%d: %s set on what no listed constructor made", at.Filename, at.Line, n.Sel.Name))
				}
			}
			return true
		})
	}
	return bad, calls
}

// ownedChains knows a package's names and its local variables' values.
type ownedChains struct {
	// dirs are the module's packages.
	dirs  map[string]bool
	pkg   *types.Package
	info  types.Info
	given map[types.Object][]ast.Expr
}

func newOwnedChains(fset *token.FileSet, dirs map[string]bool, files []*ast.File) *ownedChains {
	c := &ownedChains{dirs: dirs, given: map[types.Object][]ast.Expr{},
		info: types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}}
	// Imports are not loaded, so type errors are expected.
	conf := types.Config{Error: func(error) {}}
	c.pkg, _ = conf.Check("owned", fset, files, &c.info)
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				for i, to := range n.Lhs {
					c.give(to, n.Rhs, i)
				}
			case *ast.ValueSpec:
				for i, to := range n.Names {
					if n.Values != nil {
						c.give(to, n.Values, i)
					}
				}
			case *ast.RangeStmt:
				c.give(n.Key, nil, 0)
				c.give(n.Value, nil, 0)
			case *ast.UnaryExpr:
				// An element takes no operator but &.
				c.give(n.X, nil, 0)
			}
			return true
		})
	}
	return c
}

// give notes that to takes the ith value, if known.
func (c *ownedChains) give(to ast.Expr, values []ast.Expr, i int) {
	id, _ := ast.Unparen(to).(*ast.Ident)
	if id == nil {
		return
	}
	if v, ok := c.object(id).(*types.Var); ok && v.Kind() == types.LocalVar {
		var value ast.Expr
		if i < len(values) {
			value = values[i]
		}
		c.given[v] = append(c.given[v], value)
	}
}

// allows judges one of ownedFuncs; call is nil without one.
func (c *ownedChains) allows(sel *ast.SelectorExpr, call *ast.CallExpr) bool {
	from := c.packageOf(sel.X)
	switch {
	case from != "":
		// Only other modules have such funcs, as image/draw's Draw.
		return !strings.HasPrefix(from, ownedModule)
	case call == nil:
		return false
	case len(call.Args) != 1 && c.isValue(sel.X):
		return true // no Element method: a chart's axis takes two
	}
	maker := c.maker(sel.X)
	return maker != nil && slices.Contains(ownedMakers[c.packageOf(maker.X)], maker.Sel.Name)
}

// maker is the package's func that began e's chain.
func (c *ownedChains) maker(e ast.Expr) *ast.SelectorExpr {
	e = c.root(e)
	if id, ok := e.(*ast.Ident); ok {
		if values := c.given[c.object(id)]; len(values) == 1 {
			e = c.root(values[0])
		}
	}
	if call, ok := e.(*ast.CallExpr); ok {
		sel, _ := ownedCallee(call).(*ast.SelectorExpr)
		return sel
	}
	return nil
}

// root drops a chain's methods and the passers around it.
func (c *ownedChains) root(e ast.Expr) ast.Expr {
	for {
		e = ast.Unparen(e)
		call, ok := e.(*ast.CallExpr)
		if !ok {
			return e
		}
		sel, ok := ownedCallee(call).(*ast.SelectorExpr)
		if !ok {
			return e
		}
		from := c.packageOf(sel.X)
		switch {
		case from == "":
			e = sel.X
		case slices.Contains(ownedPassers[from], sel.Sel.Name) && len(call.Args) > 0:
			e = call.Args[0]
		default:
			return e
		}
	}
}

// isValue tells a variable or a call from a type.
func (c *ownedChains) isValue(e ast.Expr) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.CallExpr:
		return true
	case *ast.Ident:
		_, ok := c.object(e).(*types.Var)
		return ok
	}
	return false
}

// object is what id names, nil if nothing declares it.
func (c *ownedChains) object(id *ast.Ident) types.Object {
	o := c.info.ObjectOf(id)
	if o == nil {
		// go/types may leave the variable of a range unresolved.
		_, o = c.pkg.Scope().Innermost(id.Pos()).LookupParent(id.Name, id.Pos())
	}
	return o
}

// packageOf is the import path that e names, or "".
func (c *ownedChains) packageOf(e ast.Expr) string {
	id, ok := e.(*ast.Ident)
	if !ok {
		return ""
	}
	switch o := c.object(id).(type) {
	case *types.PkgName:
		return o.Imported().Path()
	case nil: // a document's block may leave its imports out
		if c.dirs[id.Name] {
			return ownedModule + id.Name
		}
		if id.Name == "ui" {
			return ownedUI
		}
	}
	return ""
}

// ownedCallee drops parentheses and a type argument.
func ownedCallee(call *ast.CallExpr) ast.Expr {
	fn := ast.Unparen(call.Fun)
	if t, ok := fn.(*ast.IndexExpr); ok {
		return ast.Unparen(t.X)
	}
	return fn
}
