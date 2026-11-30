package lang

import (
	"github.com/dVoo/reqmd/reqmd-code/internal/model"

	sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_python "github.com/tree-sitter/tree-sitter-python/bindings/go"
)

// specPython is Python. One query pattern captures each function and class
// once, so Parse never deduplicates: a function_definition sitting in a class
// body (behind any decorated_definition wrappers) is promoted to a method by
// its member rule, while one nested in a function body keeps kind=function and
// an empty receiver. Only module-level bindings are symbols, so class
// attributes and function locals are rejected.
var specPython = newSpec("python", []string{".py"},
	sitter.NewLanguage(tree_sitter_python.Language()), "queries/python.scm",
	[]kindRule{
		{decl: "func.decl", name: "func.name", kind: model.SymbolFunction,
			member: &memberRule{
				kind:          model.SymbolMethod,
				skip:          []string{"decorated_definition"},
				body:          "block",
				containers:    []string{"class_definition"},
				receiverField: "name",
			}},
		{decl: "type.decl", name: "type.name", kind: model.SymbolType},
		{decl: "const.decl", name: "const.name", kind: model.SymbolConst,
			reject: []string{"class_definition", "function_definition"}},
	},
	pkgRule{fromFile: true},
	docSpec{classify: pythonDoc, start: pythonDecorated, docstring: true},
	nil,
)
