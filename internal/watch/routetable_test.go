package watch

import (
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// The dashboard's route table (testdata/routes.tsv) is the contract a native client reads. net/http cannot list a
// mux, so this test reads the registrations from the package source: every m.Handle / m.HandleFunc call, with a
// literal, a package constant, a constant concatenation or a loop variable over a package route slice as its path.
// A route added, removed or moved to the other listener without a table row (or the reverse) fails the test;
// `go test ./internal/watch -run TestRouteTable -update-routes` rewrites the table from the source.
//
// Columns: listener (view or answer), methods, path pattern (a trailing slash is a subtree), auth class.
// Auth class: public = served before the gate; token = behind the gate (bearer header, ?t=, d2dview cookie in token
// mode, session cookie in passcode mode). The answer listener also lets OPTIONS through ungated (CORS preflight).
// Listener and method are derived: a path in a *PostRoutes or *PutRoutes slice, or registered by the answer
// wrappers, is answer POST or PUT; everything else is view GET. Handlers that also check the method themselves
// are not read: the table is the registered surface, not each handler's refusals (V by reading serve.go, gate.go).

var updateRoutes = flag.Bool("update-routes", false, "rewrite testdata/routes.tsv from the source")

const routeTablePath = "testdata/routes.tsv"

type routeKey struct{ listener, path string }

// answerFuncs are the functions whose direct registrations are answer-listener POSTs.
var answerFuncs = map[string]bool{"wrapAnswer": true}

func sourceRoutes(t *testing.T) map[routeKey]map[string]bool {
	t.Helper()
	fset := token.NewFileSet()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var parsed []*ast.File
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		af, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		parsed = append(parsed, af)
	}
	strs := map[string]string{}       // package string constants and vars
	slices := map[string][]ast.Expr{} // package []string vars
	for _, af := range parsed {
		for _, d := range af.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, sp := range gd.Specs {
				vs, ok := sp.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, n := range vs.Names {
					if i >= len(vs.Values) {
						continue
					}
					if cl, ok := vs.Values[i].(*ast.CompositeLit); ok {
						if _, isSlice := cl.Type.(*ast.ArrayType); !isSlice {
							continue
						}
						slices[n.Name] = cl.Elts
					} else if bl, ok := vs.Values[i].(*ast.BasicLit); ok && bl.Kind == token.STRING {
						strs[n.Name], _ = strconv.Unquote(bl.Value)
					}
				}
			}
		}
	}
	// second pass: constants defined from other constants (Name = Prefix + "x")
	var eval func(e ast.Expr) (string, bool)
	eval = func(e ast.Expr) (string, bool) {
		switch x := e.(type) {
		case *ast.BasicLit:
			if x.Kind == token.STRING {
				s, err := strconv.Unquote(x.Value)
				return s, err == nil
			}
		case *ast.Ident:
			s, ok := strs[x.Name]
			return s, ok
		case *ast.ParenExpr:
			return eval(x.X)
		case *ast.BinaryExpr:
			if x.Op == token.ADD {
				a, ok1 := eval(x.X)
				b, ok2 := eval(x.Y)
				return a + b, ok1 && ok2
			}
		}
		return "", false
	}
	for pass := 0; pass < 4; pass++ {
		for _, af := range parsed {
			for _, d := range af.Decls {
				gd, ok := d.(*ast.GenDecl)
				if !ok {
					continue
				}
				for _, sp := range gd.Specs {
					vs, ok := sp.(*ast.ValueSpec)
					if !ok {
						continue
					}
					for i, n := range vs.Names {
						if i < len(vs.Values) {
							if s, ok := eval(vs.Values[i]); ok {
								strs[n.Name] = s
							}
						}
					}
				}
			}
		}
	}
	out := map[routeKey]map[string]bool{}
	add := func(listener, path, method string) {
		k := routeKey{listener, path}
		if out[k] == nil {
			out[k] = map[string]bool{}
		}
		out[k][method] = true
	}
	// slice-driven routes: the slice name says the listener and the method
	for name, elts := range slices {
		listener, method := "view", "GET"
		switch {
		case strings.HasSuffix(name, "PostRoutes"):
			listener, method = "answer", "POST"
		case strings.HasSuffix(name, "PutRoutes"):
			listener, method = "answer", "PUT"
		case !strings.HasSuffix(name, "Routes"):
			continue
		}
		for _, e := range elts {
			if s, ok := eval(e); ok {
				add(listener, s, method)
			} else {
				t.Errorf("%s: element %T does not resolve to a string; use a literal or a package constant", name, e)
			}
		}
	}
	// direct registrations; the slice loops (`for _, p := range XRoutes { m.Handle(p, ..) }`) are covered above
	for _, af := range parsed {
		for _, d := range af.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				c, ok := n.(*ast.CallExpr)
				if !ok || len(c.Args) == 0 {
					return true
				}
				sel, ok := c.Fun.(*ast.SelectorExpr)
				if !ok || (sel.Sel.Name != "Handle" && sel.Sel.Name != "HandleFunc") {
					return true
				}
				if id, ok := c.Args[0].(*ast.Ident); ok && slices[id.Name] == nil && strs[id.Name] == "" {
					return true // a range variable over a slice, or a non-route argument
				}
				s, ok := eval(c.Args[0])
				if _, concat := c.Args[0].(*ast.BinaryExpr); !ok && concat {
					return true // "/watch/"+file asset loops: the files are listed in the route slices, which are read above
				}
				if !ok {
					t.Errorf("%s: %s argument does not resolve to a string path", fd.Name.Name, sel.Sel.Name)
					return true
				}
				if s == "/" { // the base handler of a wrapping mux, not a route
					return true
				}
				if answerFuncs[fd.Name.Name] {
					add("answer", s, "POST")
				} else if fd.Name.Name != "Serve" {
					add("view", s, "GET")
				}
				return true
			})
		}
	}
	return out
}

