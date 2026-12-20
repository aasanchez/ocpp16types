//go:build !unit && !integration

package ocpp16types

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// Indexes and lengths for the functional tests. The unit tests have their
// own (firstIndex, noItems, oneItem): a helper is declared once per level.
const (
	// astNone is the length of an empty list.
	astNone = 0
	// astFirst is the index of the first element.
	astFirst = 0
	// astOne is a length or index of one.
	astOne = 1
)

// specLine is the line that the godoc of every exported type must hold:
// a section of OCPP 1.6 Edition 2 or of the Security Whitepaper.
// See CONTRIBUTING.md, "Godoc: cite the spec".
var specLine = regexp.MustCompile(
	`Spec: (OCPP 1\.6 Edition 2, (chapter 7|sections? [0-9]+\.[0-9]+)|` +
		`Improved security for OCPP 1\.6-J, Edition 4, section [0-9]+\.[0-9]+)`,
)

// nonSpecType is the one exported type that the spec does not define, so
// its godoc has no "Spec:" line: the package error type. The spec defines
// no error type.
const nonSpecType = "ValidationError"

// fieldsSuffix ends the name of the struct that holds the fields of a
// class, such as IdTagInfoFields.
const fieldsSuffix = "Fields"

// space is the separator that joins the words of a doc comment.
const space = " "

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

// typeDecl is an exported type spec and the declaration that holds it.
type typeDecl struct {
	gen  *ast.GenDecl
	spec *ast.TypeSpec
}

// genDecls returns every declaration of files with the token tok, such as
// token.TYPE or token.CONST.
func genDecls(files []*ast.File, tok token.Token) []*ast.GenDecl {
	var decls []*ast.GenDecl

	for _, file := range files {
		for _, decl := range file.Decls {
			if gen, ok := decl.(*ast.GenDecl); ok && gen.Tok == tok {
				decls = append(decls, gen)
			}
		}
	}

	return decls
}

// typeDecls returns every type spec of files.
func typeDecls(files []*ast.File) []typeDecl {
	var decls []typeDecl

	for _, gen := range genDecls(files, token.TYPE) {
		for _, spec := range gen.Specs {
			if typeSpec, ok := spec.(*ast.TypeSpec); ok {
				decls = append(decls, typeDecl{gen: gen, spec: typeSpec})
			}
		}
	}

	return decls
}

// funcDecls returns every function and method of files.
func funcDecls(files []*ast.File) []*ast.FuncDecl {
	var funcs []*ast.FuncDecl

	for _, file := range files {
		for _, decl := range file.Decls {
			if funcDecl, ok := decl.(*ast.FuncDecl); ok {
				funcs = append(funcs, funcDecl)
			}
		}
	}

	return funcs
}

// constSpecs returns every constant spec of files.
func constSpecs(files []*ast.File) []*ast.ValueSpec {
	var specs []*ast.ValueSpec

	for _, gen := range genDecls(files, token.CONST) {
		for _, spec := range gen.Specs {
			if valueSpec, ok := spec.(*ast.ValueSpec); ok {
				specs = append(specs, valueSpec)
			}
		}
	}

	return specs
}

// constructors returns every New* and Parse* function of files.
func constructors(files []*ast.File) []*ast.FuncDecl {
	var funcs []*ast.FuncDecl

	for _, funcDecl := range funcDecls(files) {
		if funcDecl.Recv == nil && isConstructorName(funcDecl.Name.Name) {
			funcs = append(funcs, funcDecl)
		}
	}

	return funcs
}

// declDoc returns the doc comment of a type spec, or of its declaration
// when the spec has no comment of its own.
func declDoc(decl typeDecl) string {
	if decl.spec.Doc != nil {
		return decl.spec.Doc.Text()
	}

	return decl.gen.Doc.Text()
}

// oneLine returns the words of text joined by single spaces.
func oneLine(text string) string {
	return strings.Join(strings.Fields(text), space)
}

func TestGodoc_ExportedTypesCiteSpecSection(t *testing.T) {
	t.Parallel()

	for _, decl := range typeDecls(parsePackageFiles(t)) {
		name := decl.spec.Name.Name
		if decl.spec.Name.IsExported() && name != nonSpecType {
			checkTypeCitesSpec(t, name, declDoc(decl))
		}
	}
}

