//go:build !unit && !integration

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

	examples := doc.Examples(parseExampleFiles(t)...)
	if len(examples) == astNone {
		t.Fatal("found no examples")
	}

	for _, example := range examples {
		checkPlayable(t, example)
	}
}

// parseExampleFiles parses the example files of this package.
func parseExampleFiles(t *testing.T) []*ast.File {
	t.Helper()

	paths, err := filepath.Glob("example_*_test.go")
	if err != nil {
		t.Fatalf("glob: %v", err)
	}

	fset := token.NewFileSet()
	files := make([]*ast.File, len(paths))

	for index, path := range paths {
		file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}

		files[index] = file
	}

	return files
}

// checkPlayable fails the test unless the playable program of example
// holds only imports and func main.
func checkPlayable(t *testing.T, example *doc.Example) {
	t.Helper()

	name := "Example" + example.Name

	if example.Play == nil {
		t.Errorf("%s is not playable: it uses a name of its test package",
			name)

		return
	}

	for _, decl := range example.Play.Decls {
		if !isImportOrMain(decl) {
			t.Errorf("%s uses a declaration of its file that pkg.go.dev "+
				"does not show", name)

			return
		}
	}
}

// isImportOrMain reports whether decl is an import declaration or func
// main.
func isImportOrMain(decl ast.Decl) bool {
	if gen, ok := decl.(*ast.GenDecl); ok && gen.Tok == token.IMPORT {
		return true
	}

	funcDecl, ok := decl.(*ast.FuncDecl)

	return ok && funcDecl.Name.Name == "main"
}
