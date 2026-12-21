; Based on the Go queries of nvim-treesitter (Apache-2.0),
; extended for Gloss.

; Forked from tree-sitter-go
; Copyright (c) 2014 Max Brunsfeld (The MIT License)
;
; Identifiers
(type_identifier) @type

(type_spec
  name: (type_identifier) @type.definition)

(field_identifier) @property

(identifier) @variable

(package_identifier) @module

(parameter_declaration
  (identifier) @variable.parameter)

(variadic_parameter_declaration
  (identifier) @variable.parameter)

(label_name) @label

(const_spec
  name: (identifier) @constant)

; Function calls
(call_expression
  function: (identifier) @function.call)

(call_expression
  function: (selector_expression
    field: (field_identifier) @function.method.call))

; Function definitions
(function_declaration
  name: (identifier) @function)

(method_declaration
  name: (field_identifier) @function.method)

(method_elem
  name: (field_identifier) @function.method)

; Constructors
((call_expression
  (identifier) @constructor)
  (#lua-match? @constructor "^[nN]ew.+$"))

((call_expression
  (identifier) @constructor)
  (#lua-match? @constructor "^[mM]ake.+$"))

; Operators
[
  "--"
  "-"
  "-="
  "!"
  "!="
  "..."
  "*"
  "*="
  "/"
  "/="
  "&"
  "&&"
  "&="
  "&^"
  "&^="
  "%"
  "%="
  "^"
  "^="
  "+"
  "++"
  "+="
  "<-"
  "<"
  "<<"
  "<<="
  "<="
  "="
  "=="
  ">"
  ">="
  ">>"
  ">>="
  "|"
  "|="
  "||"
  "~"
] @operator

; Keywords
[
  "break"
  "const"
  "continue"
  "default"
  "defer"
  "goto"
  "in"
  "select"
  "var"
  "val"
  "fallthrough"
  "pub"
  "yield"
  "clone"
  "send"
  "recv"
] @keyword

[
  "type"
  "struct"
  "interface"
  "extend"
  "impl"
] @keyword.type

"fn" @keyword.function

"return" @keyword.return

[
  "go"
  "spawn"
] @keyword.coroutine

"for" @keyword.repeat
"loop" @keyword.repeat

[
  "import"
  "package"
] @keyword.import

[
  "else"
  "case"
  "switch"
  "match"
  "if"
] @keyword.conditional

; Builtin types
[
  "chan"
  "map"
] @type.builtin

((type_identifier) @type.builtin
  (#any-of? @type.builtin
    "any" "bool" "byte" "comparable" "complex128" "complex64" "error" "f32" "f64" "int"
    "i16" "i32" "i64" "i8" "rawptr" "rune" "string" "uint" "u16" "u32" "u64" "u8"
    "uintptr" "void"))

; Builtin functions
((identifier) @function.builtin
  (#any-of? @function.builtin
    "append" "cap" "clear" "close" "complex" "copy" "delete" "imag" "len" "make" "max" "min" "new" "typeof"
    "panic" "print" "println" "real" "recover"))

; Delimiters
[
  "."
  ","
  ":"
  ";"
] @punctuation.delimiter

[
  "("
  ")"
  "{"
  "}"
  "["
  "]"
] @punctuation.bracket

; Literals
(interpreted_string_literal) @string

(raw_string_literal
  "`" @string)

(raw_string_literal_content) @string

(rune_literal) @character

(escape_sequence) @string.escape

(int_literal) @number

(float_literal) @number.float

(imaginary_literal) @number

[
  (true)
  (false)
] @boolean

[
  (nil)
  (iota)
] @constant.builtin

(keyed_element
  .
  (literal_element
    (identifier) @variable.member))

(field_declaration
  name: (field_identifier) @variable.member)

; Comments
(build_constraint) @keyword.directive

(unsafe_block "unsafe" @keyword)

[
  "foreign"
  "extern"
  "export"
  "opaque"
] @keyword

(foreign_function name: (identifier) @function)

(comment) @comment @spell

; Doc Comments
(source_file
  .
  (comment)+ @comment.documentation)

(source_file
  (comment)+ @comment.documentation
  .
  (const_declaration))

(source_file
  (comment)+ @comment.documentation
  .
  (function_declaration))

(source_file
  (comment)+ @comment.documentation
  .
  (type_declaration))

(source_file
  (comment)+ @comment.documentation
  .
  (var_declaration))

; Spell
((interpreted_string_literal) @spell
  (#not-has-parent? @spell import_spec))

; Regex
(call_expression
  (selector_expression) @_function
  (#any-of? @_function
    "regexp.Match" "regexp.MatchReader" "regexp.MatchString" "regexp.Compile" "regexp.CompilePOSIX"
    "regexp.MustCompile" "regexp.MustCompilePOSIX")
  (argument_list
    .
    [
      (raw_string_literal
        (raw_string_literal_content) @string.regexp)
      (interpreted_string_literal
        (interpreted_string_literal_content) @string.regexp)
    ]))

; ---------------------------------------------------------------------------
; Gloss

"enum" @keyword.type

[
  "mut"
  "as"
] @keyword

((identifier) @variable.builtin
  (#eq? @variable.builtin "self"))

(struct_declaration
  name: (type_identifier) @type.definition)

(enum_declaration
  name: (type_identifier) @type.definition)

(interface_declaration
  name: (type_identifier) @type.definition)

(extend_declaration
  name: (type_identifier) @type)

(extend_declaration
  interface: (type_identifier) @type)

(self_parameter
  name: (identifier) @variable.builtin)

(extend_declaration
  name: (generic_type
    type: (type_identifier) @type))

(import_names
  (identifier) @function)

(import_path) @module

"is" @keyword.operator

[
  "echo"
  "todo"
] @keyword.debug

(template_substitution
  [
    "${"
    "}"
  ] @punctuation.special)

[
  "cast"
  "transmute"
  "auto_cast"
] @keyword.operator

[
  "=>"
  "?"
  "?."
  "??"
] @operator

(option_type
  "?" @type)

(call_expression
  function: (optional_chain_expression
    field: (field_identifier) @function.method.call))

(spread_element
  "..." @operator)

(rest_pattern
  "..." @operator)

(variant_identifier) @constructor

(implicit_selector
  "." @punctuation.delimiter)

(tuple_index) @property

(overload_declaration
  name: (identifier) @function)

(overload_declaration
  (identifier) @function)

(arrow_parameter) @variable.parameter

(arrow_parameters
  (identifier) @variable.parameter)

(expression_arm
  "case" @keyword.conditional)

(default_arm
  "default" @keyword.conditional)

(switch_expression
  "switch" @keyword.conditional)

(expression_case
  "if" @keyword.conditional)

(expression_arm
  "if" @keyword.conditional)

((identifier) @variable.builtin
  (#eq? @variable.builtin "context"))

((identifier) @type.builtin
  (#any-of? @type.builtin "Option" "Result"))


(pipe_expression
  "|>" @operator)

(keyed_argument
  label: (field_identifier) @variable.member)


; match arms: _ => ...
(match_arm
  pattern: (identifier) @variable.builtin
  (#eq? @variable.builtin "_"))

(import_all) @character.special

; Pipelines: x |> f and x |> pkg.f call f, x |> f(a) calls f(x, a), and
; x |> _.m(a) calls x.m(a).
(pipe_expression
  right: (identifier) @function.call)

(pipe_expression
  right: (selector_expression
    field: (field_identifier) @function.call))

((pipe_expression
  right: (call_expression
    function: (selector_expression
      operand: (identifier) @variable.builtin)))
  (#eq? @variable.builtin "_"))

(pipe_expression
  "|>" @operator)

; Type parameters and arguments: <> are brackets, not comparisons.
(type_parameter_list [ "<" ">" ] @punctuation.bracket)
(type_arguments [ "<" ">" ] @punctuation.bracket)
(type_instantiation_expression [ "<" ">" ] @punctuation.bracket)
(map_type [ "<" ">" ] @punctuation.bracket)

((type_identifier) @type.builtin
  (#any-of? @type.builtin "Option" "Result" "List" "Map" "void"))

; Types and constants start with a capital letter, functions and
; variables with a small one: Error.NotFound is a type and a variant,
; User(name: "ada") a constructor, Pi a constant.
((identifier) @constructor
  (#lua-match? @constructor "^[A-Z]"))

((call_expression
  function: (identifier) @constructor)
  (#lua-match? @constructor "^[A-Z]"))

((selector_expression
  field: (field_identifier) @constant)
  (#lua-match? @constant "^[A-Z]"))

((selector_expression
  operand: (identifier) @type
  field: (field_identifier) @constructor)
  (#lua-match? @type "^[A-Z]"))

((identifier) @type.builtin
  (#any-of? @type.builtin "Option" "Result" "List" "Map" "void"))

; The prelude's variants, Some(x), None, Ok(x) and Err(e), are colored
; like other variants.
((identifier) @constructor
  (#any-of? @constructor "Some" "None" "Ok" "Err"))

; Option<int>.None: a variant of an instantiated generic enum.
(selector_expression
  operand: (type_instantiation_expression)
  field: (field_identifier) @constructor)

; self as a method's result type, fn set(&self) self
((type_identifier) @type.builtin
  (#eq? @type.builtin "self"))

; Self, the type of an impl block
((type_identifier) @type.builtin
  (#eq? @type.builtin "Self"))

((identifier) @type.builtin
  (#eq? @type.builtin "Self"))

; fn m(self): the receiver, which parses as a parameter of type self
(parameter_declaration
  type: (type_identifier) @variable.builtin
  (#eq? @variable.builtin "self"))

; User.new(...): a static function
(call_expression
  function: (selector_expression
    operand: (identifier) @type
    field: (field_identifier) @function.call)
  (#match? @type "^[A-Z]"))

; impl Shape for Square
(extend_declaration
  "for" @keyword)

; Elements
(element_open name: (_) @tag)
(element_close name: (_) @tag)
(element_self_closing name: (_) @tag)
(qualified_element_name package: (identifier) @module)
(attribute_name) @tag.attribute
(element_open ["<" ">"] @tag.delimiter)
(element_close ["<" "/" ">"] @tag.delimiter)
(element_self_closing ["<" "/" ">"] @tag.delimiter)
(fragment ["<" "/" ">"] @tag.delimiter)
(element_expression ["{" "}"] @punctuation.special)
