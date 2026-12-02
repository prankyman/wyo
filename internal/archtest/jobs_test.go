package archtest_test

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/prankyman/wyo/internal/archtest"
)

// A reading of a marketplace is journaled under its capability's name — the column «Задача» of «Журнал запросов» — and the
// page shows a job by its words journal.job.<name> in messages/ru.json, or else by the raw name (constitution, principle I:
// every visible text is Russian). Every capability the Go code outside tests turns into a job name, string(marketplace.X),
// has its words. The Plan 11 smoke test found «money.read», «sales.read», «sales.named», «products.read» and «stock.read»
// shown raw.
func TestEveryReadingTheJournalNamesHasItsWordsInRussian(t *testing.T) {
	t.Parallel()

	capabilities := capabilityValues(t)
	words := russianWords(t)

	used, err := capabilitiesTurnedIntoNames(capabilities)
	if err != nil {
		t.Fatal(err)
	}

	if len(used) == 0 {
		t.Fatal("no capability is turned into a job name anywhere, so the test proves nothing")
	}

	for name, place := range used {
		if _, ok := words["journal.job."+name]; !ok {
			t.Errorf("%s journals the job %q, and messages/ru.json has no journal.job.%s: «Журнал запросов» shows the raw name", place, name, name)
		}
	}
}

// capabilityValues reads the marketplace contract's capabilities: the name of each constant of the type Capability and its
// value.
func capabilityValues(t *testing.T) map[string]string {
	t.Helper()

	file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(moduleRoot, "internal/marketplace/contract.go"), nil, 0)
	if err != nil {
		t.Fatal(err)
	}

	values := map[string]string{}

	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}

		for _, spec := range gen.Specs {
			value, ok := spec.(*ast.ValueSpec)
			if !ok || len(value.Names) != 1 || len(value.Values) != 1 {
				continue
			}

			typ, isIdent := value.Type.(*ast.Ident)
			lit, isLit := value.Values[0].(*ast.BasicLit)

			if !isIdent || typ.Name != "Capability" || !isLit || lit.Kind != token.STRING {
				continue
			}

			text, err := strconv.Unquote(lit.Value)
			if err != nil {
				t.Fatal(err)
			}

			values[value.Names[0].Name] = text
		}
	}

	if len(values) == 0 {
		t.Fatal("the contract declares no capability")
	}

	return values
}

// russianWords reads the keys of messages/ru.json.
func russianWords(t *testing.T) map[string]json.RawMessage {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join(moduleRoot, "messages/ru.json"))
	if err != nil {
		t.Fatal(err)
	}

	words := map[string]json.RawMessage{}
	if err := json.Unmarshal(raw, &words); err != nil {
		t.Fatal(err)
	}

	return words
}

// capabilitiesTurnedIntoNames lists each capability value that a Go file under cmd/ or internal/, tests and generated files
// left out, converts with string(marketplace.X), with the first place it does.
func capabilitiesTurnedIntoNames(capabilities map[string]string) (map[string]string, error) {
	used := map[string]string{}
	root := os.DirFS(moduleRoot)

	for _, dir := range []string{"cmd", "internal"} {
		err := fs.WalkDir(root, dir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}

			source, err := fs.ReadFile(root, path)
			if err != nil || archtest.IsGenerated(source) {
				return err
			}

			fset := token.NewFileSet()

			file, err := parser.ParseFile(fset, path, source, 0)
			if err != nil {
				return err
			}

			ast.Inspect(file, func(n ast.Node) bool {
				if value, ok := convertedCapability(n, capabilities); ok {
					if _, seen := used[value]; !seen {
						used[value] = fset.Position(n.Pos()).String()
					}
				}

				return true
			})

			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	return used, nil
}

// convertedCapability says whether a node is string(marketplace.X) of a capability X, and gives its value.
func convertedCapability(n ast.Node, capabilities map[string]string) (string, bool) {
	call, ok := n.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return "", false
	}

	if fun, ok := call.Fun.(*ast.Ident); !ok || fun.Name != "string" {
		return "", false
	}

	sel, ok := call.Args[0].(*ast.SelectorExpr)
	if !ok {
		return "", false
	}

	if pkg, ok := sel.X.(*ast.Ident); !ok || pkg.Name != "marketplace" {
		return "", false
	}

	value, ok := capabilities[sel.Sel.Name]

	return value, ok
}
