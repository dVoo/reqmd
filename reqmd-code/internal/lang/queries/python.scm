;; Tree-sitter query for top-level Python symbols.
;;
;; Captures:
;;   @func.decl / @func.name     - every `def` and `async def`
;;   @type.decl / @type.name     - classes
;;   @const.decl / @const.name   - module-level UPPER_CASE identifier assignments
;;
;; Each declaration node is captured exactly once: no pattern is anchored on a
;; container, so the Go-side Parse() never sees one node twice and nothing has
;; to be deduplicated.
;;
;; Method vs. function is decided in Go from the exact parent chain of the
;; captured node: a `def` promoted to a method is the direct child of a `block`
;; whose parent is a `class_definition` (after skipping any
;; `decorated_definition` wrappers). A `def` nested in a function body has a
;; `block` whose parent is that `function_definition`, so it stays a plain
;; function.
;;
;; The same `function_definition` node type is used for both plain `def` and
;; `async def` in tree-sitter-python; the Go-side dispatch does not
;; differentiate between them. A decorated definition needs no pattern of its
;; own: `decorated_definition` wraps the very same function_definition /
;; class_definition node, which the patterns below already match.

;; Every function definition: covers both `def` and `async def`, free
;; functions and methods alike.
(function_definition
  name: (identifier) @func.name) @func.decl

;; Class definitions, decorated or not.
(class_definition
  name: (identifier) @type.name) @type.decl

;; Module-level constant assignments: `FOO = 1` etc. The `assignment`
;; node is wrapped in an `expression_statement`; the LHS is anchored
;; to `identifier` (a subtype of `pattern`) so tuple/list destructuring
;; and attribute targets are excluded. The Go-side parent walk drops
;; matches whose parent chain ends at a class body (those are
;; class-level attributes, not module-level constants).
(expression_statement
  (assignment
    left: (identifier) @const.name)) @const.decl
