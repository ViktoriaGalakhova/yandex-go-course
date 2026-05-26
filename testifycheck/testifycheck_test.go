package testifycheck

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
)

func TestAnalyzer(t *testing.T) {
	pkgDir := filepath.Join("testdata", "src", "tests")
	fset := token.NewFileSet()

	files, err := parseDirFiles(fset, pkgDir)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	info := &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Implicits:  make(map[ast.Node]types.Object),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
		Scopes:     make(map[ast.Node]*types.Scope),
	}

	cfg := &types.Config{
		Importer:                 newTestImporter(filepath.Join("testdata", "src")),
		FakeImportC:              true,
		DisableUnusedImportCheck: true,
		Sizes:                    types.SizesFor("gc", runtime.GOARCH),
	}
	pkg, err := cfg.Check("tests", fset, files, info)
	if err != nil {
		t.Fatalf("type-check: %v", err)
	}

	var diagnostics []diagnostic
	pass := &analysis.Pass{
		Analyzer:   Analyzer,
		Fset:       fset,
		Files:      files,
		Pkg:        pkg,
		TypesInfo:  info,
		TypesSizes: cfg.Sizes,
		ResultOf:   make(map[*analysis.Analyzer]interface{}),
		Report: func(d analysis.Diagnostic) {
			diagnostics = append(diagnostics, diagnostic{
				Pos:     fset.Position(d.Pos),
				Message: d.Message,
			})
		},
	}

	if _, err := Analyzer.Run(pass); err != nil {
		t.Fatalf("analyzer failed: %v", err)
	}

	sort.Slice(diagnostics, func(i, j int) bool {
		return before(diagnostics[i].Pos, diagnostics[j].Pos)
	})

	expected := extractExpectedDiagnostics(fset, files)
	if len(diagnostics) != len(expected) {
		t.Fatalf("unexpected diagnostics count: got %d, want %d", len(diagnostics), len(expected))
	}

	for i := range expected {
		if diagnostics[i].Message != expected[i].Message {
			t.Errorf("diagnostic %d: got %q, want %q", i, diagnostics[i].Message, expected[i].Message)
		}
	}
}

type diagnostic struct {
	Pos     token.Position
	Message string
}

func before(a, b token.Position) bool {
	if a.Filename != b.Filename {
		return a.Filename < b.Filename
	}
	if a.Line != b.Line {
		return a.Line < b.Line
	}
	return a.Column < b.Column
}

func parseDirFiles(fset *token.FileSet, dir string) ([]*ast.File, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)

	var result []*ast.File
	for _, filename := range files {
		file, err := parser.ParseFile(fset, filename, nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		result = append(result, file)
	}
	return result, nil
}

var wantPattern = regexp.MustCompile("`([^`]*)`")

func extractExpectedDiagnostics(fset *token.FileSet, files []*ast.File) []diagnostic {
	var result []diagnostic

	for _, file := range files {
		for _, cg := range file.Comments {
			for _, comment := range cg.List {
				text := strings.TrimSpace(comment.Text)
				if !strings.Contains(text, "want") {
					continue
				}
				matches := wantPattern.FindAllStringSubmatch(text, -1)
				for _, match := range matches {
					if len(match) < 2 {
						continue
					}
					result = append(result, diagnostic{
						Pos:     fset.Position(comment.Slash),
						Message: match[1],
					})
				}
			}
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return before(result[i].Pos, result[j].Pos)
	})
	return result
}

type testImporter struct {
	root     string
	fallback types.Importer
	cache    map[string]*types.Package
}

func newTestImporter(root string) types.Importer {
	return &testImporter{
		root:     root,
		fallback: importer.Default(),
		cache:    make(map[string]*types.Package),
	}
}

func (ti *testImporter) Import(path string) (*types.Package, error) {
	if pkg, ok := ti.cache[path]; ok {
		return pkg, nil
	}

	dir := filepath.Join(ti.root, filepath.FromSlash(path))
	if _, err := os.Stat(dir); err != nil {
		return ti.fallback.Import(path)
	}

	fset := token.NewFileSet()
	files, err := parseDirFiles(fset, dir)
	if err != nil {
		return nil, err
	}

	info := &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Implicits:  make(map[ast.Node]types.Object),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
		Scopes:     make(map[ast.Node]*types.Scope),
	}

	cfg := &types.Config{
		Importer:                 ti,
		FakeImportC:              true,
		DisableUnusedImportCheck: true,
		Sizes:                    types.SizesFor("gc", runtime.GOARCH),
	}

	pkg, err := cfg.Check(path, fset, files, info)
	if err != nil {
		return nil, err
	}

	ti.cache[path] = pkg
	return pkg, nil
}