// checkTypeCitesSpec fails the test unless doc, the godoc of the exported
// type name, cites the spec. A *Fields type holds the validated fields of a
// class: it cites its section in prose, and each field cites the spec
// field. Any other type has a "Spec:" line.
func checkTypeCitesSpec(t *testing.T, name, doc string) {
	t.Helper()

	if strings.HasSuffix(name, fieldsSuffix) {
		if !sectionRef.MatchString(doc) {
			t.Errorf("%s: godoc cites no spec section", name)
		}

		return
	}

	if !specLine.MatchString(doc) {
		t.Errorf("%s: godoc has no line %q",
			name, "Spec: OCPP 1.6 Edition 2, section ...")
	}
}

func TestGodoc_ConstructorsCiteSpecSection(t *testing.T) {
	t.Parallel()

	for _, funcDecl := range constructors(parsePackageFiles(t)) {
		if !sectionRef.MatchString(funcDecl.Doc.Text()) {
			t.Errorf("%s: godoc cites no spec section", funcDecl.Name.Name)
		}
	}
}

func TestGodoc_EnumerationValuesQuoteSpec(t *testing.T) {
	t.Parallel()

	for _, valueSpec := range constSpecs(parsePackageFiles(t)) {
		if isEnumerationValue(valueSpec) {
			checkEnumerationDoc(t, valueSpec)
		}
	}
}

// isEnumerationValue reports whether valueSpec declares an enumeration
// value: a typed constant whose value is a string literal.
func isEnumerationValue(valueSpec *ast.ValueSpec) bool {
	return valueSpec.Type != nil && len(valueSpec.Values) != astNone &&
		isStringLiteral(valueSpec.Values[astFirst])
}

// checkEnumerationDoc fails the test unless the godoc of each name of
// valueSpec starts with the name and the quoted value of the constant.
func checkEnumerationDoc(t *testing.T, valueSpec *ast.ValueSpec) {
	t.Helper()

	doc := oneLine(valueSpec.Doc.Text())
	value := stringLiteral(valueSpec.Values[astFirst])

	for _, name := range valueSpec.Names {
		want := name.Name + " is " + strconv.Quote(value)
		if !strings.HasPrefix(doc, want) {
			t.Errorf("%s: godoc does not start with %q", name.Name, want)
		}
	}
}

// stringLiteral returns the value of expr, a string literal that
// isStringLiteral accepts.
func stringLiteral(expr ast.Expr) string {
	if paren, ok := expr.(*ast.ParenExpr); ok {
		expr = paren.X
	}

	lit, ok := expr.(*ast.BasicLit)
	if !ok {
		return ""
	}

	value, _ := strconv.Unquote(lit.Value)

	return value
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

// returnsError reports whether the last result of funcDecl is of type error.
func returnsError(funcDecl *ast.FuncDecl) bool {
	results := funcDecl.Type.Results
	if results == nil || len(results.List) == astNone {
		return false
	}

	last := results.List[len(results.List)-astOne]
	ident, ok := last.Type.(*ast.Ident)

	return ok && ident.Name == "error"
}

func TestGodoc_ConstructorsDocumentErrors(t *testing.T) {
	t.Parallel()

	for _, funcDecl := range constructors(parsePackageFiles(t)) {
		name := funcDecl.Name.Name
		doc := funcDecl.Doc.Text()

		if returnsError(funcDecl) {
			checkErrorList(t, name, doc)
		} else if !strings.Contains(oneLine(doc), "cannot fail") {
			t.Errorf("%s: godoc does not say it cannot fail", name)
		}
	}
}

// checkErrorList fails the test unless doc, the godoc of the constructor
// name, has the sentence that starts the error list and a list after it.
func checkErrorList(t *testing.T, name, doc string) {
	t.Helper()

	location := errorsLead.FindStringIndex(doc)
	if location == nil {
		t.Errorf("%s: godoc has no sentence %q",
			name, "It returns a [*ValidationError] ...")

		return
	}

	start, end := location[astFirst], location[astOne]
	if !strings.Contains(doc[end:], "\n  - ") {
		t.Errorf("%s: godoc lists no rule after %q", name, doc[start:end])
	}
}

// classNames returns the names of the classes of this package: every type
// that has a <Name>Fields struct.
func classNames(files []*ast.File) map[string]bool {
	classes := map[string]bool{}

	for _, decl := range typeDecls(files) {
		name, isFields := strings.CutSuffix(decl.spec.Name.Name, fieldsSuffix)
		if isFields {
			classes[name] = true
		}
	}

	return classes
}

// receiverName returns the type name of the receiver of funcDecl.
func receiverName(funcDecl *ast.FuncDecl) string {
	ident, ok := funcDecl.Recv.List[astFirst].Type.(*ast.Ident)
	if !ok {
		return ""
	}

	return ident.Name
}

// isAccessor reports whether funcDecl is a field accessor of one of
// classes: an exported method other than String.
func isAccessor(funcDecl *ast.FuncDecl, classes map[string]bool) bool {
	return funcDecl.Recv != nil && funcDecl.Name.IsExported() &&
		funcDecl.Name.Name != "String" && classes[receiverName(funcDecl)]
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

	for _, funcDecl := range funcDecls(files) {
		if isAccessor(funcDecl, classes) {
			checkAccessorDoc(t, funcDecl)
		}
	}
}

// checkAccessorDoc fails the test unless the godoc of the accessor
// funcDecl follows the pattern of TestGodoc_AccessorsFollowOnePattern.
func checkAccessorDoc(t *testing.T, funcDecl *ast.FuncDecl) {
	t.Helper()

	name := funcDecl.Name.Name
	method := receiverName(funcDecl) + "." + name
	field := strings.ToLower(name[:astOne]) + name[astOne:]
	doc := oneLine(funcDecl.Doc.Text())
	lead := regexp.MustCompile(
		"^" + name + ` returns (a copy of )?(the spec field )?` +
			field + ` \(section [0-9]+\.[0-9]+\)`,
	)

	if !lead.MatchString(doc) {
		t.Errorf("%s: godoc does not start %q",
			method, name+" returns "+field+" (section N)")

		return
	}

	result := funcDecl.Type.Results.List[astFirst].Type
	_, isPointer := result.(*ast.StarExpr)
	_, isSlice := result.(*ast.ArrayType)

	if (isPointer || isSlice) && !strings.Contains(doc, "a copy of") {
		t.Errorf("%s: godoc does not say %q", method, "a copy of")
	}

	if isPointer && !strings.Contains(doc, "or nil if the field") {
		t.Errorf("%s: godoc does not say %q",
			method, "or nil if the field is absent")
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
			checkListItems(t, group)
		}
	}
}

