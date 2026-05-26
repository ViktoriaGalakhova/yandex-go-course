package testifycheck

import (
	"go/ast"
	"go/types"
	"path"

	"golang.org/x/tools/go/analysis"
)

var Analyzer = &analysis.Analyzer{
	Name: "testifycheck",
	Doc:  "reports suboptimal testify nil assertions for errors",
	Run:  run,
}

var replacementByFunc = map[string]string{
	"Nil":     "NoError",
	"NotNil":  "Error",
	"Nilf":    "NoErrorf",
	"NotNilf": "Errorf",
}

var targetPkgs = map[string]struct{}{
	"github.com/stretchr/testify/require": {},
	"github.com/stretchr/testify/assert":  {},
}

func run(pass *analysis.Pass) (interface{}, error) {
	errTypeObj := types.Universe.Lookup("error")
	if errTypeObj == nil {
		return nil, nil
	}
	errorType := errTypeObj.Type()

	for _, file := range pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}

			pkgPath, funcName, argIndex, ok := matchSelector(pass, sel)
			if !ok {
				return true
			}

			if len(call.Args) <= argIndex {
				return true
			}
			arg := call.Args[argIndex]
			argType := pass.TypesInfo.TypeOf(arg)
			if argType == nil {
				return true
			}
			if !types.AssignableTo(argType, errorType) {
				return true
			}

			replacement, ok := replacementByFunc[funcName]
			if !ok {
				return true
			}
			base := path.Base(pkgPath)
			msg := buildMessage(base, replacement)
			pass.Reportf(call.Pos(), "%s", msg)

			return true
		})
	}

	return nil, nil
}

func matchSelector(pass *analysis.Pass, sel *ast.SelectorExpr) (pkgPath string, funcName string, argIndex int, ok bool) {
	name := sel.Sel.Name
	if _, tracked := replacementByFunc[name]; !tracked {
		return "", "", 0, false
	}

	if selInfo := pass.TypesInfo.Selections[sel]; selInfo != nil {
		if selInfo.Kind() != types.MethodVal && selInfo.Kind() != types.MethodExpr {
			return "", "", 0, false
		}
		method := selInfo.Obj()
		if method == nil || method.Pkg() == nil {
			return "", "", 0, false
		}
		pkgPath = method.Pkg().Path()
		if _, ok = targetPkgs[pkgPath]; !ok {
			return "", "", 0, false
		}
		return pkgPath, name, 0, true
	}

	obj := pass.TypesInfo.Uses[sel.Sel]
	fn, ok := obj.(*types.Func)
	if !ok || fn.Pkg() == nil {
		return "", "", 0, false
	}
	pkgPath = fn.Pkg().Path()
	if _, ok = targetPkgs[pkgPath]; !ok {
		return "", "", 0, false
	}
	return pkgPath, name, 1, true
}

func buildMessage(pkgBase, replacement string) string {
	return "use " + pkgBase + "." + replacement + " instead of comparing error to nil"
}
