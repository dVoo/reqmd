// Package filter provides generic attribute-based filtering of requirements
// using expr-lang/expr as the evaluation engine.
//
// A filter expression is compiled once at startup into bytecode, then
// evaluated against each requirement's attribute map. The evaluation
// context exposes every attribute from the req's reqmd block plus the
// built-in variables `id` and `title` (and the RFC built-in attributes
// `status`, `disposition`, `trace`, `version`, which resolve to nil when
// a requirement does not declare them).
//
// Compile-time validation rejects expressions that reference attribute
// names not declared in any document's schema.yaml (a global typo check),
// and reports expr syntax errors once before any requirement is evaluated.
package filter

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"reflect"
	"slices"
	"sort"
	"strings"

	"github.com/dVoo/reqmd/internal/model"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/ast"
	"github.com/expr-lang/expr/file"
	"github.com/expr-lang/expr/parser"
	"github.com/expr-lang/expr/vm"
)

// builtInVars are always available in the filter scope regardless of
// schema declarations. `id` and `title` live on model.Node, not in
// Attrs; the rest are the RFC §2.3 built-in attributes (status,
// disposition, trace, version). They are always accepted by the typo
// check even when no schema in the tree declares them; at evaluation time
// a requirement lacking the attribute sees nil (see AllowUndefinedVariables).
var builtInVars = map[string]struct{}{
	model.AttrID:                {},
	model.AttrTitle:             {},
	model.AttrStatus:            {},
	model.AttrDisposition:       {},
	model.AttrDispositionReason: {},
	model.AttrRequiresTraceFrom: {},
	model.AttrTrace:             {},
	model.AttrVersion:           {},
}

// Filter is a compiled attribute filter expression. It is safe for
// concurrent use after construction — the underlying vm.Program is
// read-only.
type Filter struct {
	program *vm.Program
	expr    string
	refs    []string // validated variable names referenced in the expression
}

// reqmd:trace SW-FIL-001
// Compile parses, validates, and compiles a filter expression (strict
// mode).
//
// validAttrs is the union of all schema property names (plus built-in
// variable names) across every document in the tree. Referencing a name
// not in this set is a compile-time ERROR — this catches typos and
// references to attributes that no document declares.
//
// The expression is compiled with AllowUndefinedVariables so that a
// requirement whose document does not declare a referenced attribute
// evaluates that variable to nil, and a failure caused by that nil
// operand is a non-match: the req is excluded unless the expression
// handles absence (e.g. `variant == nil`, `status != nil && version > 3`).
func Compile(exprStr string, validAttrs map[string]struct{}) (*Filter, error) {
	f, _, err := compile(exprStr, validAttrs, validAttrs, true)
	return f, err
}

// CompileRelaxed compiles a filter expression without hard-failing on
// attribute names that are not declared in any schema.yaml. validAttrs is
// the expanded allowed set (schema-declared names plus every attribute
// actually found on a requirement); declaredAttrs is the schema-declared
// set plus built-ins and drives which references produce a warning. Every
// referenced name outside declaredAttrs yields a warning instead of an
// error, so undeclared-but-present attributes become filterable while true
// typos no longer abort the run.
func CompileRelaxed(exprStr string, validAttrs, declaredAttrs map[string]struct{}) (*Filter, []string, error) {
	return compile(exprStr, validAttrs, declaredAttrs, false)
}

