(function_declaration
  "fn" @context
  name: (identifier) @name) @item

(struct_declaration
  "struct" @context
  name: (type_identifier) @name) @item

(enum_declaration
  "enum" @context
  name: (type_identifier) @name) @item

(interface_declaration
  "interface" @context
  name: (type_identifier) @name) @item

(extend_declaration
  name: (_) @name) @item

(method_declaration
  "fn" @context
  name: (field_identifier) @name) @item

(method_elem
  name: (field_identifier) @name) @item

(const_spec
  name: (identifier) @name) @item
