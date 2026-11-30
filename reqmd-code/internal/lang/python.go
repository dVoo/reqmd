package lang

import (
	"github.com/dVoo/reqmd/reqmd-code/internal/model"

	sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_python "github.com/tree-sitter/tree-sitter-python/bindings/go"
)

// specPython is Python. The query deliberately double-matches a method's
// function_definition (bare pattern plus class-body pattern) and a decorated
// definition (bare plus decorator unwrap); the method rule is primary so it
// wins over the bare function match on the same node, and dedupe collapses the
// decorated-definition duplicates. Only module-level bindings are symbols, so
// class attributes and function locals are rejected.
var specPython = newSpec("python", []string{".py"},
	sitter.NewLanguage(tree_sitter_python.Language()), "queries/python.scm",
	[]kindRule{
		{decl: "method.decl", name: "method.name", kind: model.SymbolMethod, primary: true,
			receiver: enclosingNamedType("class_definition")},
		{decl: "func.decl", name: "func.name", kind: model.SymbolFunction},
		{decl: "type.decl", name: "type.name", kind: model.SymbolType},
		{decl: "const.decl", name: "const.name", kind: model.SymbolConst,
			reject: []string{"class_definition", "function_definition"}},
	},
	pkgRule{fromFile: true},
	docSpec{classify: pythonDoc, start: pythonDecorated, docstring: true},
)
