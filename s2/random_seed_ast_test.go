// Copyright 2026 Google Inc. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package s2

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

var forbiddenGlobalRandFuncs = map[string]bool{
	"ExpFloat64":  true,
	"Float32":     true,
	"Float64":     true,
	"Int":         true,
	"Int31":       true,
	"Int31n":      true,
	"Int63":       true,
	"Int63n":      true,
	"Intn":        true,
	"NormFloat64": true,
	"Perm":        true,
	"Read":        true,
	"Seed":        true,
	"Shuffle":     true,
	"Uint32":      true,
	"Uint64":      true,
}

type randASTWalker struct {
	fset                *token.FileSet
	baseName            string
	aliasSet            map[string]bool
	skipRandomChecks    bool
	allowRandomMutation bool
	scopes              []map[string]bool
	violations          []string
}

func (w *randASTWalker) pushScope() {
	w.scopes = append(w.scopes, make(map[string]bool))
}

func (w *randASTWalker) popScope() {
	w.scopes = w.scopes[:len(w.scopes)-1]
}

func (w *randASTWalker) declare(name string) {
	if name == "" || name == "_" || len(w.scopes) == 0 {
		return
	}
	w.scopes[len(w.scopes)-1][name] = true
}

func (w *randASTWalker) declareExpr(expr ast.Expr) {
	if id, ok := expr.(*ast.Ident); ok {
		w.declare(id.Name)
	}
}

func (w *randASTWalker) declareFieldList(fl *ast.FieldList) {
	if fl == nil {
		return
	}
	for _, field := range fl.List {
		for _, id := range field.Names {
			w.declare(id.Name)
		}
	}
}

func (w *randASTWalker) isShadowed(name string) bool {
	for i := len(w.scopes) - 1; i >= 0; i-- {
		if w.scopes[i][name] {
			return true
		}
	}
	return false
}

func (w *randASTWalker) isExemptRandomMutation(funcName string) bool {
	if w.baseName == "s2_test.go" && funcName == "TestMain" {
		return true
	}
	if w.baseName == "random_seed_test.go" &&
		(funcName == "TestRandomHelpersNilRNGFallback" || funcName == "TestRandomHelpersExplicitRNGForwarding") {
		return true
	}
	return false
}

func (w *randASTWalker) walkNode(n ast.Node) {
	if n == nil {
		return
	}
	switch node := n.(type) {
	case *ast.FuncDecl:
		prevAllow := w.allowRandomMutation
		w.allowRandomMutation = w.isExemptRandomMutation(node.Name.Name)
		w.pushScope()
		w.declareFieldList(node.Recv)
		w.declareFieldList(node.Type.Params)
		w.declareFieldList(node.Type.Results)
		w.walkNode(node.Body)
		w.popScope()
		w.allowRandomMutation = prevAllow
	case *ast.FuncLit:
		w.pushScope()
		w.declareFieldList(node.Type.Params)
		w.declareFieldList(node.Type.Results)
		w.walkNode(node.Body)
		w.popScope()
	case *ast.BlockStmt:
		w.pushScope()
		for _, stmt := range node.List {
			w.walkNode(stmt)
		}
		w.popScope()
	case *ast.IfStmt:
		w.pushScope()
		w.walkNode(node.Init)
		w.walkNode(node.Cond)
		w.walkNode(node.Body)
		w.walkNode(node.Else)
		w.popScope()
	case *ast.ForStmt:
		w.pushScope()
		w.walkNode(node.Init)
		w.walkNode(node.Cond)
		w.walkNode(node.Post)
		w.walkNode(node.Body)
		w.popScope()
	case *ast.RangeStmt:
		w.pushScope()
		w.walkNode(node.X)
		if node.Tok == token.DEFINE {
			w.declareExpr(node.Key)
			w.declareExpr(node.Value)
		} else if node.Tok == token.ASSIGN {
			w.checkRandomAssign(node.Key)
			w.checkRandomAssign(node.Value)
			w.walkNode(node.Key)
			w.walkNode(node.Value)
		}
		w.walkNode(node.Body)
		w.popScope()
	case *ast.SwitchStmt:
		w.pushScope()
		w.walkNode(node.Init)
		w.walkNode(node.Tag)
		w.walkNode(node.Body)
		w.popScope()
	case *ast.TypeSwitchStmt:
		w.pushScope()
		w.walkNode(node.Init)
		w.walkNode(node.Assign)
		w.walkNode(node.Body)
		w.popScope()
	case *ast.CaseClause:
		for _, expr := range node.List {
			w.walkNode(expr)
		}
		w.pushScope()
		for _, stmt := range node.Body {
			w.walkNode(stmt)
		}
		w.popScope()
	case *ast.CommClause:
		w.pushScope()
		w.walkNode(node.Comm)
		for _, stmt := range node.Body {
			w.walkNode(stmt)
		}
		w.popScope()
	case *ast.AssignStmt:
		for _, rhs := range node.Rhs {
			w.walkNode(rhs)
		}
		if node.Tok == token.DEFINE {
			for _, lhs := range node.Lhs {
				w.declareExpr(lhs)
			}
		} else {
			for _, lhs := range node.Lhs {
				w.checkRandomAssign(lhs)
				w.walkNode(lhs)
			}
		}
	case *ast.ValueSpec:
		w.walkNode(node.Type)
		for _, val := range node.Values {
			w.walkNode(val)
		}
		if len(w.scopes) > 0 {
			for _, id := range node.Names {
				w.declare(id.Name)
			}
		}
	case *ast.SelectorExpr:
		w.walkNode(node.X)
		id, ok := node.X.(*ast.Ident)
		if !ok {
			return
		}
		// Catch both direct calls (rand.Intn(...)) and function values (f := rand.Intn).
		if w.aliasSet[id.Name] && !w.isShadowed(id.Name) && forbiddenGlobalRandFuncs[node.Sel.Name] {
			pos := w.fset.Position(node.Pos())
			w.violations = append(w.violations, fmt.Sprintf(
				"%s:%d references global %s.%s; use seeded test helpers so --s2_random_seed reproduces runs",
				pos.Filename, pos.Line, id.Name, node.Sel.Name))
		}
		if !w.skipRandomChecks && !w.allowRandomMutation && id.Name == "random" && !w.isShadowed("random") && node.Sel.Name == "Seed" {
			pos := w.fset.Position(node.Pos())
			w.violations = append(w.violations, fmt.Sprintf(
				"%s:%d calls random.Seed(); use a local *rand.Rand instead so --s2_random_seed is not clobbered",
				pos.Filename, pos.Line))
		}
	default:
		ast.Inspect(n, func(child ast.Node) bool {
			if child == nil {
				return false
			}
			if child == n {
				return true
			}
			w.walkNode(child)
			return false
		})
	}
}

