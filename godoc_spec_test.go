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
				if !ok || valueSpec.Type == nil ||
					len(valueSpec.Values) == noItems {
					continue
				}

				// Only string constants are enumeration values.
				if !isStringLiteral(valueSpec.Values[firstIndex]) {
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

// errorsLead is the sentence that starts the error list in the godoc of
// every New* and Parse* function that returns an error. See doc.go,
// "Errors".
var errorsLead = regexp.MustCompile(
	`(?m)^It returns (a \[\*ValidationError\]|` +
		`an error that joins one \[\*ValidationError\])`,
)

// returnsError reports whether the last result of fn is of type error.
func returnsError(fn *ast.FuncDecl) bool {
	results := fn.Type.Results
	if results == nil || len(results.List) == noItems {
		return false
	}

	ident, ok := results.List[len(results.List)-1].Type.(*ast.Ident)

	return ok && ident.Name == "error"
}

func TestGodoc_ConstructorsDocumentErrors(t *testing.T) {
	t.Parallel()

	for _, file := range parsePackageFiles(t) {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || !isConstructorName(fn.Name.Name) {
				continue
			}

			doc := fn.Doc.Text()

			if !returnsError(fn) {
				words := strings.Join(strings.Fields(doc), " ")
				if !strings.Contains(words, "cannot fail") {
					t.Errorf(
						"%s: godoc does not say it cannot fail",
						fn.Name.Name,
					)
				}

				continue
			}

			loc := errorsLead.FindStringIndex(doc)
			if loc == nil {
				t.Errorf(
					"%s: godoc has no sentence %q",
					fn.Name.Name,
					"It returns a [*ValidationError] ...",
				)

				continue
			}

			if !strings.Contains(doc[loc[secondIndex]:], "\n  - ") {
				t.Errorf(
					"%s: godoc lists no rule after %q",
					fn.Name.Name,
					doc[loc[firstIndex]:loc[1]],
				)
			}
		}
	}
}

// classNames returns the names of the classes of this package: every type
// that has a <Name>Fields struct.
func classNames(files []*ast.File) map[string]bool {
	classes := map[string]bool{}

	for _, file := range files {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}

			for _, spec := range gen.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if ok && strings.HasSuffix(typeSpec.Name.Name, "Fields") {
					classes[strings.TrimSuffix(typeSpec.Name.Name, "Fields")] = true
				}
			}
		}
	}

	return classes
}

// receiverName returns the type name of the receiver of fn.
func receiverName(fn *ast.FuncDecl) string {
	ident, ok := fn.Recv.List[firstIndex].Type.(*ast.Ident)
	if !ok {
		return ""
	}

	return ident.Name
}

// TestGodoc_AccessorsFollowOnePattern checks that the godoc of every field
// accessor of a class starts "X returns [a copy of] x (section N)", where x
// is the spec field name. An accessor that returns a pointer or a slice
// says "a copy of", and one that returns a pointer says "or nil if the
// field is absent". See CONTRIBUTING.md, "Godoc: cite the spec".
func TestGodoc_AccessorsFollowOnePattern(t *testing.T) {
	t.Parallel()

	files := parsePackageFiles(t)
	classes := classNames(files)

	for _, file := range files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || !fn.Name.IsExported() ||
				fn.Name.Name == "String" || !classes[receiverName(fn)] {
				continue
			}

			name := fn.Name.Name
			field := strings.ToLower(name[:1]) + name[1:]
			doc := strings.Join(strings.Fields(fn.Doc.Text()), " ")
			lead := regexp.MustCompile(
				"^" + name + ` returns (a copy of )?(the spec field )?` +
					field + ` \(section [0-9]+\.[0-9]+\)`,
			)

			if !lead.MatchString(doc) {
				t.Errorf("%s.%s: godoc does not start %q", receiverName(fn),
					name, name+" returns "+field+" (section N)")

				continue
			}

			result := fn.Type.Results.List[firstIndex].Type
			_, isPointer := result.(*ast.StarExpr)
			_, isSlice := result.(*ast.ArrayType)

			if (isPointer || isSlice) && !strings.Contains(doc, "a copy of") {
				t.Errorf("%s.%s: godoc does not say %q", receiverName(fn),
					name, "a copy of")
			}

			if isPointer && !strings.Contains(doc, "or nil if the field") {
				t.Errorf("%s.%s: godoc does not say %q", receiverName(fn),
					name, "or nil if the field is absent")
			}
		}
	}
}

// listItemWithoutSpace matches a godoc line that starts a list item with a
// dash but no space after it, such as "//     -[ErrInvalidValue] ...".
// go doc and pkg.go.dev do not read such a line as a list item: they join
// it to the item above.
var listItemWithoutSpace = regexp.MustCompile(`^\s*-[^\s-]`)

// TestGodoc_ListItemsHaveASpace checks that every list item in a comment
// has a space after its dash, so go doc shows it as its own item.
func TestGodoc_ListItemsHaveASpace(t *testing.T) {
	t.Parallel()

	for _, file := range parsePackageFiles(t) {
		for _, group := range file.Comments {
			for _, comment := range group.List {
				line := strings.TrimPrefix(comment.Text, "//")
				if listItemWithoutSpace.MatchString(line) {
					t.Errorf(
						"list item without a space after the dash: %q",
						comment.Text,
					)
				}
			}
		}
	}
}
