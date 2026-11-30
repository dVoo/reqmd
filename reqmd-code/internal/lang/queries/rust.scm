;; Tree-sitter query for top-level Rust symbols.
;;
;; Captures:
;;   @func.name / @func.decl      - every `fn` item
;;   @method.name / @method.decl  - trait method signatures (`fn f(&self);`),
;;                                  which are `function_signature_item`s and
;;                                  therefore a different node type from
;;                                  `function_item`; receiver text is fetched in
;;                                  Go via the parent chain walk
;;   @type.name / @type.decl      - struct / enum / trait / union items and
;;                                  `type Foo = ...;` aliases
;;   @const.name / @const.decl    - `const` items
;;   @var.name / @var.decl        - `static` items
;;
;; A `function_item` is captured exactly once, whether it is a free function,
;; an `impl` method or a trait's default method; the Go-side Parse() promotes it
;; to a method when it is the direct child of a `declaration_list` whose parent
;; is an `impl_item` or a `trait_item`, so a `fn` nested in a method body (or a
;; free function inside a `mod`) stays a plain function.
;;
;; The signature pattern stays anchored on `trait_item` on purpose:
;; `function_signature_item` also appears inside `extern "C" { ... }` blocks, so
;; capturing it bare would emit every extern prototype as a free function.

;; Every function item.
(function_item name: (identifier) @func.name) @func.decl

;; Trait method signatures: no body, so they are `function_signature_item`s and
;; no other pattern sees them.
(trait_item
  body: (declaration_list
    (function_signature_item
      name: (identifier) @method.name) @method.decl))

;; Type items.
(struct_item name: (type_identifier) @type.name) @type.decl
(enum_item name: (type_identifier) @type.name) @type.decl
(trait_item name: (type_identifier) @type.name) @type.decl
(union_item name: (type_identifier) @type.name) @type.decl
(type_item name: (type_identifier) @type.name) @type.decl

;; Constants and statics.
(const_item name: (identifier) @const.name) @const.decl
(static_item name: (identifier) @var.name) @var.decl
