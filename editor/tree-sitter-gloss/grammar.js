/**
 * @file Gloss grammar for tree-sitter
 * @license MIT
 *
 * Gloss is Go with sum types, tuples, unions, arrow functions, pattern
 * matching, typestate and an implicit context (see GLOSS.md in the
 * repository). This grammar extends the Go grammar of tree-sitter-go
 * (go.js, MIT, see LICENSE-tree-sitter-go) with the Gloss constructs.
 */

/// <reference types="tree-sitter-cli/dsl" />
// @ts-check

const Go = require('./go');

const PREC = {
  primary: 7,
  unary: 6,
  comparative: 3,
  arrow: -2,
};

module.exports = grammar(Go, {
  name: 'gloss',

  conflicts: ($, original) => original.concat([
    [$.parameter_declaration, $._expression],
    [$.parameter_declaration, $._simple_type, $._expression],
    [$._expression, $.arrow_parameters],
    [$.literal_value, $.block],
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
    [$._simple_type,$.labeled_statement,$.constant_declaration],
    [$.labeled_statement,$.empty_labeled_statement,$._expression,$.constant_declaration],
    [$._expression,$.constant_declaration],
  ]),

  rules: {
    _top_level_declaration: ($, original) => choice(original, $.overload_declaration),

    _declaration: ($, original) => choice(original, $.constant_declaration),

    // Pi :: 3.14, Max : int : 10 (Odin-style constants)
    constant_declaration: $ => prec.dynamic(10, seq(
      field('name', commaSep1($.identifier)),
      ':',
      optional(field('type', $._type)),
      ':',
      field('value', $.expression_list),
    )),

    // func area = { areaCircle, areaRect }
    overload_declaration: $ => seq(
      'func',
      field('name', $.identifier),
      '=',
      '{',
      optional(seq(commaSep1($._expression), optional(','))),
      '}',
    ),

    // type File[S any] move struct { ... }
    type_spec: $ => seq(
      field('name', alias($.identifier, $.type_identifier)),
      field('type_parameters', optional($.type_parameter_list)),
      optional(field('move', 'move')),
      field('type', $._type),
    ),

    _type: ($, original) => choice(original, $.union_type),

    _simple_type: ($, original) => choice(original, $.enum_type, $.tuple_type),

    // int | string | nil
    union_type: $ => prec.left(seq(
      $._simple_type,
      repeat1(seq('|', choice($._simple_type, $.nil))),
    )),

    // (int, string), (int,), ()
    tuple_type: $ => seq(
      '(',
      optional(seq($._type, choice(seq(',', commaSep1($._type), optional(',')), ','))),
      ')',
    ),

    // enum { Circle{ r float64 }; Rect(float64, float64); Empty }
    enum_type: $ => seq(
      'enum',
      '{',
      optional(seq(
        $.variant,
        repeat(seq(choice(/\n/, ';'), $.variant)),
        optional(choice(/\n/, ';')),
      )),
      '}',
    ),

    // Circle(r float64), Num(int, string), Empty
    variant: $ => seq(
      field('name', alias($.identifier, $.variant_identifier)),
      optional(choice(
        field('fields', $.parameter_list),
        field('fields', $.field_declaration_list),
      )),
    ),

    // func (s Slice[T]) Map[U any](f func(T) U) Slice[U] (Go 1.27)
    method_declaration: $ => prec.right(1, seq(
      'func',
      field('receiver', $.parameter_list),
      field('name', alias($.identifier, $.field_identifier)),
      field('type_parameters', optional($.type_parameter_list)),
      field('parameters', $.parameter_list),
      field('result', optional($._result)),
      field('body', optional($.block)),
    )),

    // A result type may be a union: func f() int | nil
    _result: $ => choice($.parameter_list, $._simple_type, $.union_type),

    function_declaration: $ => prec.right(1, seq(
      'func',
      field('name', $.identifier),
      field('type_parameters', optional($.type_parameter_list)),
      field('parameters', $.parameter_list),
      field('result', optional($._result)),
      field('body', optional($.block)),
    )),

    func_literal: $ => seq(
      'func',
      field('parameters', $.parameter_list),
      field('result', optional($._result)),
      field('body', $.block),
    ),

    _expression: ($, original) => choice(
      original,
      $.arrow_function,
      $.inferred_composite_literal,
      $.tuple_expression,
      $.tuple_index_expression,
      $.implicit_selector,
      $.try_expression,
      $.switch_expression,
      $.is_expression,
      $.cast_expression,
      $.auto_cast_expression,
      $.echo_expression,
      $.todo_expression,
      $.pipe_expression,
      $.struct_value,
      $.list_literal,
      $.map_literal,
    ),

    // xs |> map(f) |> strings.Join(_, ", ")
    pipe_expression: $ => prec.left(PREC.comparative, seq(
      field('left', $._expression),
      field('operator', '|>'),
      field('right', $._expression),
    )),

    // name: "ada", in a constructor call User(name: "ada")
    keyed_argument: $ => seq(
      field('label', alias($.identifier, $.field_identifier)),
      ':',
      field('value', $._expression),
    ),

    // (name: "ada", ...u): a struct value whose type is inferred
    struct_value: $ => seq(
      '(',
      choice($.keyed_argument, $.spread_element),
      repeat(seq(',', choice($.keyed_argument, $.spread_element, $._expression))),
      optional(','),
      ')',
    ),

    // [1, 2, 3], []
    list_literal: $ => prec(-1, seq(
      '[',
      optional(seq(commaSep1($._expression), optional(','))),
      ']',
    )),

    // ["a": 1, "b": 2], [:]
    map_literal: $ => seq(
      '[',
      choice(':', seq(commaSep1($.map_entry), optional(','))),
      ']',
    ),

    map_entry: $ => seq(
      field('key', $._expression),
      ':',
      field('value', $._expression),
    ),

    // `text ${expr} text`: a raw string with substitutions
    raw_string_literal: $ => seq(
      '`',
      repeat(choice(
        alias(token.immediate(prec(1, /([^`$\\]|\\(.|\n)|\$[^{`])+/)), $.raw_string_literal_content),
        alias(token.immediate('$'), $.raw_string_literal_content),
        $.template_substitution,
      )),
      token.immediate('`'),
    ),

    template_substitution: $ => seq(
      token.immediate('${'),
      field('expression', $._expression),
      '}',
    ),

    // echo x
    echo_expression: $ => prec.right(PREC.unary - 1, seq(
      'echo',
      field('operand', $._expression),
    )),

    // todo, todo as "message"
    todo_expression: $ => prec.right(seq(
      'todo',
      optional(seq('as', field('message', $._expression))),
    )),

    // x => x * 2, (a, b int) => { ... }
    arrow_function: $ => prec.right(PREC.arrow, seq(
      field('parameters', choice(alias($.identifier, $.arrow_parameter), $.arrow_parameters)),
      '=>',
      field('body', choice($.block, $._expression)),
    )),

    arrow_parameters: $ => seq(
      '(',
      optional(seq(
        commaSep1(choice($.identifier, $.parameter_declaration)),
        optional(','),
      )),
      ')',
    ),

    // (1, "a"), (x,), ()
    tuple_expression: $ => seq(
      '(',
      optional(seq($._expression, choice(seq(',', commaSep1($._expression), optional(',')), ','))),
      ')',
    ),

    // t.0
    tuple_index_expression: $ => prec(PREC.primary, seq(
      field('operand', $._expression),
      field('index', alias(token.immediate(/\.[0-9]+/), $.tuple_index)),
    )),

    // .Some
    implicit_selector: $ => prec(PREC.primary, seq(
      '.',
      field('name', alias($.identifier, $.variant_identifier)),
    )),

    // f()?
    try_expression: $ => prec(PREC.primary, seq(
      field('operand', $._expression),
      '?',
    )),

    // x is string
    is_expression: $ => prec.left(PREC.comparative, seq(
      field('operand', $._expression),
      'is',
      field('type', choice($._type, $.nil)),
    )),

    // cast(float32) x, transmute(uint64) f
    cast_expression: $ => prec.right(PREC.unary, seq(
      field('operator', choice('cast', 'transmute')),
      '(',
      field('type', $._type),
      ')',
      field('operand', $._expression),
    )),

    auto_cast_expression: $ => prec.right(PREC.unary, seq(
      'auto_cast',
      field('operand', $._expression),
    )),

    // switch s { case .Circle{r}: r * r; default: 0 }
    switch_expression: $ => prec(PREC.primary, seq(
      'switch',
      optional(seq(field('initializer', $._simple_statement), ';')),
      field('value', optional($._expression)),
      '{',
      repeat(choice($.expression_arm, $.default_arm)),
      '}',
    )),

    // {x: 1}: a composite literal whose type is inferred
    inferred_composite_literal: $ => prec(-2, field('body', $.literal_value)),

    // A case of a switch on a union may be a type.
    pattern_list: $ => commaSep1(choice($._expression, $._type)),

    expression_arm: $ => seq(
      'case',
      field('pattern', $.pattern_list),
      optional(seq('if', field('guard', $._expression))),
      ':',
      field('value', $._expression),
      optional(choice(/\n/, ';')),
    ),

    default_arm: $ => seq(
      'default',
      ':',
      field('value', $._expression),
      optional(choice(/\n/, ';')),
    ),

    // case .Rect{w, h} if w == h:
    expression_case: $ => seq(
      'case',
      field('value', $.pattern_list),
      optional(seq('if', field('guard', $._expression))),
      ':',
      optional($.statement_list),
    ),

    // .Circle{r: 1}, {x: 1}
    composite_literal: ($, original) => choice(
      original,
      prec(-1, seq(
        field('type', $.implicit_selector),
        field('body', $.literal_value),
      )),
    ),

    literal_element: ($, original) => choice(original, $.spread_element),

    // if let Some(x) = opt { ... } else { ... }
    if_statement: $ => seq(
      'if',
      choice(
        seq(
          optional(seq(
            field('initializer', $._simple_statement),
            ';',
          )),
          field('condition', $._expression),
        ),
        seq(
          'let',
          field('pattern', $._expression),
          '=',
          field('value', $._expression),
        ),
      ),
      field('consequence', $.block),
      optional(seq(
        'else',
        field('alternative', choice($.block, $.if_statement)),
      )),
    ),

    // ...src
    spread_element: $ => seq('...', $._expression),

    argument_list: $ => seq(
      '(',
      optional(seq(
        choice($._expression, $.variadic_argument, $.spread_element, $.keyed_argument),
        repeat(seq(',', choice($._expression, $.variadic_argument, $.spread_element, $.keyed_argument))),
        optional(','),
      )),
      ')',
    ),
  },
});

/**
 * @param {Rule} rule
 * @returns {SeqRule}
 */
function commaSep1(rule) {
  return seq(rule, repeat(seq(',', rule)));
}