// compile is the shared implementation for strict and relaxed modes.
// strict=true returns an error for any referenced name outside validAttrs
// (the global typo check). strict=false never errors on unknown names;
// instead every name outside declaredAttrs is collected as a warning.
func compile(exprStr string, validAttrs, declaredAttrs map[string]struct{}, strict bool) (*Filter, []string, error) {
	if exprStr == "" {
		return nil, nil, fmt.Errorf("filter expression is empty")
	}

	// Phase 1: parse the AST and collect referenced variable names.
	tree, err := parser.Parse(exprStr)
	if err != nil {
		return nil, nil, fmt.Errorf("filter syntax error: %w", err)
	}

	v := &refCollector{}
	ast.Walk(&tree.Node, v)
	refs := v.attrs()

	// Phase 2: validate that every referenced name is either a known
	// attribute or a built-in variable. expr built-in functions never reach
	// the collector — it walks IdentifierNode values, and a call's callee is a
	// BuiltinNode/CallNode — so `len(trace) > 0` needs no allowlist entry. In
	// strict mode an unknown name is an error; in relaxed mode it is a warning
	// (and undeclared-but-allowed names warn too).
	var warnings []string
	for _, name := range refs {
		if _, isVar := builtInVars[name]; isVar {
			continue
		}
		if _, isValid := validAttrs[name]; isValid {
			if !strict {
				if _, declared := declaredAttrs[name]; !declared {
					warnings = append(warnings, fmt.Sprintf("filter references attribute %q not declared in any schema.yaml", name))
				}
			}
			continue
		}
		if strict {
			return nil, nil, fmt.Errorf("filter references unknown attribute %q: not declared in any schema.yaml", name)
		}
		warnings = append(warnings, fmt.Sprintf("filter references unknown attribute %q", name))
	}

	// Phase 3: compile to bytecode. AllowUndefinedVariables lets
	// per-document attribute absence evaluate to nil instead of
	// erroring at runtime, and the nilGuard rewrite keeps that absence from
	// unwinding a compound expression (see nilguard.go).
	program, err := expr.Compile(exprStr, expr.AllowUndefinedVariables(), expr.Patch(&nilGuard{}))
	if err != nil {
		return nil, nil, fmt.Errorf("compiling filter: %w", err)
	}

	// Dedup refs for the final list.
	seen := make(map[string]struct{}, len(refs))
	refs = slices.DeleteFunc(refs, func(name string) bool {
		if _, ok := seen[name]; ok {
			return true
		}
		seen[name] = struct{}{}
		return false
	})
	sort.Strings(refs)

	return &Filter{
		program: program,
		expr:    exprStr,
		refs:    refs,
	}, warnings, nil
}

// Expr returns the original expression string.
func (f *Filter) Expr() string { return f.expr }

// Refs returns the sorted, deduplicated list of variable names
// referenced in the expression (excluding expr built-in functions).
func (f *Filter) Refs() []string { return f.refs }

// Warnings renders the --relaxed-filter warnings for this compiled expression:
// declared is the schema-declared attribute set, found the attributes
// requirements actually carry. A referenced name no schema declares warns as
// "not declared in any schema.yaml" when some requirement carries it, and as
// "unknown attribute" otherwise.
//
// The refs were collected at compile time, so rendering the warnings never
// re-parses or re-compiles the expression.
func (f *Filter) Warnings(declared, found map[string]struct{}) []string {
	var warnings []string
	for _, name := range f.refs {
		if _, isVar := builtInVars[name]; isVar {
			continue
		}
		if _, isDeclared := declared[name]; isDeclared {
			continue
		}
		if _, isFound := found[name]; isFound {
			warnings = append(warnings, fmt.Sprintf("filter references attribute %q not declared in any schema.yaml", name))
			continue
		}
		warnings = append(warnings, fmt.Sprintf("filter references unknown attribute %q", name))
	}
	return warnings
}

// Match evaluates the compiled expression against a single requirement.
// Returns (true, nil) if the requirement matches, (false, nil) if not,
// and (false, err) if evaluation fails.
//
// A requirement lacking a referenced attribute sees nil there, and expr
// only fails once that nil reaches an operator, a field access or a
// higher-order builtin that iterates it — `version > 3` on a requirement
// without version, `meta.owner == "alice"` with no meta, `any(risks, {...})`
// with no risks. That requirement simply does not match, as documented.
// Every other failure — two concrete types that do not compare, a bad
// regexp, a function applied to the wrong type, a non-bool result — is a
// mistake in the expression itself and stays fatal.
func (f *Filter) Match(node *model.Node) (bool, error) {
	env := buildEnv(node)
	result, err := expr.Run(f.program, env)
	if err != nil {
		if isNilOperand(err) {
			return false, nil
		}
		return false, fmt.Errorf("filter %q on %s: %w", f.expr, node.ID, err)
	}
	b, ok := result.(bool)
	if !ok {
		return false, fmt.Errorf("filter %q on %s: expression did not evaluate to bool (got %T)", f.expr, node.ID, result)
	}
	return b, nil
}

