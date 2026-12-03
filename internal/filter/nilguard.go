package filter

// Neutralizing an absent operand inside the expression tree.
//
// A requirement that does not declare a referenced attribute sees nil there
// (expr.AllowUndefinedVariables), and expr fails once that nil reaches an
// operator, a field access or a builtin. reqmd documents such a requirement as a
// non-match, but the failure unwinds the whole evaluation: `version > 3 ||
// status == "draft"` excluded a draft requirement only because it has no
// version, `any(risks, {.score > 5})` stopped at the first risk without a
// score, and `any(risks, …) || status == "draft"` dropped a draft requirement
// whose document declares no risks at all.
//
// The visitor below guards each node that fails on a nil operand with an explicit
// nil test, so the failing sub-expression alone contributes false (or nil, when
// it feeds another operator) and the enclosing `||`, `!` or predicate carries on.
// A present operand of the wrong type still reaches the real operator and still
// fails: that is a broken filter, not an absent attribute.
//
// Two rules keep the rewritten tree small. A member access becomes optional
// (`meta?.owner`) rather than being wrapped in a conditional, so a path is
// evaluated once and costs what the user wrote. And a guard's nil test is
// derived from the operands (nilTest) instead of re-evaluating the guarded
// expression, so nesting a guard inside a guard adds a test rather than doubling
// the subtree — `a + b + c + … > 3` used to compile to ~2ⁿ nodes.

import (
	"github.com/expr-lang/expr/ast"
)

// nilGuard is the expr.Patch visitor that guards nil operands.
type nilGuard struct{}

// nilComparedOps can only fail on a nil operand, never be true with one: a
// comparison, a membership test or a string predicate. `not in` is absent
// because expr parses it as `not (x in …)`, so the `in` guard applies and the
// negation flips its answer exactly as it does for `!(version > 3)`.
var nilComparedOps = map[string]struct{}{
	">": {}, "<": {}, ">=": {}, "<=": {},
	"in":      {},
	"matches": {}, "contains": {}, "startsWith": {}, "endsWith": {},
}

// nilArithmeticOps produce a value another operator consumes. Arithmetic never
// answers nil itself, so a chain is nil exactly when one of its leaves is: the
// guard belongs on the operator around the chain (see nilTest).
var nilArithmeticOps = map[string]struct{}{
	"+": {}, "-": {}, "*": {}, "/": {}, "%": {}, "**": {},
}

// Visit rewrites one node after its children have been rewritten.
func (*nilGuard) Visit(node *ast.Node) {
	switch n := (*node).(type) {
	case *ast.BinaryNode:
		guardBinary(node, n)
	case *ast.MemberNode:
		guardMember(node, n)
	case *ast.UnaryNode:
		if n.Operator == "-" || n.Operator == "+" {
			guardNode(node, n.Node, &ast.NilNode{})
		}
	case *ast.BuiltinNode:
		if fallback, ok := nilBuiltinFallback(n.Name); ok && len(n.Arguments) > 0 {
			// A higher-order builtin reads the length of its collection, which
			// panics on the zero value an absent attribute yields.
			guardNode(node, n.Arguments[0], fallback)
		}
	case *ast.SliceNode:
		// Slicing a nil value fails the same way indexing it does.
		guardNode(node, n.Node, &ast.NilNode{})
	}
}

// guardMember makes a member access nil-safe. `meta.owner` (and `risks[0]`,
// also a member node) on a requirement without meta must read as nil instead of
// failing, which is what optional chaining expresses: the chain is what makes
// the nil test exact and single-evaluation.
func guardMember(node *ast.Node, n *ast.MemberNode) {
	if n.Method || n.Optional {
		// A method is called on a value that is already a predicate operand,
		// and `x?.y` is nil-safe by construction (the parser wrapped it in a
		// chain node of its own).
		return
	}
	n.Optional = true
	var guarded ast.Node = &ast.ChainNode{Node: n}
	if _, literalKey := n.Property.(*ast.StringNode); !literalKey {
		// `arr[idx]` cannot be read when the index itself is absent; a constant
		// key cannot be.
		test := nilTest(n.Property)
		if test != nil {
			guarded = conditional(test, &ast.NilNode{}, guarded)
		}
	}
	*node = guarded
}

