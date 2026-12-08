package widgets

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

func TestExportedDocs(t *testing.T) {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", func(info os.FileInfo) bool {
		return !strings.HasSuffix(info.Name(), "_test.go")
	}, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	pkg := pkgs["widgets"]
	if pkg == nil {
		t.Fatal("package widgets not parsed")
	}
	var missing []string
	for _, f := range pkg.Files {
		ast.Inspect(f, func(n ast.Node) bool {
			switch d := n.(type) {
			case *ast.FuncDecl:
				if d.Name.IsExported() && d.Doc == nil {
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