// isNilOperand reports whether an evaluation failure was caused by an absent
// attribute rather than by the expression itself. Absence has two shapes:
//
//   - expr panics on a nil operand with the operand's type formatted by %T —
//     "<nil>" for a missing attribute — and the VM turns that panic into a
//     *file.Error with no wrapped cause ("invalid operation: <nil> > int",
//     "cannot fetch owner from <nil>").
//   - a higher-order builtin (any/all/none/one/count/filter/map/sum/sortBy)
//     calls reflect.Value.Len on its operand, and on a missing or nil attribute
//     that value is the zero Value: the recovered panic reaches the VM as a
//     *reflect.ValueError wrapped as the *file.Error's cause, so Prev is not nil.
//
// The reflect case is discriminated by Kind/Method rather than by the message:
// only the invalid-kind Len panic means "no operand to iterate". A present
// operand of the wrong type raises the same type with a concrete Kind (or a
// different Method), and a wrapped cause can otherwise only come from a broken
// expression, so both stay fatal.
func isNilOperand(err error) bool {
	var fe *file.Error
	if !errors.As(err, &fe) {
		return false
	}
	if fe.Prev == nil {
		return strings.Contains(fe.Message, "<nil>")
	}
	var ve *reflect.ValueError
	return errors.As(fe.Prev, &ve) && ve.Kind == reflect.Invalid && ve.Method == "reflect.Value.Len"
}

// FilterDocs returns a new []model.Document containing only matching
// requirements per document. Non-requirement nodes (containers and info
// items) are always kept, so document structure and content survive
// filtering. Documents with all requirements filtered out are kept (with
// only items) so document-level structure is preserved for list/stats/
// export output.
func (f *Filter) FilterDocs(docs []model.Document) ([]model.Document, error) {
	out, _, err := f.FilterDocsAndIDs(docs)
	return out, err
}

// FilterDocsAndIDs returns the pruned documents plus the set of matching
// requirement IDs from one evaluation per requirement. Used by the exports and
// serve, which need both views of the same filtered tree.
func (f *Filter) FilterDocsAndIDs(docs []model.Document) ([]model.Document, map[string]struct{}, error) {
	out := make([]model.Document, len(docs))
	ids := make(map[string]struct{})
	for i, doc := range docs {
		filtered := doc
		nodes, err := f.pruneNodes(doc.Nodes, ids)
		if err != nil {
			return nil, nil, err
		}
		filtered.Nodes = nodes
		out[i] = filtered
	}
	return out, ids, nil
}

// pruneNodes returns the subset of a node list to keep: requirements are kept
// only when they match the filter; children of a pruned requirement are
// re-attached to the pruned node's position so no matching requirement is lost.
//
// Sections are kept only when they still lead somewhere: a section with
// surviving children stays (with their prose), a section that had children but
// lost them all is dropped — its prose was an introduction to content the
// filter removed — and a bare heading with no prose at all is dropped. A
// section that never had children and carries prose (a leaf information item,
// or the headingless document preamble) is content and is kept regardless of
// the filter. This rule is presentational: it never affects which requirements
// match, so `check` stays requirement-scoped.
//
// Kept nodes are shallow copies — the input tree is never mutated, so multiple
// filtered views of the same documents stay independent.
//
// Every matching requirement's ID is added to ids, so one walk yields both the
// pruned tree and the matching-ID set.
func (f *Filter) pruneNodes(nodes []*model.Node, ids map[string]struct{}) ([]*model.Node, error) {
	var out []*model.Node
	for _, n := range nodes {
		hadChildren := len(n.Children) > 0
		children, err := f.pruneNodes(n.Children, ids)
		if err != nil {
			return nil, err
		}
		if n.Kind == model.KindRequirement {
			match, err := f.Match(n)
			if err != nil {
				return nil, err
			}
			if !match {
				out = append(out, children...)
				continue
			}
			ids[n.ID] = struct{}{}
		} else {
			switch {
			case len(children) > 0:
				// still leads somewhere — keep with pruned children
			case hadChildren:
				// was a folder whose content is gone; the prose was its intro
				continue
			case n.Body == "" && n.Rationale == "":
				// bare heading, renders as nothing
				continue
			}
		}
		cp := *n
		cp.Children = children
		out = append(out, &cp)
	}
	return out, nil
}

