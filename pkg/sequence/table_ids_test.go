package sequence

import (
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// TestTableIDs reads the constants from the source, because a test cannot list
// them at run time. Each constant must have the ID and the name of its table.
func TestTableIDs(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "table_ids.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	constants := map[TableID]string{}
	ast.Inspect(file, func(n ast.Node) bool {
		if spec, ok := n.(*ast.ValueSpec); ok {
			id, err := strconv.Atoi(spec.Values[0].(*ast.BasicLit).Value)
			if err != nil || spec.Type.(*ast.Ident).Name != "TableID" {
				t.Fatalf("%s: %v", spec.Names[0], err)
			}
			constants[TableID(id)] = spec.Names[0].Name
		}
		return true
	})

	tables := CodonTables()
	if len(tables) != 27 || len(constants) != len(tables) {
		t.Fatalf("%d constants for %d tables, want 27", len(constants), len(tables))
	}
	word := regexp.MustCompile(`\w+`)
	for _, table := range tables {
		first, _, _ := strings.Cut(table.Name, ";")
		want := ""
		for _, w := range word.FindAllString(first, -1) {
			if w != "and" {
				want += strings.ToUpper(w[:1]) + w[1:]
			}
		}
		if constants[table.ID] != want {
			t.Errorf("table %d (%s): constant %q, want %q", table.ID, table.Name, constants[table.ID], want)
		}
	}
}
