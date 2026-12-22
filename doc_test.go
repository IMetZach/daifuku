package daifuku

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// TestExportedDocs fails when a public identifier has no doc comment.
// Godoc is part of the API, so a new export needs a sentence.
func TestExportedDocs(t *testing.T) {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", func(info os.FileInfo) bool {
		return !strings.HasSuffix(info.Name(), "_test.go")
	}, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	pkg := pkgs["daifuku"]
	if pkg == nil {
		t.Fatal("package daifuku not parsed")
	}
	var missing []string
	for _, f := range pkg.Files {
		ast.Inspect(f, func(n ast.Node) bool {
			switch d := n.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil && d.Name.IsExported() && d.Doc == nil {
					missing = append(missing, d.Name.Name)
				}
				if d.Recv != nil && d.Name.IsExported() && d.Doc == nil {
					missing = append(missing, d.Name.Name)
				}
			case *ast.GenDecl:
				if d.Tok.String() == "import" {
					return false
				}
				documented := d.Doc != nil
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if s.Name.IsExported() && s.Doc == nil && !documented {
							missing = append(missing, s.Name.Name)
						}
					case *ast.ValueSpec:
						for _, name := range s.Names {
							if name.IsExported() && s.Doc == nil && !documented {
								missing = append(missing, name.Name)
							}
						}
					}
				}
			}
			return true
		})
	}
	if len(missing) > 0 {
		t.Fatalf("exported identifiers without docs: %s", strings.Join(missing, ", "))
	}
}

// TestCoreDoesNotImportWidgets keeps the widget set beside the core, the
// way ncurses keeps libmenu off libcurses. A direct import would make every
// program link the widgets.
func TestCoreDoesNotImportWidgets(t *testing.T) {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", func(info os.FileInfo) bool {
		return !strings.HasSuffix(info.Name(), "_test.go")
	}, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	pkg := pkgs["daifuku"]
	if pkg == nil {
		t.Fatal("package daifuku not parsed")
	}
	for name, f := range pkg.Files {
		for _, imp := range f.Imports {
			if strings.Contains(imp.Path.Value, "daifuku/widgets") || strings.Contains(imp.Path.Value, "daifuku/ui") {
				t.Fatalf("%s imports %s", name, imp.Path.Value)
			}
		}
	}
}
