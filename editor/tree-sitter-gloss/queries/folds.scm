; Based on the Go queries of nvim-treesitter (Apache-2.0),
; extended for Gloss.

[
  (const_declaration)
  (expression_switch_statement)
  (expression_case)
  (default_case)
  (type_switch_statement)
  (type_case)
  (for_statement)
  (func_literal)
  (function_declaration)
  (if_statement)
  (import_declaration)
  (method_declaration)
  (type_declaration)
  (var_declaration)
  (composite_literal)
  (literal_element)
  (block)
] @fold

; Gloss
[
  (enum_type)
  (struct_declaration)
  (enum_declaration)
  (interface_declaration)
  (method_block)
  (switch_expression)
  (overload_declaration)
] @fold