func (w *randASTWalker) checkRandomAssign(lhs ast.Expr) {
	if w.skipRandomChecks || w.allowRandomMutation || w.isShadowed("random") {
		return
	}
	if id, ok := lhs.(*ast.Ident); ok && id.Name == "random" {
		pos := w.fset.Position(id.Pos())
		w.violations = append(w.violations, fmt.Sprintf(
			"%s:%d reassigns package-level random; pass a local *rand.Rand instead so --s2_random_seed is not clobbered",
			pos.Filename, pos.Line))
	}
}

// checkFileForUnseededRand inspects a parsed Go test file and returns any
// violations of the seeded RNG policy.
func checkFileForUnseededRand(fset *token.FileSet, file *ast.File, baseName string) []string {
	var violations []string
	aliasSet := make(map[string]bool)
	for _, imp := range file.Imports {
		importPath, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		pos := fset.Position(imp.Pos())
		switch importPath {
		case "crypto/rand", "math/rand/v2":
			violations = append(violations, fmt.Sprintf(
				"%s:%d imports %q; use the seeded s2 test RNG helpers instead",
				pos.Filename, pos.Line, importPath))
		case "math/rand":
			if imp.Name != nil && imp.Name.Name == "." {
				violations = append(violations, fmt.Sprintf(
					"%s:%d dot-imports %q; use a named import and seeded s2 test helpers instead",
					pos.Filename, pos.Line, importPath))
				continue
			}
			alias := "rand"
			if imp.Name != nil {
				alias = imp.Name.Name
			}
			aliasSet[alias] = true
		}
	}

	w := &randASTWalker{
		fset:             fset,
		baseName:         baseName,
		aliasSet:         aliasSet,
		skipRandomChecks: file.Name.Name != "s2",
	}
	for _, decl := range file.Decls {
		w.walkNode(decl)
	}
	return append(violations, w.violations...)
}

func TestNoUnseededGlobalRand(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatalf("runtime.Caller(0) = false, want true")
	}
	pattern := filepath.Join(filepath.Dir(thisFile), "*_test.go")
	files, err := filepath.Glob(pattern)
	if err != nil {
		t.Fatalf("filepath.Glob(%q) = %v, want nil", pattern, err)
	}
	if len(files) == 0 {
		t.Fatalf("filepath.Glob(%q) returned 0 files, want >= 1", pattern)
	}

	fset := token.NewFileSet()
	for _, path := range files {
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatalf("parser.ParseFile(%q) = %v, want nil", path, err)
		}
		for _, v := range checkFileForUnseededRand(fset, file, filepath.Base(path)) {
			t.Error(v)
		}
	}
}

