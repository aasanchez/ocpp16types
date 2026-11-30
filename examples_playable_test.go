package ocpp16types

import (
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"
)

// TestExamples_SelfContained checks that every example shows all of its code
// on pkg.go.dev. go/doc builds a runnable program (Play) for an example only
// when the example uses no identifier of its test package that it cannot
// copy. When it copies a declaration of the file, such as a helper function
// or a constant, the program has more than an import and func main, and
// the snippet on pkg.go.dev calls a name that the reader cannot see.
func TestExamples_SelfContained(t *testing.T) {
	t.Parallel()

	paths, err := filepath.Glob("example_*_test.go")
	if err != nil {
		t.Fatalf("glob: %v", err)
	}

	fset := token.NewFileSet()

	var files []*ast.File

	for _, path := range paths {
		file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}

		files = append(files, file)
	}

	examples := doc.Examples(files...)
	if len(examples) == noItems {
		t.Fatal("found no examples")
	}

	for _, example := range examples {
		name := "Example" + example.Name

		if example.Play == nil {
			t.Errorf(
				"%s is not playable: it uses a name of its test package",
				name,
			)

			continue
		}

		for _, decl := range example.Play.Decls {
			if gen, ok := decl.(*ast.GenDecl); ok && gen.Tok == token.IMPORT {
				continue
			}

			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Name == "main" {
				continue
			}

			t.Errorf(
				"%s uses a declaration of its file that pkg.go.dev does not "+
					"show",
				name,
			)

			break
		}
	}
}