// checkListItems fails the test for each line of group that starts a list
// item with a dash and no space.
func checkListItems(t *testing.T, group *ast.CommentGroup) {
	t.Helper()

	for _, comment := range group.List {
		line := strings.TrimPrefix(comment.Text, "//")
		if listItemWithoutSpace.MatchString(line) {
			t.Errorf("list item without a space after the dash: %q",
				comment.Text)
		}
	}
}

// TestParseEnum_ConstantNamesMatchValues checks that the name of every
// enumeration constant is its type name followed by its value, with each
// word of the value capitalised and other characters left out, for example
// FirmwareStatusIdle = "Idle" and MeasurandEnergyActiveExportRegister =
// "Energy.Active.Export.Register". The Parse tests use the spec values as
// literals, so only this test catches two constants with swapped values.
func TestParseEnum_ConstantNamesMatchValues(t *testing.T) {
	t.Parallel()

	for _, valueSpec := range constSpecs(parsePackageFiles(t)) {
		if isEnumerationValue(valueSpec) {
			checkConstantName(t, valueSpec)
		}
	}
}

// checkConstantName fails the test unless each name of valueSpec is its
// type name followed by constantSuffix of its value.
func checkConstantName(t *testing.T, valueSpec *ast.ValueSpec) {
	t.Helper()

	typeName, ok := valueSpec.Type.(*ast.Ident)
	if !ok {
		t.Fatalf("%s: type is not a plain name", valueSpec.Names[astFirst])
	}

	value := stringLiteral(valueSpec.Values[astFirst])
	want := typeName.Name + constantSuffix(value)

	for _, name := range valueSpec.Names {
		if name.Name != want {
			t.Errorf("%s = %q, want the name %s", name.Name, value, want)
		}
	}
}

// constantSuffix returns value with the first letter of each word in upper
// case and every character that is not a letter or a digit left out.
func constantSuffix(value string) string {
	var suffix strings.Builder

	wordStart := true

	for _, char := range value {
		if !unicode.IsLetter(char) && !unicode.IsDigit(char) {
			wordStart = true

			continue
		}

		if wordStart {
			char = unicode.ToUpper(char)
			wordStart = false
		}

		_, _ = suffix.WriteRune(char)
	}

	return suffix.String()
}
