package lang

import (
	"github.com/dVoo/reqmd/reqmd-code/internal/model"

	sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_cpp "github.com/tree-sitter/tree-sitter-cpp/bindings/go"
)

// specCpp is C++. The .h extension stays with C: C++ headers use .hpp/.hh/.hxx,
// so extension dispatch is unambiguous. A member function's owner is its
// enclosing class/struct, which is also the method's Receiver.
var specCpp = newSpec("cpp", []string{".cpp", ".cc", ".cxx", ".hpp", ".hh", ".hxx"},
	sitter.NewLanguage(tree_sitter_cpp.Language()), "queries/cpp.scm",
	[]kindRule{
		{decl: "method.decl", name: "method.name", kind: model.SymbolMethod,
			receiver: enclosingNamedType("class_specifier", "struct_specifier")},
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
