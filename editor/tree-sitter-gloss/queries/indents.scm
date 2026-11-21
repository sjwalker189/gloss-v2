; Based on the Go queries of nvim-treesitter (Apache-2.0),
; extended for Gloss.

[
  (import_declaration)
  (const_declaration)
  (var_declaration)
  (type_declaration)
  (func_literal)
  (literal_value)
  (expression_case)
  (communication_case)
  (type_case)
  (default_case)
  (block)
  (call_expression)
  (parameter_list)
  (field_declaration_list)
  (interface_type)
] @indent.begin

(literal_value
  "}" @indent.branch)

(block
  "}" @indent.branch)

(field_declaration_list
  "}" @indent.branch)

(interface_type
  "}" @indent.branch)

(const_declaration
  ")" @indent.branch)

(import_spec_list
  ")" @indent.branch)

(var_spec_list
  ")" @indent.branch)

[
  "}"
  ")"
] @indent.end

(parameter_list
  ")" @indent.branch)

(comment) @indent.ignore

; Gloss
[
  (enum_type)
  (switch_expression)
  (expression_arm)
  (default_arm)
  (arrow_parameters)
  (tuple_expression)
  (overload_declaration)
] @indent.begin

(enum_type
  "}" @indent.branch)

(switch_expression
  "}" @indent.branch)

(overload_declaration
  "}" @indent.branch)
