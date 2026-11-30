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
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				if !decl.Name.IsExported() {
					continue
				}

				if decl.Recv == nil {
					symbols[decl.Name.Name] = true
				} else {
					symbols[methodReceiver(decl)+"."+decl.Name.Name] = true
				}
			case *ast.GenDecl:
				addSpecNames(symbols, decl.Specs)
			}
		}
	}

	return symbols
}

// methodReceiver returns the type name of the receiver of fn, for a value
// or a pointer receiver.
func methodReceiver(fn *ast.FuncDecl) string {
	expr := fn.Recv.List[firstIndex].Type
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}

	if ident, ok := expr.(*ast.Ident); ok {
		return ident.Name
	}

	return ""
}

// addSpecNames adds the exported names that specs declare to symbols.
func addSpecNames(symbols map[string]bool, specs []ast.Spec) {
	for _, spec := range specs {
		switch spec := spec.(type) {
		case *ast.TypeSpec:
			if spec.Name.IsExported() {
				symbols[spec.Name.Name] = true
			}
		case *ast.ValueSpec:
			for _, name := range spec.Names {
				if name.IsExported() {
					symbols[name.Name] = true
				}
			}
		}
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

	walk := func(texts []comment.Text) {
		for _, text := range texts {
			if link, ok := text.(*comment.DocLink); ok {
				links = append(links, link)
			}
		}
	}

	for _, block := range parser.Parse(text).Content {
		switch block := block.(type) {
		case *comment.Paragraph:
			walk(block.Text)
		case *comment.List:
			for _, item := range block.Items {
				for _, content := range item.Content {
					if paragraph, ok := content.(*comment.Paragraph); ok {
						walk(paragraph.Text)
					}
				}
			}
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
			if link.ImportPath != "" {
				if !isStandardPackage(link.ImportPath) {
					t.Errorf("doc link [%s.%s]: %q is not a standard package",
						link.ImportPath, link.Name, link.ImportPath)
				}

				continue
			}

			name := link.Name
			if link.Recv != "" {
				name = link.Recv + "." + link.Name
			}

			if !symbols[name] {
				t.Errorf("doc link [%s]: no exported %s in this package",
					name, name)
			}
		}
	}
}

// TestGodoc_PackageDocHasHeadings checks that the package overview in
// doc.go is split into sections with "# Heading" lines, so that
// pkg.go.dev shows a table of contents.
func TestGodoc_PackageDocHasHeadings(t *testing.T) {
	t.Parallel()

	for _, file := range parsePackageFiles(t) {
		if file.Doc == nil {
			continue
		}

		var parser comment.Parser

		headings := 0

		for _, block := range parser.Parse(file.Doc.Text()).Content {
			if _, ok := block.(*comment.Heading); ok {
				headings++
			}
		}

		if headings == 0 {
			t.Errorf("package doc has no %q lines", "# Heading")
		}
	}
}
