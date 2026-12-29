package main

import (
	"go/ast"
	goparser "go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

type conformanceSuite struct {
	t *testing.T
}

func TestConformance(t *testing.T) {
	(&conformanceSuite{t: t}).run()
}

func (s *conformanceSuite) run() {
	entries, err := os.ReadDir(".")
	if err != nil {
		s.t.Fatalf("read package directory: %v", err)
	}
	structs := make(map[string]bool)
	var files []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		files = append(files, name)
		parsed, parseErr := goparser.ParseFile(token.NewFileSet(), name, nil, goparser.ParseComments)
		if parseErr != nil {
			s.t.Fatalf("parse %s: %v", name, parseErr)
		}
		if parsed.Name.Name != "main" {
			s.t.Errorf("%s: package must be main, got %s", name, parsed.Name.Name)
		}
		for _, decl := range parsed.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				if _, isStruct := typeSpec.Type.(*ast.StructType); isStruct {
					structs[typeSpec.Name.Name] = true
				}
			}
		}
	}
	for _, name := range files {
		s.checkFile(name, false, structs)
	}
	entries, err = os.ReadDir(".")
	if err != nil {
		s.t.Fatalf("read package directory: %v", err)
	}
	var testFiles []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, "_test.go") {
			continue
		}
		testFiles = append(testFiles, name)
		parsed, parseErr := goparser.ParseFile(token.NewFileSet(), name, nil, goparser.ParseComments)
		if parseErr != nil {
			s.t.Fatalf("parse %s: %v", name, parseErr)
		}
		for _, decl := range parsed.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				if _, isStruct := typeSpec.Type.(*ast.StructType); isStruct {
					structs[typeSpec.Name.Name] = true
				}
			}
		}
	}
	for _, name := range testFiles {
		s.checkFile(name, true, structs)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		switch entry.Name() {
		case "testdata", "templates", "generated", "node_modules":
			continue
		}
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		s.checkNoGoFiles(entry.Name())
	}
}

func (s *conformanceSuite) validCamel(name string) bool {
	matched, _ := regexp.MatchString(`^[a-z][a-z0-9]*(?:[A-Z][a-z0-9]+)*$`, name)
	return matched
}

func (s *conformanceSuite) checkStruct(typeSpec *ast.TypeSpec) {
	structType, ok := typeSpec.Type.(*ast.StructType)
	if !ok {
		return
	}
	if !s.validCamel(typeSpec.Name.Name) {
		s.t.Errorf("struct %q must be lowerCamelCase", typeSpec.Name.Name)
	}
	if structType.Fields == nil {
		return
	}
	for _, field := range structType.Fields.List {
		for _, name := range field.Names {
			if !s.validCamel(name.Name) {
				s.t.Errorf("struct %s field %q must be lowerCamelCase", typeSpec.Name.Name, name.Name)
			}
		}
	}
}

func (s *conformanceSuite) isEmbeddedAsset(decl *ast.GenDecl) bool {
	if decl.Doc == nil {
		return false
	}
	for _, comment := range decl.Doc.List {
		if strings.HasPrefix(comment.Text, "//go:embed ") {
			return true
		}
	}
	return false
}

func (s *conformanceSuite) checkNoGoFiles(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		s.t.Errorf("read %s: %v", dir, err)
		return
	}
	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())
		if entry.IsDir() {
			s.checkNoGoFiles(path)
			continue
		}
		if strings.HasSuffix(entry.Name(), ".go") {
			s.t.Errorf("%s: Go files outside the root package are not allowed; the generator must stay in package main", path)
		}
	}
}

func (s *conformanceSuite) checkFile(name string, isTest bool, structs map[string]bool) {
	parsed, err := goparser.ParseFile(token.NewFileSet(), name, nil, goparser.ParseComments)
	if err != nil {
		s.t.Fatalf("parse %s: %v", name, err)
	}
	if !isTest {
		ast.Inspect(parsed, func(node ast.Node) bool {
			if literal, ok := node.(*ast.FuncLit); ok {
				s.t.Errorf("%s: function literals are not allowed; implement the logic as a lowercase method on a struct", name)
				_ = literal
			}
			return true
		})
	}
	for _, decl := range parsed.Decls {
		switch typed := decl.(type) {
		case *ast.GenDecl:
			if typed.Tok == token.VAR && !s.isEmbeddedAsset(typed) {
				s.t.Errorf("%s:%d: package-level var is not allowed; use a const, embedded asset, or struct field", name, typed.Pos())
			}
			if typed.Tok == token.TYPE {
				for _, spec := range typed.Specs {
					if typeSpec, ok := spec.(*ast.TypeSpec); ok {
						s.checkStruct(typeSpec)
					}
				}
			}
		case *ast.FuncDecl:
			funcName := typed.Name.Name
			if typed.Recv == nil {
				if isTest {
					if !s.testEntryPoint(funcName) {
						s.t.Errorf("%s: free helper function %q is not allowed in tests; use a method on a test struct", name, funcName)
					}
					continue
				}
				if funcName == "init" {
					s.t.Errorf("%s: init() is not allowed", name)
					continue
				}
				if funcName == "main" && filepath.Base(name) == "main.go" && funcName == strings.ToLower(funcName) {
					continue
				}
				s.t.Errorf("%s: free function %q is not allowed; only main() in main.go is permitted", name, funcName)
				continue
			}
			if s.startsUpper(funcName) {
				s.t.Errorf("%s: function or method %q must start lowercase", name, funcName)
			}
			receiver := s.receiverType(typed.Recv)
			if receiver == "" || !structs[receiver] {
				s.t.Errorf("%s: method %q must have a struct receiver, got %q", name, funcName, receiver)
			}
		}
	}
}

func (s *conformanceSuite) testEntryPoint(name string) bool {
	for _, prefix := range []string{"Test", "Benchmark", "Example", "Fuzz"} {
		if strings.HasPrefix(name, prefix) && len(name) > len(prefix) {
			r, _ := utf8.DecodeRuneInString(name[len(prefix):])
			if !unicode.IsLower(r) && r != '_' {
				return true
			}
		}
	}
	return false
}

func (s *conformanceSuite) startsUpper(name string) bool {
	r, _ := utf8.DecodeRuneInString(name)
	return unicode.IsUpper(r)
}

func (s *conformanceSuite) receiverType(fields *ast.FieldList) string {
	if fields == nil || len(fields.List) == 0 {
		return ""
	}
	expr := fields.List[0].Type
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	switch typed := expr.(type) {
	case *ast.Ident:
		return typed.Name
	case *ast.IndexExpr:
		if ident, ok := typed.X.(*ast.Ident); ok {
			return ident.Name
		}
	case *ast.IndexListExpr:
		if ident, ok := typed.X.(*ast.Ident); ok {
			return ident.Name
		}
	}
	return ""
}
