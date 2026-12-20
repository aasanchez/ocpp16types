//go:build !unit && !integration

package ocpp16types

import (
	"go/ast"
	"go/build"
	"go/doc/comment"
	"regexp"
	"testing"
)

// exportedSymbols returns the exported package-level names of files, and
// each exported method as "Type.Method".
func exportedSymbols(files []*ast.File) map[string]bool {
	symbols := map[string]bool{}

	for _, file := range files {
		for _, decl := range file.Decls {
			addDeclNames(symbols, decl)
		}
	}

	return symbols
}

// addDeclNames adds the exported names that decl declares to symbols.
func addDeclNames(symbols map[string]bool, decl ast.Decl) {
	switch decl := decl.(type) {
	case *ast.FuncDecl:
		addFuncName(symbols, decl)
	case *ast.GenDecl:
		for _, spec := range decl.Specs {
			addSpecNames(symbols, spec)
		}
	default:
		// A BadDecl declares no name.
	}
}

// addFuncName adds the name of funcDecl to symbols when it is exported, as
// "Type.Method" for a method.
func addFuncName(symbols map[string]bool, funcDecl *ast.FuncDecl) {
	if !funcDecl.Name.IsExported() {
		return
	}

	if funcDecl.Recv == nil {
		symbols[funcDecl.Name.Name] = true

		return
	}

	symbols[methodReceiver(funcDecl)+"."+funcDecl.Name.Name] = true
}

// methodReceiver returns the type name of the receiver of fn, for a value
// or a pointer receiver.
func methodReceiver(fn *ast.FuncDecl) string {
	expr := fn.Recv.List[astFirst].Type
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}

	if ident, ok := expr.(*ast.Ident); ok {
		return ident.Name
	}

	return ""
}

// addSpecNames adds the exported names that spec declares to symbols.
func addSpecNames(symbols map[string]bool, spec ast.Spec) {
	switch spec := spec.(type) {
	case *ast.TypeSpec:
		addName(symbols, spec.Name)
	case *ast.ValueSpec:
		for _, name := range spec.Names {
			addName(symbols, name)
		}
	default:
		// An ImportSpec declares no name of this package.
	}
}

// addName adds name to symbols when it is exported.
func addName(symbols map[string]bool, name *ast.Ident) {
	if name.IsExported() {
		symbols[name.Name] = true
	}
}

// packageName matches a text that can name a package in a doc link.
var packageName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_/.]*$`)

// docLinks returns the doc links in the text of a doc comment. The parser
// treats every [Name] as a link, so that a link to a name that does not
// exist is found instead of being shown as plain text.
func docLinks(text string) []*comment.DocLink {
	parser := comment.Parser{
		Words: nil,
		// Only a name made of letters, digits and "/" can be a package,
		// so text such as the spec's "[...]" stays plain text.
		LookupPackage: func(name string) (string, bool) {
			return name, packageName.MatchString(name)
		},
		LookupSym: func(string, string) bool {
			return true
		},
	}

	var links []*comment.DocLink

	for _, block := range parser.Parse(text).Content {
		for _, paragraph := range blockParagraphs(block) {
			links = append(links, paragraphLinks(paragraph)...)
		}
	}

	return links
}

// blockParagraphs returns the paragraphs of block: the block itself, or the
// paragraphs of each item of a list.
func blockParagraphs(block comment.Block) []*comment.Paragraph {
	switch block := block.(type) {
	case *comment.Paragraph:
		return []*comment.Paragraph{block}
	case *comment.List:
		return listParagraphs(block)
	default:
		// A heading or a code block holds no doc link.
		return nil
	}
}

// listParagraphs returns the paragraphs of every item of list.
func listParagraphs(list *comment.List) []*comment.Paragraph {
	var paragraphs []*comment.Paragraph

	for _, item := range list.Items {
		for _, content := range item.Content {
			if paragraph, ok := content.(*comment.Paragraph); ok {
				paragraphs = append(paragraphs, paragraph)
			}
		}
	}

	return paragraphs
}

// paragraphLinks returns the doc links of paragraph.
func paragraphLinks(paragraph *comment.Paragraph) []*comment.DocLink {
	var links []*comment.DocLink

	for _, text := range paragraph.Text {
		if link, ok := text.(*comment.DocLink); ok {
			links = append(links, link)
		}
	}

	return links
}

// docComments returns every doc comment of files: package, declaration,
// spec and struct field comments.
func docComments(files []*ast.File) []*ast.CommentGroup {
	var groups []*ast.CommentGroup

	for _, file := range files {
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.File:
				groups = append(groups, node.Doc)
			case *ast.FuncDecl:
				groups = append(groups, node.Doc)
			case *ast.GenDecl:
				groups = append(groups, node.Doc)
			case *ast.TypeSpec:
				groups = append(groups, node.Doc)
			case *ast.ValueSpec:
				groups = append(groups, node.Doc)
			case *ast.Field:
				groups = append(groups, node.Doc)
			default:
				// Other nodes have no doc comment.
			}

			return true
		})
	}

	return groups
}

// isStandardPackage reports whether path is a package of the Go standard
// library.
func isStandardPackage(path string) bool {
	pkg, err := build.Import(path, "", build.FindOnly)

	return err == nil && pkg.Goroot
}

// TestGodoc_DocLinksResolve checks that every [Name] doc link names an
// exported identifier of this package, or a standard library package, so
// that pkg.go.dev shows it as a working link.
func TestGodoc_DocLinksResolve(t *testing.T) {
	t.Parallel()

	files := parsePackageFiles(t)
	symbols := exportedSymbols(files)

	for _, group := range docComments(files) {
		if group == nil {
			continue
		}

		for _, link := range docLinks(group.Text()) {
			checkDocLink(t, symbols, link)
		}
	}
}

// checkDocLink fails the test unless link names a standard package or an
// exported identifier in symbols.
func checkDocLink(
	t *testing.T,
	symbols map[string]bool,
	link *comment.DocLink,
) {
	t.Helper()

	if link.ImportPath != "" {
		if !isStandardPackage(link.ImportPath) {
			t.Errorf("doc link [%s.%s]: %q is not a standard package",
				link.ImportPath, link.Name, link.ImportPath)
		}

		return
	}

	name := link.Name
	if link.Recv != "" {
		name = link.Recv + "." + link.Name
	}

	if !symbols[name] {
		t.Errorf("doc link [%s]: no exported %s in this package", name, name)
	}
}

// TestGodoc_PackageDocHasHeadings checks that the package overview in
// doc.go is split into sections with "# Heading" lines, so that
// pkg.go.dev shows a table of contents.
func TestGodoc_PackageDocHasHeadings(t *testing.T) {
	t.Parallel()

	for _, file := range parsePackageFiles(t) {
		if file.Doc != nil && !hasHeading(file.Doc.Text()) {
			t.Errorf("package doc has no %q lines", "# Heading")
		}
	}
}

// hasHeading reports whether the doc comment text has a "# Heading" line.
func hasHeading(text string) bool {
	var parser comment.Parser

	for _, block := range parser.Parse(text).Content {
		if _, ok := block.(*comment.Heading); ok {
			return true
		}
	}

	return false
}