// gatePublic returns the paths viewGate serves before the credential check (the case labels in gate.go).
func gatePublic(t *testing.T) []string {
	t.Helper()
	af, err := parser.ParseFile(token.NewFileSet(), "gate.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, d := range af.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Name.Name != "viewGate" {
			continue
		}
		ast.Inspect(fd, func(n ast.Node) bool {
			if cc, ok := n.(*ast.CaseClause); ok {
				for _, e := range cc.List {
					if bl, ok := e.(*ast.BasicLit); ok && bl.Kind == token.STRING {
						s, _ := strconv.Unquote(bl.Value)
						paths = append(paths, s)
					}
				}
			}
			return true
		})
	}
	return paths
}

func renderRouteTable(t *testing.T) string {
	routes := sourceRoutes(t)
	for _, p := range gatePublic(t) {
		routes[routeKey{"view", p}] = map[string]bool{"GET": true, "POST": p == "/login"}
	}
	public := map[string]bool{}
	for _, p := range gatePublic(t) {
		public[p] = true
	}
	var keys []routeKey
	for k := range routes {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].listener != keys[j].listener {
			return keys[i].listener < keys[j].listener
		}
		return keys[i].path < keys[j].path
	})
	var b strings.Builder
	b.WriteString("# listener\tmethods\tpath\tauth   (generated: go test ./internal/watch -run TestRouteTable -update-routes)\n")
	for _, k := range keys {
		var ms []string
		for m, on := range routes[k] {
			if on {
				ms = append(ms, m)
			}
		}
		sort.Strings(ms)
		auth := "token"
		if k.listener == "view" && public[k.path] {
			auth = "public"
		}
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\n", k.listener, strings.Join(ms, ","), k.path, auth)
	}
	return b.String()
}

func TestRouteTable(t *testing.T) {
	got := renderRouteTable(t)
	if *updateRoutes {
		if err := os.WriteFile(routeTablePath, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	raw, err := os.ReadFile(routeTablePath)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, l := range strings.Split(string(raw), "\n") {
		if l != "" && !strings.HasPrefix(l, "#") {
			want[l] = true
		}
	}
	have := map[string]bool{}
	for _, l := range strings.Split(got, "\n") {
		if l != "" && !strings.HasPrefix(l, "#") {
			have[l] = true
		}
	}
	for l := range have {
		if !want[l] {
			t.Errorf("registered but not in %s: %q (run with -update-routes after deciding it is meant)", routeTablePath, l)
		}
	}
	for l := range want {
		if !have[l] {
			t.Errorf("in %s but not registered: %q", routeTablePath, l)
		}
	}
}

func TestRouteTableShape(t *testing.T) {
	raw, err := os.ReadFile(routeTablePath)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(string(raw), "\n") {
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		f := strings.Split(l, "\t")
		if len(f) != 4 || (f[0] != "view" && f[0] != "answer") || !strings.HasPrefix(f[2], "/") || (f[3] != "public" && f[3] != "token") || f[1] == "" {
			t.Errorf("bad row %q", l)
		}
	}
}
