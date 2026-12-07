---
name: go-osspkg-validate
description: Use when implementing, reviewing, or documenting Go code that uses go.osspkg.com/validate, including rules, struct tags, callbacks, typed handlers, adapters, or string decoding.
metadata:
  short-description: Use go.osspkg.com/validate correctly
---

# go.osspkg.com/validate

Use this skill for the `go.osspkg.com/validate` module. Ground API advice in the local references and examples; do not assume conventional validator names or behavior from other Go validation libraries.

The module declares Go 1.25.0 in `go.mod`; use Go 1.25 or newer.

Key contracts:

- `validate.New()` starts with an empty registry. There are no built-in named rules such as `gt` or `email`; `required` is a struct-tag modifier, and every rule name must be registered by the application.
- In a struct tag, rules are separated by `;`, options follow `=`, and multiple options are separated by `,`. Tag options arrive as strings. `required` makes the field's rules run for a zero value but does not reject zero by itself.
- Choose the adapter for the handler's shape: `AdaptHandlerFunc` supports typed functions with any number of options; `GenericHandlerFunc` supports exactly one option; `govld` generates wrappers for typed functions with any number of options.
- Callback options are passed with their original Go types. `Optional` skips the handler for a zero value; `Require` invokes it even for zero values.

Read [API contracts](references/api_reference.md) for edge cases and [string conversions](references/conversions.md) when decoding matters. Use the runnable [struct tag example](examples/struct_validation/main.go) or [callback example](examples/callback_validation/main.go) when shaping application code. The code generation example is in [the govld reference](references/govld.md).

Run the examples from this folder with `go run ./examples/struct_validation` or `go run ./examples/callback_validation`. All links in this skill are relative to this folder; keep added links and referenced files inside it.