// buildEnv constructs the expr evaluation environment for a requirement:
// the req's Attrs map plus `id` and `title` injected as top-level vars.
// We copy into a new map to avoid mutating the original Attrs.
func buildEnv(node *model.Node) map[string]any {
	env := make(map[string]any, len(node.Attrs)+2)
	maps.Copy(env, node.Attrs)
	env[model.AttrID] = node.ID
	env[model.AttrTitle] = node.Title
	return env
}

// BuildValidAttrs computes the union of all schema property names across
// every document plus the built-in variable names. The result is used by
// Compile for strict attribute validation.
func BuildValidAttrs(docs []model.Document) map[string]struct{} {
	valid := make(map[string]struct{}, 32)
	for _, doc := range docs {
		for _, prop := range doc.Properties {
			valid[prop] = struct{}{}
		}
	}
	for name := range builtInVars {
		valid[name] = struct{}{}
	}
	return valid
}

// BuildFoundAttrs computes the union of every attribute key actually
// present on some requirement in the tree, whether or not it is declared
// in a schema.yaml. Relaxed filtering unions this with BuildValidAttrs so
// undeclared-but-present attributes can be filtered.
func BuildFoundAttrs(docs []model.Document) map[string]struct{} {
	found := make(map[string]struct{}, 32)
	for _, doc := range docs {
		for _, req := range doc.Requirements() {
			for k := range req.Attrs {
				found[k] = struct{}{}
			}
		}
	}
	return found
}

// WriteWarnings writes relaxed-mode filter warnings to w, one per line,
// prefixed with "reqmd: warning: ". It is a no-op when warnings is empty
// so callers can invoke it unconditionally.
func WriteWarnings(w io.Writer, warnings []string) {
	for _, msg := range warnings {
		_, _ = fmt.Fprintf(w, "reqmd: warning: %s\n", msg)
	}
}

// CompileForDocs compiles an expression against the attribute union of the
// given documents. It is the shared entry point for every CLI command that
// accepts a --filter flag: Compile + BuildValidAttrs in one call.
//
// When allowUndeclared is false the strict typo check applies and any
// reference to an attribute not declared in a schema.yaml is an error.
// When true, references to attributes found on any requirement are allowed
// (undeclared-but-present) and every out-of-schema reference is returned as
// a warning instead of an error. Returns (nil, nil, nil) when expr is empty.
func CompileForDocs(docs []model.Document, expr string, allowUndeclared bool) (*Filter, []string, error) {
	if expr == "" {
		return nil, nil, nil
	}
	declared := BuildValidAttrs(docs)
	if !allowUndeclared {
		f, err := Compile(expr, declared)
		return f, nil, err
	}
	valid := maps.Clone(declared)
	for k := range BuildFoundAttrs(docs) {
		valid[k] = struct{}{}
	}
	return CompileRelaxed(expr, valid, declared)
}

// refCollector implements ast.Visitor and collects the attribute names the
// expression references, so they can be cross-referenced against validAttrs to
// catch typos. An `$env["key"]` access contributes its key — the environment map
// itself is not an attribute — and a `let` binding contributes only the values it
// reads, never the local name it introduces.
type refCollector struct {
	refs   []string
	locals map[string]struct{}
}

