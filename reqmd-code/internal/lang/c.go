package lang

import (
	"github.com/dVoo/reqmd/reqmd-code/internal/model"

	sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_c "github.com/tree-sitter/tree-sitter-c/bindings/go"
)

// specC is C. A typedef `typedef struct Foo { ... } Foo;` matches both the
// inner specifier and the outer type_definition, so the type rule rejects any
// specifier nested in a typedef; function-local types and variables are
// rejected through their enclosing function.
var specC = newSpec("c", []string{".c", ".h"},
	sitter.NewLanguage(tree_sitter_c.Language()), "queries/c.scm",
	[]kindRule{
		{decl: "func.decl", name: "func.name", kind: model.SymbolFunction},
		{decl: "type.decl", name: "type.name", kind: model.SymbolType,
			reject: []string{"type_definition", "function_definition"}},
		{decl: "var.decl", name: "var.name", kind: model.SymbolVar,
			reject: []string{"function_definition"}},
		{decl: "const.decl", name: "const.name", kind: model.SymbolConst},
	},
	pkgRule{fromFile: true},
	docSpec{classify: cDoc},
	nil,
)