func TestCheckFileForUnseededRand(t *testing.T) {
	tests := []struct {
		name         string
		baseName     string
		src          string
		wantContains []string
	}{
		{
			name:     "global_rand_call",
			baseName: "foo_test.go",
			src: `package s2
import "math/rand"
func f() { _ = rand.Intn(10) }`,
			wantContains: []string{"references global rand.Intn"},
		},
		{
			name:     "aliased_global_rand_func_value",
			baseName: "foo_test.go",
			src: `package s2
import mrand "math/rand"
func f() { fn := mrand.Float64; _ = fn }`,
			wantContains: []string{"references global mrand.Float64"},
		},
		{
			name:     "dot_import_math_rand",
			baseName: "foo_test.go",
			src: `package s2
import . "math/rand"
func f() {}`,
			wantContains: []string{`dot-imports "math/rand"`},
		},
		{
			name:     "forbidden_crypto_and_v2_imports",
			baseName: "foo_test.go",
			src: `package s2
import (
	_ "crypto/rand"
	_ "math/rand/v2"
)`,
			wantContains: []string{`imports "crypto/rand"`, `imports "math/rand/v2"`},
		},
		{
			name:     "package_random_reassignment_and_seed",
			baseName: "foo_test.go",
			src: `package s2
func f() {
	random = nil
	random.Seed(1)
}`,
			wantContains: []string{"reassigns package-level random", "calls random.Seed()"},
		},
		{
			name:     "non_exempt_func_in_s2_test",
			baseName: "s2_test.go",
			src: `package s2
func helper() { random = nil }`,
			wantContains: []string{"reassigns package-level random"},
		},
		{
			name:     "nested_shadow_does_not_leak_to_outer_scope",
			baseName: "foo_test.go",
			src: `package s2
func f(cond bool) {
	if cond {
		random := 1
		random = 2
		_ = random
	}
	random = nil
}`,
			wantContains: []string{"reassigns package-level random"},
		},
		{
			name:     "rhs_checked_before_lhs_shadows_rand",
			baseName: "foo_test.go",
			src: `package s2
import "math/rand"
func f() {
	rand := rand.Intn(5)
	_ = rand
}`,
			wantContains: []string{"references global rand.Intn"},
		},
		{
			name:     "allowed_local_rand_new_source",
			baseName: "foo_test.go",
			src: `package s2
import "math/rand"
func f() {
	rng := rand.New(rand.NewSource(1))
	_ = rng.Intn(10)
}`,
		},
		{
			name:     "allowed_shadowed_rand_param_var_closure",
			baseName: "foo_test.go",
			src: `package s2
import "math/rand"
type fake struct{}
func (fake) Intn(int) int { return 0 }
func f(rand fake) {
	_ = rand.Intn(10)
}
func g() {
	var rand fake
	_ = rand.Intn(10)
	_ = func(rand fake) { _ = rand.Intn(10) }
}`,
		},
		{
			name:     "allowed_nested_random_shadowing",
			baseName: "foo_test.go",
			src: `package s2
func f(cond bool) {
	if cond {
		random := 1
		random = 2
		_ = random
	}
	if random := 3; random > 0 {
		random = 4
		_ = random
	}
}`,
		},
		{
			name:     "allowed_range_stmt_shadowing",
			baseName: "foo_test.go",
			src: `package s2
import "math/rand"
type fake struct{}
func (fake) Intn(int) int { return 0 }
func f(xs []fake) {
	for random := range xs {
		random = 0
		_ = random
	}
	for _, rand := range xs {
		_ = rand.Intn(5)
	}
}`,
		},
		{
			name:     "allowed_external_test_package_random_mutation",
			baseName: "ext_test.go",
			src: `package s2_test
import "math/rand"
var random = rand.New(rand.NewSource(1))
func f() {
	random = rand.New(rand.NewSource(2))
	random.Seed(3)
}`,
		},
		{
			name:     "allowed_testmain_in_s2_test",
			baseName: "s2_test.go",
			src: `package s2
import "math/rand"
func TestMain() {
	random = rand.New(rand.NewSource(1))
}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, tc.baseName, tc.src, 0)
			if err != nil {
				t.Fatalf("parser.ParseFile(%q) = %v, want nil", tc.baseName, err)
			}
			got := checkFileForUnseededRand(fset, file, tc.baseName)
			if len(got) != len(tc.wantContains) {
				t.Fatalf("checkFileForUnseededRand(%q) = %v (%d violations), want %d (%v)",
					tc.baseName, got, len(got), len(tc.wantContains), tc.wantContains)
			}
			for i, want := range tc.wantContains {
				if !strings.Contains(got[i], want) {
					t.Errorf("checkFileForUnseededRand(%q)[%d] = %q, want substring %q",
						tc.baseName, i, got[i], want)
				}
			}
		})
	}
}
