package api

import (
	"encoding/json/v2"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type document struct {
	Paths      map[string]map[string]any `json:"paths"`
	Components struct {
		Schemas map[string]any `json:"schemas"`
	} `json:"components"`
}

func load(t *testing.T) document {
	t.Helper()
	var d document
	if err := json.Unmarshal(openAPI, &d); err != nil {
		t.Fatal(err)
	}
	return d
}

// A hand-written description drifts unless something fails when it does.
func TestDescriptionListsExactlyTheRoutes(t *testing.T) {
	var documented, served []string
	for path, operations := range load(t).Paths {
		for method := range operations {
			documented = append(documented, strings.ToUpper(method)+" "+path)
		}
	}
	for _, r := range (&Server{}).routes() {
		served = append(served, r.pattern)
	}
	slices.Sort(documented)
	slices.Sort(served)
	if !slices.Equal(documented, served) {
		t.Fatalf("documented: %v\nserved:     %v", documented, served)
	}
}

// Every error code constant must appear in the description, and no others.
func TestDescriptionListsExactlyTheErrorCodes(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "../apitypes/apitypes.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var constants []string
	ast.Inspect(file, func(n ast.Node) bool {
		if spec, ok := n.(*ast.ValueSpec); ok && strings.HasPrefix(spec.Names[0].Name, "Code") {
			value, err := strconv.Unquote(spec.Values[0].(*ast.BasicLit).Value)
			if err != nil {
				t.Fatal(err)
			}
			constants = append(constants, value)
		}
		return true
	})
	body := load(t).Components.Schemas["ErrorBody"].(map[string]any)
	enum := body["properties"].(map[string]any)["error"].(map[string]any)["properties"].(map[string]any)["code"].(map[string]any)["enum"].([]any)
	var documented []string
	for _, v := range enum {
		documented = append(documented, v.(string))
	}
	slices.Sort(constants)
	slices.Sort(documented)
	if !slices.Equal(constants, documented) {
		t.Fatalf("constants:  %v\ndocumented: %v", constants, documented)
	}
}