// envVar is the expression environment map (`$env["key"]`).
const envVar = "$env"

func (v *refCollector) Visit(node *ast.Node) {
	switch n := (*node).(type) {
	case *ast.IdentifierNode:
		v.refs = append(v.refs, n.Value)
	case *ast.MemberNode:
		// expr parses `$env["key"]` as a member access with a string property.
		base, ok := n.Node.(*ast.IdentifierNode)
		if !ok || base.Value != envVar {
			return
		}
		if key, ok := n.Property.(*ast.StringNode); ok {
			v.refs = append(v.refs, key.Value)
		}
	case *ast.VariableDeclaratorNode:
		if v.locals == nil {
			v.locals = make(map[string]struct{})
		}
		v.locals[n.Name] = struct{}{}
	}
}

// attrs returns the referenced attribute names: the `$env` map and the local
// names the expression declares itself are not attributes.
func (v *refCollector) attrs() []string {
	out := make([]string, 0, len(v.refs))
	for _, name := range v.refs {
		if name == envVar {
			continue
		}
		if _, isLocal := v.locals[name]; isLocal {
			continue
		}
		out = append(out, name)
	}
	return out
}

// InSet reports whether reqID passes the active filter set. A nil set means no
// filter is active, so every ID passes.
func InSet(set map[string]struct{}, reqID string) bool {
	if set == nil {
		return true
	}
	_, ok := set[reqID]
	return ok
}

// TreeFilter is the one rule every pipeline reading a tree applies to --filter,
// so the streamed check, the shared tree loader and the resident workspace
// cannot drift apart about a broken schema or about what deserves a warning.
//
// A document whose schema did not compile has no knowable property projection,
// so the declared set is incomplete and "unknown attribute" would name the wrong
// problem: the run already fails with the schema error's own exit code (2). The
// expression is therefore compiled permissively in that case. Warnings are only
// ever rendered for an explicitly requested --relaxed-filter, because a warning
// beside the schema error that caused the relaxation is noise.
type TreeFilter struct {
	// Filter is the compiled expression, nil when no filter is active.
	Filter *Filter
	// explicit records that --relaxed-filter was given, which is the only case
	// that renders warnings.
	explicit bool
}

// CompileTree compiles expr against the schema-declared attribute set,
// permissively when --relaxed-filter was given or when a schema failed to
// compile. It returns an empty TreeFilter when expr is empty.
func CompileTree(expr string, declared map[string]struct{}, explicitRelaxed, schemaFailed bool) (*TreeFilter, error) {
	if expr == "" {
		return &TreeFilter{}, nil
	}
	f, err := CompileDeclared(expr, declared, explicitRelaxed || schemaFailed)
	if err != nil {
		return nil, err
	}
	return &TreeFilter{Filter: f, explicit: explicitRelaxed}, nil
}

// Warnings renders the tree rule's warnings: none unless --relaxed-filter was
// given explicitly. declared is the schema-declared set, found the attribute
// names the requirements carry.
func (t *TreeFilter) Warnings(declared, found map[string]struct{}) []string {
	if t == nil || t.Filter == nil || !t.explicit {
		return nil
	}
	return t.Filter.Warnings(declared, found)
}

// CompileDeclared compiles expr against the schema-declared attribute set alone.
// It is the strict-mode body CompileTree delegates to, which is what every caller
// that must compile before any requirement is loaded goes through: the streamed
// check, the shared tree loader and the resident workspace alike.
//
// Strict mode needs no more. In relaxed mode an undeclared-but-present name is
// decided after the requirements are read, so this compile reports every
// out-of-schema reference as a warning the caller re-renders once it knows what
// the requirements declare.
func CompileDeclared(expr string, declared map[string]struct{}, allowUndeclared bool) (*Filter, error) {
	if !allowUndeclared {
		return Compile(expr, declared)
	}
	f, _, err := CompileRelaxed(expr, declared, declared)
	return f, err
}
