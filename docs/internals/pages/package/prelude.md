title: The prelude as the compiler sees it
tab: Names of the prelude
chapter: P.1
place: 1
search: Draft.

x

{{table prelude-names}}

{{check package-lacks}}
| The prelude | A file | What the compiler says |
| --- | --- | --- |
| nothing in it | `fn f() ?int { None }` | `1:15: undefined: None` |