// guardBinary guards a binary operator whose nil operand would panic.
func guardBinary(node *ast.Node, n *ast.BinaryNode) {
	// `x == nil` (and `x != nil`) is how an expression handles absence; it must
	// keep its own answer.
	if isNilLiteral(n.Left) || isNilLiteral(n.Right) {
		return
	}
	if !isIn(n.Operator, nilComparedOps) {
		// Arithmetic is guarded by the operator that consumes it, whose test
		// reaches through the chain to the operands that can actually be nil:
		// `version + 1 > 3` is one test, not one guard per `+`.
		return
	}
	*node = guardOperands(*node, n.Left, n.Right, &ast.BoolNode{Value: false})
}

// guardNode wraps node in `<operand> == nil ? fallback : node`, or leaves it
// alone when the operand can never be nil.
func guardNode(node *ast.Node, operand ast.Node, fallback ast.Node) {
	if test := nilTest(operand); test != nil {
		*node = conditional(test, fallback, *node)
	}
}

// guardOperands wraps a binary node once, testing both operands, or returns it
// unchanged when neither can be nil.
func guardOperands(node ast.Node, left, right ast.Node, fallback ast.Node) ast.Node {
	if test := orTest(nilTest(left), nilTest(right)); test != nil {
		return conditional(test, fallback, node)
	}
	return node
}

// nilBuiltinFallback returns the value that stands in for a builtin's absent
// collection operand: a boolean predicate answers false, a value builder
// answers nil, which the operator above neutralizes in turn. Every builtin here
// panics on a nil collection; a builtin that handles nil itself (toJSON, get,
// string, …) is left alone so its own answer survives.
func nilBuiltinFallback(name string) (ast.Node, bool) {
	switch name {
	case "any", "all", "none", "one":
		return &ast.BoolNode{Value: false}, true
	case "count", "filter", "map", "sum", "sortBy", "find", "findIndex", "findLast",
		"findLastIndex", "groupBy", "reduce", "len", "first", "last", "take",
		"keys", "values", "reverse", "uniq", "join", "max", "min", "mean", "median":
		return &ast.NilNode{}, true
	}
	return nil, false
}

// nilTest returns an expression that is true exactly when n can evaluate to nil,
// or nil when n can never be nil.
//
// A guard this pass already emitted answers from its own condition instead of
// re-evaluating what it guards: `Cond{c, nil, e}` is nil when c holds or when e
// is. That is what keeps a guarded chain linear — the test reads the conditions,
// never the accumulated expression.
func nilTest(n ast.Node) ast.Node {
	switch v := n.(type) {
	case *ast.ConditionalNode:
		if !v.Ternary {
			return nilTest(v.Exp2)
		}
		if isNilLiteral(v.Exp1) {
			return orTest(v.Cond, nilTest(v.Exp2))
		}
		return nilTest(v.Exp2)
	case *ast.BinaryNode:
		// Arithmetic is nil only through an operand; a comparison, a logic
		// operator or a string predicate always answers with a bool. Reading
		// through the chain is what lets one guard protect `a + b + c`.
		if isIn(v.Operator, nilArithmeticOps) {
			return orTest(nilTest(v.Left), nilTest(v.Right))
		}
		return nil
	case *ast.NilNode:
		return &ast.BoolNode{Value: true}
	case *ast.BoolNode, *ast.StringNode, *ast.IntegerNode, *ast.FloatNode,
		*ast.ArrayNode, *ast.MapNode:
		return nil
	}
	// An identifier, member access, builtin call or slice answers nil for an
	// absent attribute; asking `x == nil` is how the guarded expression is
	// protected, and it costs one copy of the operand.
	return &ast.BinaryNode{Operator: "==", Left: n, Right: &ast.NilNode{}}
}

// conditional returns `cond ? exp1 : exp2`. Ternary is what expr's `?:` parses
// to, and it requires a bool condition, which every nilTest is.
func conditional(cond, exp1, exp2 ast.Node) ast.Node {
	return &ast.ConditionalNode{Ternary: true, Cond: cond, Exp1: exp1, Exp2: exp2}
}

// orTest returns `a || b`, either side alone when the other can never be true.
func orTest(a, b ast.Node) ast.Node {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	}
	return &ast.BinaryNode{Operator: "||", Left: a, Right: b}
}

// isNilLiteral reports whether n is the literal `nil`.
func isNilLiteral(n ast.Node) bool {
	_, ok := n.(*ast.NilNode)
	return ok
}

func isIn(op string, ops map[string]struct{}) bool {
	_, ok := ops[op]
	return ok
}
