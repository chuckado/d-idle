// Command symref prints every reference from one file of this module to a
// package-level name (or a method or struct field) declared in another file of
// this module, as TSV on stdout:
//
//	from-package  from-file  to-package  to-file  name  kind  count
//
// kind is func, type, var, const, method or field. Paths are relative to the
// module root. It type-checks the module from source with the standard library
// only (go/types and the "source" importer), production files by default.
//
//	go run ./tools/areas/symref [-tests] [-pkg internal/bot] > refs.tsv
//
// It is the measuring tool behind tools/areas/areagraph.py (public surface of
// an area, cut lines inside a big package). Read-only.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"go/ast"
	"go/build"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type loader struct {
	root    string
	mod     string
	fset    *token.FileSet
	std     types.Importer
	pkgs    map[string]*types.Package
	infos   map[string]*types.Info
	files   map[string][]*ast.File
	loading map[string]bool
	errs    int
}

func (l *loader) Import(path string) (*types.Package, error) {
	return l.ImportFrom(path, "", 0)
}

func (l *loader) ImportFrom(path, dir string, _ types.ImportMode) (*types.Package, error) {
	if path != l.mod && !strings.HasPrefix(path, l.mod+"/") {
		if from, ok := l.std.(types.ImporterFrom); ok {
			return from.ImportFrom(path, l.root, 0)
		}
		return l.std.Import(path)
	}
	if p, ok := l.pkgs[path]; ok {
		return p, nil
	}
	if l.loading[path] {
		return nil, fmt.Errorf("import cycle through %s", path)
	}
	l.loading[path] = true
	defer delete(l.loading, path)
	return l.load(path, false)
}

// load type-checks one module package. withTests adds the in-package _test
// files (external test packages are skipped: they are importers only).
func (l *loader) load(path string, withTests bool) (*types.Package, error) {
	dir := filepath.Join(l.root, strings.TrimPrefix(strings.TrimPrefix(path, l.mod), "/"))
	bp, err := build.Default.ImportDir(dir, 0)
	if err != nil {
		return nil, err
	}
	names := append([]string{}, bp.GoFiles...)
	if withTests {
		names = append(names, bp.TestGoFiles...)
	}
	var files []*ast.File
	for _, n := range names {
		f, err := parser.ParseFile(l.fset, filepath.Join(dir, n), nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	info := &types.Info{Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	conf := types.Config{Importer: l, Error: func(err error) {
		l.errs++
		if l.errs <= 5 {
			fmt.Fprintln(os.Stderr, "symref:", err)
		}
	}, FakeImportC: true}
	p, _ := conf.Check(path, l.fset, files, info)
	if p == nil {
		return nil, fmt.Errorf("type check of %s gave no package", path)
	}
	if !withTests {
		l.pkgs[path] = p
	}
	l.infos[path] = info
	l.files[path] = files
	return p, nil
}

func kindOf(o types.Object) string {
	switch v := o.(type) {
	case *types.Func:
		if sig, ok := v.Type().(*types.Signature); ok && sig.Recv() != nil {
			return "method"
		}
		return "func"
	case *types.TypeName:
		return "type"
	case *types.Const:
		return "const"
	case *types.Var:
		if v.IsField() {
			return "field"
		}
		return "var"
	}
	return ""
}

func main() {
	tests := flag.Bool("tests", false, "also read the in-package _test.go files of the listed packages")
	only := flag.String("pkg", "", "comma list of package directories (relative) to print references FROM; default all")
	flag.Parse()
	build.Default.CgoEnabled = false
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Path}}|{{.Dir}}").Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, "symref: go list -m:", err)
		os.Exit(1)
	}
	parts := strings.SplitN(strings.TrimSpace(string(out)), "|", 2)
	l := &loader{root: parts[1], mod: parts[0], fset: token.NewFileSet(), pkgs: map[string]*types.Package{}, infos: map[string]*types.Info{}, files: map[string][]*ast.File{}, loading: map[string]bool{}}
	l.std = importer.ForCompiler(l.fset, "source", nil)
	args := []string{"list"}
	if *only == "" {
		args = append(args, "./...")
	} else {
		for _, p := range strings.Split(*only, ",") {
			args = append(args, "./"+strings.TrimPrefix(p, "./"))
		}
	}
	out, err = exec.Command("go", args...).Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, "symref: go list:", err)
		os.Exit(1)
	}
	type key struct{ fp, ff, tp, tf, name, kind string }
	counts := map[key]int{}
	rel := func(p token.Pos) (string, string) {
		pos := l.fset.Position(p)
		r, err := filepath.Rel(l.root, pos.Filename)
		if err != nil || strings.HasPrefix(r, "..") {
			return "", ""
		}
		return filepath.ToSlash(filepath.Dir(r)), filepath.Base(r)
	}
	for _, path := range strings.Fields(string(out)) {
		// A package already loaded as a dependency must not be checked a
		// second time: two instances of one package do not unify.
		var err error
		if *tests {
			_, err = l.load(path, true)
		} else {
			_, err = l.Import(path)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "symref: skip", path, err)
			continue
		}
		info := l.infos[path]
		for id, obj := range info.Uses {
			if obj == nil || obj.Pkg() == nil || !obj.Pos().IsValid() {
				continue
			}
			op := obj.Pkg().Path()
			if op != l.mod && !strings.HasPrefix(op, l.mod+"/") {
				continue
			}
			k := kindOf(obj)
			if k == "" {
				continue
			}
			// Only package-level objects, methods and fields: a local variable
			// or parameter has a parent scope that is not the package scope.
			if k != "method" && k != "field" && obj.Parent() != obj.Pkg().Scope() {
				continue
			}
			fp, ff := rel(id.Pos())
			tp, tf := rel(obj.Pos())
			if fp == "" || tp == "" || (fp == tp && ff == tf) {
				continue
			}
			name := obj.Name()
			if k == "method" {
				if sig, ok := obj.Type().(*types.Signature); ok {
					t := sig.Recv().Type()
					if pt, ok := t.(*types.Pointer); ok {
						t = pt.Elem()
					}
					if nt, ok := t.(*types.Named); ok {
						name = nt.Obj().Name() + "." + name
					}
				}
			}
			counts[key{fp, ff, tp, tf, name, k}]++
		}
	}
	if l.errs > 0 {
		fmt.Fprintf(os.Stderr, "symref: %d type errors (references in those places are missing)\n", l.errs)
	}
	keys := make([]key, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		return fmt.Sprint(a) < fmt.Sprint(b)
	})
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for _, k := range keys {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%d\n", k.fp, k.ff, k.tp, k.tf, k.name, k.kind, counts[k])
	}
}
