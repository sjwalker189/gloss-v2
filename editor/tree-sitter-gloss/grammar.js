/**
 * @file Gloss grammar for tree-sitter
 * @license MIT
 *
 * Gloss is Go with sum types, tuples, unions, arrow functions, pattern
 * matching and an implicit context (see GLOSS.md in the
 * repository). This grammar extends the Go grammar of tree-sitter-go
 * (go.js, MIT, see LICENSE-tree-sitter-go) with the Gloss constructs.
 */

/// <reference types="tree-sitter-cli/dsl" />
// @ts-check

const Go = require("./go");

const terminator = choice(/\n/, ";", "\0");
// Between a struct's fields and an enum's variants: `,` in a file of `;`s.
const memberSep = choice(/\n/, ";", ",", "\0");

const PREC = {
  primary: 7,
  unary: 6,
  comparative: 3,
  arrow: -2,
};

module.exports = grammar(Go, {
  name: "gloss",

  // val is a keyword only where a name follows it, and unsafe and loop
  // only before {; the text of a template is one token, so that no comment
  // or attribute starts in it (src/scanner.c).
  externals: ($) => [$._val, $._pipe_newline, $._unsafe, $._line_continue, $._loop, $._template_text],

  // A line break before a line that continues an expression (it starts
  // with . && || or ??) doesn't end the statement: a method chain can
  // lead its lines (src/scanner.c).
  //
  // An attribute, @name or @name(args), goes before a declaration, a
  // method, a field or a variant. It is read as one token wherever it
  // stands, as a comment is: the compiler's parser says where it may.
  //
  // A linker directive of the tree's own lowest packages, #cgo_import_dynamic
  // and its like, is a line of its own, read the same way.
  extras: ($, original) => original.concat([$._line_continue, $.attribute, $.linker_directive]),

  reserved: {
    // Go's keywords, with `fn` for `func`.
    global: ($) => [
      "break",
      "default",
      "fn",
      "interface",
      "select",
      "case",
      "defer",
      "go",
      "map",
      "struct",
      "chan",
      "else",
      "goto",
      "package",
      "switch",
      "const",
      "fallthrough",
      "if",
      "type",
      "continue",
      "for",
      "import",
      "return",
      "var",
    ],
    // After `.` (and as a method name) any keyword is a name: xs.map(f)
    properties: ($) => [],
  },

  conflicts: ($, original) =>
    original.concat([
      [$.call_expression, $.binary_expression, $.cast_expression],
      [$.call_expression, $.binary_expression],
      [$.call_expression, $.binary_expression, $.echo_expression],
      [$.call_expression, $.binary_expression, $.clone_expression],
      [$.call_expression, $.unary_expression, $.binary_expression],
      [$.parameter_declaration, $._expression],
      [$.parameter_declaration, $._simple_type, $._expression],
      [$._expression, $.arrow_parameters],
      [$.literal_value, $.block],
      [$._expression, $._array_length],
      [$._expression, $.array_length],
      [$._simple_type, $.union_type],
      [$.type_elem, $.union_type],
      [$.parenthesized_expression, $.tuple_expression],
      [$.parenthesized_type, $.tuple_type],
      [$.composite_literal, $._expression],
      [$.composite_literal, $.implicit_selector],
      [$.tuple_type, $.tuple_expression],
      [$._simple_type, $._expression, $.arrow_parameters],
      [$.parameter_declaration, $._simple_type, $._expression, $.arrow_parameters],
      [$.parameter_declaration, $._simple_type, $.generic_type, $._expression],
      [$.parameter_declaration, $.parenthesized_type],
      [$.parameter_declaration, $.tuple_type],
      [$._simple_type, $.qualified_type],
      [$.parameter_declaration],
      [$._simple_type, $.arrow_parameters],
      [$.parameter_declaration, $._simple_type, $.arrow_parameters],
      [$.parameter_declaration, $.generic_type],
      [$.parameter_list, $.tuple_type],
      [$.expression_statement, $.default_arm],
      [$.expression_statement, $.expression_arm],
      [$.labeled_statement, $.empty_labeled_statement, $._expression],
      [$.expression_list, $.literal_element],
      [$.expression_statement, $.literal_element],
      [$.for_clause],
      [$.type_parameter_declaration, $._simple_type],
      [$.expression_list, $.if_statement],
      [$.expression_list, $.for_statement],
      [$.expression_list],
      [$._expression, $.union_type],
      [$.type_instantiation_expression, $.union_type],
      [$._expression, $.type_instantiation_expression],
      [$.type_conversion_expression, $.union_type],
      [$.expression_statement, $.send_statement],
      [$.expression_list, $.expression_statement],
      [$.return_statement],
      [$.continue_statement],
      [$.break_statement],
      [$.union_type, $.match_arm],
      [$.arrow_parameters, $.tuple_expression],
      [$.variadic_parameter_declaration, $._expression],
      [$.var_spec, $.parameter_declaration, $.variadic_parameter_declaration],
      [$.tuple_type, $.arrow_parameters, $.tuple_expression],
      [$.var_spec, $._simple_type, $._expression],
      [$.var_spec, $._expression],
      [$.var_spec, $.parameter_declaration, $._simple_type, $._expression],
      [$.var_spec, $.parameter_declaration, $._simple_type, $._expression, $.arrow_parameters],
      [$.var_spec, $._simple_type],
      [$.var_spec, $.parameter_declaration, $._expression],
      [$.var_spec, $.parameter_declaration],
      [$.var_spec, $.parameter_declaration, $._simple_type, $.arrow_parameters],
      [$.parameter_declaration, $.expression_list],
      [$.special_argument_list, $.tuple_type],
      [$.parenthesized_type, $.special_argument_list],
      [$._statement, $._expression],
      [$.break_statement, $._expression],
      [$.field_declaration],
      [$.break_statement, $._expression, $.qualified_type],
      [$._simple_type, $.generic_type, $.break_statement, $._expression],
      [$._simple_type, $.break_statement, $._expression],
      [$._expression, $.match_arm],
      [$.for_statement, $._expression],
      [$.defer_statement, $._expression],
      [$._expression, $.rest_pattern],
      // case ( and default ( start a clause of a switch or a call.
      [$.argument_list, $.tuple_expression],
      [$.argument_list, $.tuple_type, $.tuple_expression],
      [$.parenthesized_expression, $._argument],
      [$._argument, $.tuple_expression],
      [$._simple_type, $._element_name],
      [$._element_name, $.array_length],
      [$.default_case, $.default_arm],
      [$.default_case],
      [$.expression_case, $.expression_arm],
      [$.communication_case],
      [$.qualified_type, $.qualified_element_name],
      [$.labeled_statement, $.empty_labeled_statement],
      [$.statement_list],
      [$.expression_case],
      [$.type_case],
    ]),

  rules: {
    // A Gloss file holds declarations only (Go's grammar also accepts
    // statements, which would make `fn (r T) map[...]` ambiguous).
    source_file: ($) =>
      seq(
        optional(seq($.build_constraint, terminator)),
        repeat(seq(choice($._top_level_declaration, $._declaration), terminator)),
        optional(choice($._top_level_declaration, $._declaration)),
      ),

    // @noinline, @deprecated("use f"), @default: see extras.
    // (An argument may be a string with parentheses in it:
    // @linkname("reflect.(*rtype).Align").)
    attribute: (_) =>
      token(seq("@", /[A-Za-z_][A-Za-z0-9_]*/, optional(seq("(", /([^()"\n]|"([^"\\\n]|\\.)*")*/, ")")))),

    // #cgo_import_dynamic libc_open open "/usr/lib/libSystem.B.dylib"
    linker_directive: (_) => token(seq("#cgo_", /[^\n]*/)),

    // #embed("file"): the file's text or bytes, a constant.
    embed_expression: ($) => seq("#embed", field("arguments", $.argument_list)),

    // unsafe { ... }: unsafe is a keyword only before { (src/scanner.c).
    unsafe_block: ($) => seq(alias($._unsafe, "unsafe"), $.block),

    // The file's build constraint, before its code: #build linux && arm64.
    build_constraint: (_) => token(seq("#build", /[ \t][^\n]*/)),

    // Types are declared keyword first, with their methods in their
    // braces: struct T { ... }; fn (r T) m() is gone.
    _top_level_declaration: ($) =>
      choice(
        $.package_clause,
        $.function_declaration,
        $.import_declaration,
        $.overload_declaration,
        $.struct_declaration,
        $.enum_declaration,
        $.interface_declaration,
        $.extend_declaration,
        $.foreign_import_declaration,
        $.foreign_declaration,
      ),

    // foreign import libc "system:c"
    foreign_import_declaration: ($) =>
      seq("foreign", "import", field("name", $.identifier), field("path", $._string_literal)),

    // foreign libc { fn strlen(s c.cstring) c.size_t }
    foreign_declaration: ($) =>
      seq(
        "foreign",
        field("library", $.identifier),
        "{",
        optional(
          seq(
            $.foreign_function,
            repeat(seq(terminator, $.foreign_function)),
            optional(terminator),
          ),
        ),
        "}",
      ),

    foreign_function: ($) =>
      seq(
        "fn",
        field("name", $.identifier),
        field("parameters", $.parameter_list),
        field("result", optional($._result)),
      ),

    // import std.fmt, import std.text as t, import std.ui.html.{Div, P},
    // import std.ui.html.*
    //
    // And the string imports of Gloss before 1.0, which the compiler
    // reports as errors: import "fmt" as format, import "fmt" as
    // { printf, println }, import "fmt" as *, and the group import ( ).
    // The grammar keeps them, so that a file that still has them is
    // highlighted (the path as a string) while its imports are rewritten.
    import_spec: ($) =>
      choice(
        seq(
          field("path", $._string_literal),
          optional(
            seq(
              "as",
              field(
                "name",
                choice($.blank_identifier, $._package_identifier, $.import_names, $.import_all),
              ),
            ),
          ),
        ),
        seq(
          field("path", $.import_path),
          optional(
            choice(
              seq(".", field("name", choice($.import_names, $.import_all))),
              seq("as", field("name", choice($.blank_identifier, $._package_identifier))),
            ),
          ),
        ),
      ),

    // std.ui.html: a dotted import path, one token.
    import_path: (_) => token(seq(/[A-Za-z_][A-Za-z0-9_]*/, repeat(seq(".", /[A-Za-z_][A-Za-z0-9_]*/)))),

    import_all: (_) => "*",

    import_names: ($) =>
      seq("{", commaSep1(choice($.identifier, alias("select", $.identifier))), optional(","), "}"),

    // pub struct Counter[T any] { n int; pub mut fn inc() { self.n++ } }
    struct_declaration: ($) =>
      seq(
        optional("pub"),
        optional("opaque"),
        optional("extern"),
        "struct",
        field("name", alias($.identifier, $.type_identifier)),
        field("type_parameters", optional($.type_parameter_list)),
        field("body", $.struct_body),
      ),

    struct_body: ($) =>
      seq(
        "{",
        optional(
          seq($._struct_member, repeat(seq(memberSep, $._struct_member)), optional(memberSep)),
        ),
        "}",
      ),

    _struct_member: ($) => choice($.field_declaration, $.method_declaration),

    field_declaration_list: ($) =>
      seq(
        "{",
        optional(seq($.field_declaration, repeat(seq(memberSep, $.field_declaration)), optional(memberSep))),
        "}",
      ),

    // enum Shape { Circle(r float); Empty; fn area() float { ... } }
    enum_declaration: ($) =>
      seq(
        optional("pub"),
        optional("opaque"),
        "enum",
        field("name", alias($.identifier, $.type_identifier)),
        field("type_parameters", optional($.type_parameter_list)),
        field("body", $.enum_body),
      ),

    enum_body: ($) =>
      seq(
        "{",
        optional(
          seq(
            choice($.variant, $.method_declaration),
            repeat(seq(memberSep, choice($.variant, $.method_declaration))),
            optional(memberSep),
          ),
        ),
        "}",
      ),

    // interface Reader { read(p []byte) Result[int, error] }
    interface_declaration: ($) =>
      seq(
        optional("pub"),
        "interface",
        field("name", alias($.identifier, $.type_identifier)),
        field("type_parameters", optional($.type_parameter_list)),
        field("body", $.interface_body),
      ),

    interface_body: ($) =>
      seq(
        "{",
        optional(
          seq($._interface_elem, repeat(seq(terminator, $._interface_elem)), optional(terminator)),
        ),
        "}",
      ),

    // extend File { fn readdir() ... }: methods of a type of the package
    // declared in another file; extend Square: Shape { ... } also declares
    // the interfaces the type implements. Of any other type (extend string,
    // extend Door<Closed>, extend<T Number> List<T>): extension methods
    // impl User { ... }, impl<T> Box<T> { ... }, impl Shape for Sq { ... },
    // and the older extend T { ... } and extend T: I, J { ... }.
    extend_declaration: ($) =>
      seq(
        choice("impl", "extend"),
        field("type_parameters", optional($.type_parameter_list)),
        choice(
          seq(field("interface", $._type), "for", field("name", $._type)),
          seq(field("name", $._type), optional(seq(":", commaSep1(field("interface", $._type))))),
        ),
        field("body", $.method_block),
      ),

    // (&self, x int): a method's receiver, first. (A plain self parses
    // as a parameter of type self.)
    parameter_list: ($) =>
      seq(
        "(",
        optional(
          seq(
            choice(
              seq($.self_parameter, repeat(seq(",", choice($.parameter_declaration, $.variadic_parameter_declaration)))),
              commaSep1(choice($.parameter_declaration, $.variadic_parameter_declaration)),
            ),
            optional(","),
          ),
        ),
        ")",
      ),

    self_parameter: ($) => seq("&", field("name", $.identifier)),

    // type Celsius float { fn fahrenheit() float { ... } }
    method_block: ($) =>
      seq(
        "{",
        optional(
          seq(
            $.method_declaration,
            repeat(seq(terminator, $.method_declaration)),
            optional(terminator),
          ),
        ),
        "}",
      ),

    // pub const (...), pub type T ..., pub var x = 1
    const_declaration: ($, original) => seq(optional("pub"), original),
    type_declaration: ($, original) => seq(optional("pub"), optional("opaque"), original),
    // var x T: the names may be new and make (which Go's grammar keeps
    // for calls) and send and recv (channel directions)
    var_spec: ($) =>
      choice(
        // val x: int = 1, var buf: List<byte>, var a, b: int = 1, 2
        seq(
          commaSep1(
            field("name", choice($.identifier, alias(choice("new", "make", "send", "recv"), $.identifier))),
          ),
          ":",
          field("type", $._type),
          optional(seq("=", field("value", $.expression_list))),
        ),
        seq(
        commaSep1(
          field(
            "name",
            choice($.identifier, alias(choice("new", "make", "send", "recv"), $.identifier)),
          ),
        ),
        choice(
          seq(field("type", $._type), optional(seq("=", field("value", $.expression_list)))),
          seq("=", field("value", $.expression_list)),
        ),
      ),
      ),

    // const Limit: int = 10
    const_spec: ($, original) =>
      choice(
        original,
        seq(field("name", $.identifier), ":", field("type", $._type), "=", field("value", $.expression_list)),
      ),

    // var x: T, var x: T = v; val x: T = v in a function
    var_declaration: ($) =>
      seq(
        optional("pub"),
        choice("var", alias($._val, "val")),
        choice($.var_spec, $.var_spec_list),
      ),
    // pub name T: a struct field visible to other packages
    // name: Type, pub name: Type = v
    field_declaration: ($, original) =>
      choice(
        seq(optional("pub"), original),
        seq(
          optional("pub"),
          field("name", $._field_identifier),
          ":",
          field("type", $._type),
          field("tag", optional($._string_literal)),
          optional(seq("=", field("default", $._expression))),
        ),
      ),

    // fn area = { areaCircle, areaRect }
    overload_declaration: ($) =>
      seq(
        optional("pub"),
        "fn",
        field("name", $.identifier),
        "=",
        "{",
        optional(seq(commaSep1($._expression), optional(","))),
        "}",
      ),

    // type Celsius float { methods }
    type_spec: ($) =>
      prec.right(
        seq(
          field("name", alias($.identifier, $.type_identifier)),
          field("type_parameters", optional($.type_parameter_list)),
          field("type", $._type),
          optional(field("methods", $.method_block)),
        ),
      ),

    _type: ($, original) => choice(original, $.union_type),

    _simple_type: ($, original) => choice(original, $.enum_type, $.tuple_type, $.option_type),

    // ?T, short for Option<T>
    option_type: ($) => prec(PREC.unary, seq("?", field("element", $._type))),

    // int | string | nil
    union_type: ($) =>
      prec.left(seq($._simple_type, repeat1(seq("|", choice($._simple_type, $.nil))))),

    // (int, string), (int,), ()
    tuple_type: ($) =>
      seq(
        "(",
        optional(seq($._type, choice(seq(",", commaSep1($._type), optional(",")), ","))),
        ")",
      ),

    // enum { Circle{ r float64 }; Rect(float64, float64); Empty }
    enum_type: ($) =>
      seq(
        "enum",
        "{",
        optional(
          seq($.variant, repeat(seq(choice(/\n/, ";", ","), $.variant)), optional(choice(/\n/, ";", ","))),
        ),
        "}",
      ),

    // Circle(r float64), Num(int, string), Empty
    variant: ($) =>
      seq(
        field("name", alias($.identifier, $.variant_identifier)),
        optional(
          choice(field("fields", $.parameter_list), field("fields", $.field_declaration_list)),
        ),
      ),

    // In a type's braces: pub mut fn push(x T), fn map[U any](f fn(T) U) Seq[U]
    method_declaration: ($) =>
      prec.right(
        1,
        seq(
          optional("pub"),
          optional("mut"),
          "fn",
          field("name", alias(reserved("properties", $.identifier), $.field_identifier)),
          field("type_parameters", optional($.type_parameter_list)),
          field("parameters", $.parameter_list),
          field("result", optional($._result)),
          field("body", optional($.block)),
        ),
      ),

    // A result type may be a union: fn f() int | nil
    _result: ($) => choice($.parameter_list, $._simple_type, $.union_type),

    function_declaration: ($) =>
      prec.right(
        1,
        seq(
          optional(choice("pub", "export")),
          "fn",
          // Any keyword can name a function: pub fn is, pub fn default
          field("name", reserved("properties", $.identifier)),
          field("type_parameters", optional($.type_parameter_list)),
          field("parameters", $.parameter_list),
          field("result", optional($._result)),
          field("body", optional($.block)),
        ),
      ),

    func_literal: ($) =>
      seq(
        "fn",
        field("parameters", $.parameter_list),
        field("result", optional($._result)),
        field("body", $.block),
      ),

    _expression: ($, original) =>
      choice(
        original,
        // `send` and `recv` are keywords only before `chan`: send = n
        alias(choice("send", "recv"), $.identifier),
        // select(ch.onReceive(f), ...): sync's select, imported by name
        prec(1, alias("select", $.identifier)),
        $.arrow_function,
        $.embed_expression,
        $.object_literal,
        $.tuple_expression,
        $.tuple_index_expression,
        $.implicit_selector,
        $.try_expression,
        $.optional_chain_expression,
        $.coalesce_expression,
        $.switch_expression,
        $.is_expression,
        $.cast_expression,
        $.echo_expression,
        $.todo_expression,
        $.pipe_expression,
        $.list_literal,
        $.clone_expression,
        $.match_expression,
        $.element,
        $.fragment,
        // In a file of `;`s, as in Rust: if/else and a loop are values.
        // (So is a block: here it reads as an object literal.)
        prec.dynamic(-1, alias($.if_statement, $.if_expression)),
        alias($.loop_statement, $.loop_expression),
      ),

    // loop { ... break value; }: loop is a keyword only before {
    // (src/scanner.c), and a name elsewhere.
    loop_statement: ($) => seq(alias($._loop, "loop"), field("body", $.block)),

    // break, break label, break value (a loop's value)
    break_statement: ($) =>
      seq("break", optional(choice(prec.dynamic(1, alias($.identifier, $.label_name)), $._expression))),

    // Field names may be keywords: struct { type string; for string }
    _field_identifier: ($) => alias(reserved("properties", $.identifier), $.field_identifier),

    // Elements, as in JSX: <Div class="x" onClick={f}>text {x}</Div>
    element: ($) =>
      choice(
        seq($.element_open, repeat($._element_child), $.element_close),
        $.element_self_closing,
      ),
    fragment: ($) => seq("<", ">", repeat($._element_child), "<", "/", ">"),
    element_open: ($) => seq("<", field("name", $._element_name), repeat($.element_attribute), ">"),
    element_close: ($) => seq("<", "/", field("name", $._element_name), ">"),
    element_self_closing: ($) =>
      seq("<", field("name", $._element_name), repeat($.element_attribute), "/", ">"),
    _element_name: ($) => choice($.identifier, $.qualified_element_name),
    qualified_element_name: ($) =>
      seq(field("package", $.identifier), ".", field("name", $.identifier)),
    // Attribute names may be keywords and hold dashes: type, data-id
    element_attribute: ($) =>
      seq(
        field("name", $.attribute_name),
        optional(
          seq("=", field("value", choice($.interpreted_string_literal, $.element_expression))),
        ),
      ),
    attribute_name: (_) => /[A-Za-z_][A-Za-z0-9_]*(-[A-Za-z0-9_]+)*/,
    element_expression: ($) =>
      seq("{", optional(choice($._expression, prec.dynamic(-1, alias($.block, $.block_expression)))), "}"),
    element_text: (_) => token(prec(-1, /[^{}<>]+/)),
    _element_child: ($) => choice($.element_text, $.element_expression, $.element, $.fragment),

    // Type parameters and arguments are written in angle brackets:
    // fn f<T any>, List<int>, Map<K, V>, Array<u8, 4>.
    // T any; a constant parameter, N const int; and a bare name, the
    // parameter of an impl: impl<T, N> Ring<T, N>.
    type_parameter_declaration: ($) =>
      seq(
        field("name", $.identifier),
        optional(seq(optional("const"), field("type", alias($.type_elem, $.type_constraint)))),
      ),

    type_parameter_list: ($) =>
      seq("<", commaSep1($.type_parameter_declaration), optional(","), ">"),

    // An Array's length is a constant: Array<u8, 4>, Array<int, N * 2>,
    // Array<int, _>.
    type_arguments: ($) =>
      prec.dynamic(2, seq("<", commaSep1(choice($.type_elem, $._array_length)), optional(","), ">")),

    // A constant parameter's argument may be a bool: describe<32, true>().
    _array_length: ($) =>
      choice($.int_literal, $.true, $.false, $.parenthesized_expression, $.array_length),

    // N * 2, 1 << 4: arithmetic, which a > would end.
    array_length: ($) =>
      prec.left(
        seq(
          choice($.int_literal, $.identifier, $.parenthesized_expression, $.array_length),
          choice("*", "/", "%", "<<", "+", "-", "&"),
          choice($.int_literal, $.identifier, $.parenthesized_expression),
        ),
      ),

    // As in the compiler, a < that can start type arguments does:
    // Option<int>.None, f(a < b, c > (d)).
    type_instantiation_expression: ($) =>
      prec.dynamic(
        3,
        seq(
          // (A method's too, box().convert<int>, xs.map<string>.)
          field("type", choice($._type, $.selector_expression)),
          "<",
          commaSep1(choice($._type, $.int_literal, $.true, $.false)),
          optional(","),
          ">",
        ),
      ),

    map_type: ($) =>
      prec.dynamic(1, seq("map", "<", field("key", $._type), ",", field("value", $._type), ">")),

    // match x { Circle(r) => r * r, Rect(w, h) if w == h => w * w, _ => 0 }
    // As a statement, an arm is a statement or a block.
    match_expression: ($) =>
      prec(
        PREC.primary,
        seq("match", field("value", $._expression), "{", repeat($.match_arm), "}"),
      ),

    match_arm: ($) =>
      seq(
        field("pattern", sep1(choice($._expression, $._type), "|")),
        optional(
          seq("if", field("guard", choice($._expression, prec.dynamic(-1, alias($.block, $.block_expression))))),
        ),
        "=>",
        field(
          "body",
          choice(
            $.block,
            $._simple_statement,
            $.return_statement,
            $.break_statement,
            $.continue_statement,
            $.for_statement,
          ),
        ),
        optional(choice(",", /\n/, ";")),
      ),

    // fn(int) string
    function_type: ($) =>
      prec.right(
        seq(
          "fn",
          field("parameters", $.parameter_list),
          field("result", optional(choice($.parameter_list, $._simple_type))),
        ),
      ),

    // chan[T], send chan[T], recv chan[T] (and Go's chan T, chan<- T,
    // <-chan T)
    channel_type: ($) =>
      prec.left(
        choice(
          prec.dynamic(1, seq("chan", "[", field("value", $._type), "]")),
          prec(
            1,
            seq(
              field("direction", choice("send", "recv")),
              "chan",
              "[",
              field("value", $._type),
              "]",
            ),
          ),
          seq("chan", field("value", $._type)),
          seq("chan", "<-", field("value", $._type)),
          prec(PREC.unary, seq("<-", "chan", field("value", $._type))),
          // send chan T is always a direction, never a parameter named send
          prec(1, seq(field("direction", choice("send", "recv")), "chan", field("value", $._type))),
        ),
      ),

    // make and new take a type first, or are functions of the program's as
    // any other name: make(List<int>, 3), make(1, b: 2).
    special_argument_list: ($) =>
      choice(
        prec.dynamic(10, seq("(", $._type, repeat(seq(",", $._argument)), optional(","), ")")),
        seq("(", optional(seq($._argument, repeat(seq(",", $._argument)), optional(","))), ")"),
      ),

    _argument: ($) =>
      choice(
        $._expression,
        prec.dynamic(-1, alias($.block, $.block_expression)),
        $.variadic_argument,
        $.spread_element,
        $.keyed_argument,
      ),

    // chan T(n), chan T(), struct{ ... }(a, b): a type is its own
    // constructor. default(2), case(1): the words are names before a ( or
    // type arguments, but where a switch's clause may start.
    call_expression: ($, original) =>
      choice(
        original,
        prec(
          PREC.primary,
          seq(
            field("function", choice($.channel_type, $.struct_type, $.map_type)),
            field("arguments", $.argument_list),
          ),
        ),
        prec.dynamic(
          -1,
          prec(
            PREC.primary,
            seq(
              field("function", alias(choice("default", "case"), $.identifier)),
              field("type_arguments", optional($.type_arguments)),
              field("arguments", $.argument_list),
            ),
          ),
        ),
      ),

    // fn f(recv Ref[T]): `send` and `recv` are names except before `chan`
    parameter_declaration: ($) =>
      choice(
        // fn dial(host: string, port: int = 80)
        seq(
          field("name", choice($.identifier, alias(choice("send", "recv"), $.identifier))),
          ":",
          field("type", $._type),
          optional(seq("=", field("default", $._expression))),
        ),
        seq(
          optional(
            commaSep1(
              field("name", choice($.identifier, alias(choice("send", "recv"), $.identifier))),
            ),
          ),
          field("type", $._type),
          optional(seq("=", field("default", $._expression))),
        ),
      ),

    // xs: ...int, or the older xs ...int
    variadic_parameter_declaration: ($, original) =>
      choice(original, seq(field("name", $.identifier), ":", "...", field("type", $._type))),

    // interface { pub read(p []byte) Result[int, error] }
    // describe() string { ... }: a default method, with a body
    method_elem: ($) =>
      seq(
        optional("pub"),
        optional("mut"),
        optional("fn"),
        field("name", $._field_identifier),
        field("parameters", $.parameter_list),
        field("result", optional(choice($.parameter_list, $._simple_type))),
        optional(field("body", $.block)),
      ),

    // xs.map(f), x.select(f): any keyword can follow `.`
    selector_expression: ($) =>
      prec(
        PREC.primary,
        seq(
          field("operand", $._expression),
          ".",
          field("field", alias(reserved("properties", $.identifier), $.field_identifier)),
        ),
      ),

    // clone x
    // ~x is ^x.
    unary_expression: ($) =>
      prec(
        PREC.unary,
        seq(
          field("operator", choice("+", "-", "!", "^", "~", "*", "&", "<-")),
          field("operand", $._expression),
        ),
      ),

    clone_expression: ($) => prec.right(PREC.unary, seq("clone", field("operand", $._expression))),

    // go f(x), go { ... }
    go_statement: ($) =>
      prec(
        1,
        choice(
          prec.dynamic(10, seq("go", field("body", $.block))),
          seq("go", field("body", $._expression)),
        ),
      ),

    // defer f(x), defer { ... }
    defer_statement: ($) =>
      choice(
        prec.dynamic(10, seq("defer", field("body", $.block))),
        seq("defer", field("body", $._expression)),
      ),

    // yield v; struct T {...} in a function
    _statement: ($, original) =>
      choice(
        original,
        $.yield_statement,
        $.loop_statement,
        $.unsafe_block,
        $.struct_declaration,
        $.enum_declaration,
        $.interface_declaration,
      ),

    // yield v, yield k, v, yield ...xs
    yield_statement: ($) => seq("yield", field("value", choice($.expression_list, $.spread_element))),

    // xs |> map(f) |> strings.Join(_, ", "), and a pipeline continued
    // on the next lines, each step starting with |> (the newline before
    // it, and any blank or comment lines, belong to the operator, so they
    // don't end the statement).
    pipe_expression: ($) =>
      prec.left(
        PREC.comparative,
        seq(
          field("left", $._expression),
          field("operator", choice("|>", alias($._pipe_newline, "|>"))),
          field("right", $._expression),
        ),
      ),

    // User(name: "ada"), and the shorthand f(:a) for f(a: a)
    keyed_argument: ($) =>
      choice(
        seq(
          // Predeclared words are names here: sync.Pool(new: f), Node(true: x)
          field(
            "label",
            alias(
              choice(
                reserved("properties", $.identifier),
                "new",
                "make",
                "true",
                "false",
                "iota",
                "nil",
                "send",
                "recv",
                "default",
                "case",
              ),
              $.field_identifier,
            ),
          ),
          ":",
          field("value", $._expression),
        ),
        seq(":", field("label", alias($.identifier, $.field_identifier))),
      ),

    // [1, 2, 3], []; as a pattern, [first, ...rest], [a, ..., z]
    list_literal: ($) =>
      prec(
        -1,
        seq(
          "[",
          optional(seq(commaSep1(choice($._expression, $.rest_pattern, $.spread_element)), optional(","))),
          "]",
        ),
      ),

    // ...rest or ... in a list pattern
    rest_pattern: ($) => seq("...", optional(field("name", $.identifier))),

    // "text": as Go's, but it may span lines.
    interpreted_string_literal: ($) =>
      seq(
        '"',
        repeat(
          choice(
            alias(token.immediate(prec(1, /[^"\\]+/)), $.interpreted_string_literal_content),
            $.escape_sequence,
          ),
        ),
        token.immediate('"'),
      ),

    // `text ${expr} text`: a raw string with substitutions. As in the
    // compiler, \ escapes only $ (\${ is a literal ${); elsewhere a
    // backslash is itself, also just before the closing `.
    raw_string_literal: ($) =>
      seq(
        "`",
        repeat(
          choice(
            alias($._template_text, $.raw_string_literal_content),
            $.template_substitution,
          ),
        ),
        token.immediate("`"),
      ),

    template_substitution: ($) =>
      seq(token.immediate("${"), field("expression", $._expression), "}"),

    // echo x
    echo_expression: ($) =>
      prec.right(PREC.unary - 1, seq("echo", field("operand", $._expression))),

    // todo, todo "message"
    todo_expression: ($) => prec.right(seq("todo", optional(field("message", $._string_literal)))),

    // x => x * 2, (a, b int) => { ... }
    arrow_function: ($) =>
      prec.right(
        PREC.arrow,
        seq(
          field("parameters", choice(alias($.identifier, $.arrow_parameter), $.arrow_parameters)),
          "=>",
          field("body", choice(prec.dynamic(10, $.block), $._expression)),
        ),
      ),

    arrow_parameters: ($) =>
      seq(
        "(",
        optional(
          seq(commaSep1(choice($.identifier, $.parameter_declaration, $.variadic_parameter_declaration)), optional(",")),
        ),
        ")",
      ),

    // (1, "a"), (x,), ()
    tuple_expression: ($) =>
      seq(
        "(",
        optional(
          seq($._expression, choice(seq(",", commaSep1($._expression), optional(",")), ",")),
        ),
        ")",
      ),

    // t.0
    tuple_index_expression: ($) =>
      prec(
        PREC.primary,
        seq(
          field("operand", $._expression),
          field("index", alias(token.immediate(/\.[0-9]+/), $.tuple_index)),
        ),
      ),

    // .Some
    implicit_selector: ($) =>
      prec(PREC.primary, seq(".", field("name", alias($.identifier, $.variant_identifier)))),

    // f()?
    try_expression: ($) => prec(PREC.primary, seq(field("operand", $._expression), "?")),

    // user?.address: None if user is None
    optional_chain_expression: ($) =>
      prec(
        PREC.primary,
        seq(
          field("operand", $._expression),
          "?.",
          field(
            "field",
            choice(alias(reserved("properties", $.identifier), $.field_identifier), $.int_literal),
          ),
        ),
      ),

    // name ?? "anon": the Option's value, or else the default
    coalesce_expression: ($) =>
      prec.left(1, seq(field("left", $._expression), "??", field("right", choice($._expression, prec.dynamic(-1, alias($.block, $.block_expression)))))),

    // x is string
    is_expression: ($) =>
      prec.left(
        PREC.comparative,
        seq(field("operand", $._expression), "is", field("type", choice($._type, $.nil))),
      ),

    // transmute(u64) f
    cast_expression: ($) =>
      prec.right(
        PREC.unary,
        seq(
          field("operator", "transmute"),
          "(",
          field("type", $._type),
          ")",
          field("operand", $._expression),
        ),
      ),

    // switch s { case .Circle{r}: r * r; default: 0 }
    switch_expression: ($) =>
      prec(
        PREC.primary,
        seq(
          "switch",
          optional(seq(field("initializer", $._simple_statement), ";")),
          field("value", optional($._expression)),
          "{",
          repeat(choice($.expression_arm, $.default_arm)),
          "}",
        ),
      ),

    // {x: 1}, {...s, x: 1}, {1, 2}, {"a": 1}, {}: an object literal,
    // whose type comes from its context
    object_literal: ($) => prec(-2, field("body", $.literal_value)),

    // A case of a switch on a union may be a type.
    pattern_list: ($) => commaSep1(choice($._expression, $._type)),

    expression_arm: ($) =>
      seq(
        "case",
        field("pattern", $.pattern_list),
        optional(seq("if", field("guard", $._expression))),
        ":",
        field("value", $._expression),
        optional(choice(/\n/, ";")),
      ),

    default_arm: ($) =>
      seq("default", ":", field("value", $._expression), optional(choice(/\n/, ";"))),

    // case .Rect{w, h} if w == h:
    expression_case: ($) =>
      seq(
        "case",
        field("value", $.pattern_list),
        optional(seq("if", field("guard", $._expression))),
        ":",
        optional($.statement_list),
      ),

    // .Circle{r: 1}, {x: 1}
    composite_literal: ($, original) =>
      choice(
        original,
        prec(-1, seq(field("type", $.implicit_selector), field("body", $.literal_value))),
      ),

    literal_element: ($, original) => choice(original, $.spread_element),

    // if val Some(x) = opt { ... } else { ... }
    if_statement: ($) =>
      seq(
        "if",
        choice(
          seq(
            optional(seq(field("initializer", $._simple_statement), ";")),
            field("condition", $._expression),
          ),
          seq(
            alias($._val, "val"),
            field("pattern", $._expression),
            "=",
            field("value", $._expression),
          ),
        ),
        field("consequence", $.block),
        optional(seq("else", field("alternative", choice($.block, $.if_statement)))),
      ),

    // for val Some(e) = cur { ... }: loops while the pattern matches
    for_statement: ($) =>
      seq(
        "for",
        optional(
          choice(
            $._expression,
            $.for_clause,
            $.range_clause,
            seq(
              alias($._val, "val"),
              field("pattern", $._expression),
              "=",
              field("value", $._expression),
            ),
          ),
        ),
        field("body", $.block),
      ),

    // for k, v in m; for x in xs
    range_clause: ($) => seq(field("left", $.expression_list), "in", field("right", $._expression)),

    // val x = v, var x = v (also in statement headers)
    short_var_declaration: ($) =>
      seq(
        field("keyword", choice(alias($._val, "val"), "var")),
        field("left", $.expression_list),
        "=",
        // val v = { stmts; value } (a file of `;`s)
        field("right", choice($.expression_list, prec.dynamic(-1, alias($.block, $.block_expression)))),
      ),

    // select { case val v = <-ch: ... }
    receive_statement: ($) =>
      seq(
        optional(seq(choice(alias($._val, "val"), "var"), field("left", $.expression_list), "=")),
        field("right", $._expression),
      ),

    // switch val x = y.(type) (the base layer)
    _type_switch_header: ($) =>
      seq(
        optional(seq(field("initializer", $._simple_statement), ";")),
        optional(seq(alias($._val, "val"), field("alias", $.expression_list), "=")),
        field("value", $._expression),
        ".",
        "(",
        "type",
        ")",
      ),

    // ...src
    spread_element: ($) => seq("...", $._expression),

    argument_list: ($) =>
      seq(
        "(",
        optional(
          seq($._argument, repeat(seq(",", $._argument)), optional(",")),
        ),
        ")",
      ),
  },
});

/**
 * @param {Rule} rule
 * @returns {SeqRule}
 */
function commaSep1(rule) {
  return seq(rule, repeat(seq(",", rule)));
}

/**
 * @param {Rule} rule
 * @param {string} separator
 * @returns {SeqRule}
 */
function sep1(rule, separator) {
  return seq(rule, repeat(seq(separator, rule)));
}
