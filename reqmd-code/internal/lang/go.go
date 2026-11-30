package lang

import (
	"github.com/dVoo/reqmd/reqmd-code/internal/model"

	sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_go "github.com/tree-sitter/tree-sitter-go/bindings/go"
)

// specGo is Go. Unlike the other languages it takes Symbol.Package from the
// package clause rather than the file name; an empty capture would silently
// rename every requirement ID, so the package pattern lives in the golden
// fixture. Only package-level consts/vars are symbols, and the blank
// identifier (`var _ T = ...` compile-time assertions) is dropped.
var specGo = newSpec("go", []string{".go"},
	sitter.NewLanguage(tree_sitter_go.Language()), "queries/go.scm",
	[]kindRule{
		{decl: "func.decl", name: "func.name", kind: model.SymbolFunction},
		{decl: "method.decl", name: "method.name", kind: model.SymbolMethod, receiver: goReceiver},
		{decl: "type.decl", name: "type.name", kind: model.SymbolType},
		{decl: "const.decl", name: "const.name", kind: model.SymbolConst, rejectBlank: true,
			reject: []string{"function_declaration", "method_declaration", "func_literal"}},
		{decl: "var.decl", name: "var.name", kind: model.SymbolVar, rejectBlank: true,
			reject: []string{"function_declaration", "method_declaration", "func_literal"}},
	},
	pkgRule{capture: "pkg.name"},
	docSpec{classify: goDoc},
	nil,
)

// goReceiver returns a Go method's receiver type text (e.g. `*Foo`) from the
// `receiver` field, a parameter_list whose first parameter_declaration holds
// `<name> <type>`.
func goReceiver(methodNode *sitter.Node, src []byte) string {
	recvList := methodNode.ChildByFieldName("receiver")
	if recvList == nil {
		return ""
	}
	for i := range recvList.ChildCount() {
		c := recvList.Child(i)
		if c.Kind() != "parameter_declaration" {
			continue
		}
		return captureText(c.ChildByFieldName("type"), src)
	}
	return ""
}
