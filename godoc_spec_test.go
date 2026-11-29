package ocpp16types

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// specLine is the line that the godoc of every exported type must hold.
// See CONTRIBUTING.md, "Godoc: cite the spec".
var specLine = regexp.MustCompile(
	`Spec: OCPP 1\.6 Edition 2, (chapter 7|sections? [0-9]+\.[0-9]+)`,
)

// nonSpecTypes are exported types that the spec does not define, so their
// godoc has no "Spec:" line. Each entry says why.
var nonSpecTypes = map[string]string{
	"ValidationError": "package error type; the spec defines no error type",
}

// sectionRef finds a section or errata reference in a comment.
var sectionRef = regexp.MustCompile(`(?i)section|errata`)

// parsePackageFiles parses the non-test Go files of this package with
// their comments.
func parsePackageFiles(t *testing.T) []*ast.File {
	t.Helper()

	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("glob: %v", err)
	}

	fset := token.NewFileSet()

	var files []*ast.File

	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}

		file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}

		files = append(files, file)
	}

	return files
}

// declDoc returns the doc comment of a type spec, or of its declaration
// when the spec has no comment of its own.
func declDoc(decl *ast.GenDecl, spec *ast.TypeSpec) string {
	if spec.Doc != nil {
		return spec.Doc.Text()
	}

	return decl.Doc.Text()
}

func TestGodoc_ExportedTypesCiteSpecSection(t *testing.T) {
	t.Parallel()

	for _, file := range parsePackageFiles(t) {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}

			for _, spec := range gen.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok || !typeSpec.Name.IsExported() {
					continue
				}

				name := typeSpec.Name.Name
				doc := declDoc(gen, typeSpec)

				// *Fields types hold the validated fields of a class;
				// they cite their section in prose and each field cites
				// the spec field.
				if strings.HasSuffix(name, "Fields") {
					if !sectionRef.MatchString(doc) {
						t.Errorf("%s: godoc cites no spec section", name)
					}

					continue
				}

				if _, ok := nonSpecTypes[name]; ok {
					continue
				}

				if !specLine.MatchString(doc) {
					t.Errorf(
						"%s: godoc has no line %q",
						name,
						"Spec: OCPP 1.6 Edition 2, section ...",
					)
				}
			}
		}
	}
}

func TestGodoc_ConstructorsCiteSpecSection(t *testing.T) {
	t.Parallel()

	for _, file := range parsePackageFiles(t) {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || !isConstructorName(fn.Name.Name) {
				continue
			}

			if !sectionRef.MatchString(fn.Doc.Text()) {
				t.Errorf("%s: godoc cites no spec section", fn.Name.Name)
			}
		}
	}
}

func TestGodoc_EnumerationValuesQuoteSpec(t *testing.T) {
	t.Parallel()

	for _, file := range parsePackageFiles(t) {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.CONST {
				continue
			}

			for _, spec := range gen.Specs {
				valueSpec, ok := spec.(*ast.ValueSpec)
				if !ok || valueSpec.Type == nil || len(valueSpec.Values) == 0 {
					continue
				}

				// Only string constants are enumeration values.
				if !isStringLiteral(valueSpec.Values[0]) {
					continue
				}

				doc := strings.Join(strings.Fields(valueSpec.Doc.Text()), " ")

				for _, name := range valueSpec.Names {
					want := name.Name + " is \""
					if !strings.HasPrefix(doc, want) {
						t.Errorf(
							"%s: godoc does not start with %q",
							name.Name,
							want,
						)
					}
				}
			}
		}
	}
}

// isStringLiteral reports whether expr is a string literal, optionally in
// parentheses.
func isStringLiteral(expr ast.Expr) bool {
	if paren, ok := expr.(*ast.ParenExpr); ok {
		expr = paren.X
	}

	lit, ok := expr.(*ast.BasicLit)

	return ok && lit.Kind == token.STRING
}

// isConstructorName reports whether name is a New* or Parse* function.
func isConstructorName(name string) bool {
	return strings.HasPrefix(name, "New") || strings.HasPrefix(name, "Parse")
}
