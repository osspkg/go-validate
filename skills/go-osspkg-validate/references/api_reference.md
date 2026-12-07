# API contracts

This reference records behavior of `go.osspkg.com/validate` that affects application code.

## Validator and rules

- `New()` creates an empty `Validator`; no rule names are registered by default.
- `Register(rules ...Rule)` rejects a rule with an empty or whitespace-only name, a nil handler, or a duplicate name.
- `HandlerFunc` implements `Handle` for functions with the signature `func(context.Context, any, ...any) error`.
- Both `Validate` and `ValidateStruct` stop at the first returned error.
- `Global()` returns the default validator. `SetGlobal(nil)` does nothing; a non-nil argument replaces the global validator.

The library has no built-in rules such as `gt`, `email`, or `minLength`. `required` is recognized only as a modifier in a struct tag. Names in tags and callbacks must resolve to rules registered by the application.

## Struct validation

`ValidateStruct(ctx, input)` accepts a struct value or one or more pointers to a struct. A nil root pointer and a non-struct input return errors.

The `validate` tag parser:

- Splits rules on semicolons and options on commas.
- Splits a rule name from its options at the first `=`.
- Passes every tag option to the handler as a string.
- Recognizes the exact item `required`; it does not trim whitespace around names or options.

Fields with a `validate` tag must be exported. A tagged field with no `required` modifier is skipped when `reflect.Value.IsZero` is true. `required` makes the listed rules run even for a zero value; if the tag contains only `required`, no rule is invoked and no non-zero check occurs.

If a field has no `validate` tag and its type is a struct or pointer to a struct, validation walks its nested fields. A tagged parent field is treated as a rule target instead of a container to recurse into. A nil nested pointer is skipped unless a nested field is marked `required`.

When a tagged pointer field is nil and marked `required`, its handler receives `nil`. `AdaptHandlerFunc` and `GenericHandlerFunc` convert a nil value to the target type's zero value; a direct `HandlerFunc` receives nil as-is.

## Callback validation

`Validate(ctx, callback)` records checks in callback order and invokes them sequentially.

- `Callback.Require(name, value, opts...)` resolves the rule and invokes it for every value, including zero values.
- `Callback.Optional(name, value, opts...)` resolves the rule first, then skips its handler when `value` is the type's zero value. An unknown rule name still returns an error when the value is zero.
- Callback values and options retain the types supplied by the caller. Unlike struct-tag options, they are not automatically strings.

## Handler adapters

### `AdaptHandlerFunc`

Accepts a function whose first argument implements `context.Context`, second argument is the value, remaining arguments are typed rule options, and sole return value implements `error`. It adapts arguments through reflection when the rule runs.

- String arguments are decoded into common built-in types with `StringDecode`.
- Non-string values are passed as-is when types match or converted when Go reflection reports the type as convertible.
- It errors when fewer options are supplied than the function declares. Extra options are ignored.
- A nil value is replaced with the target value type's zero value.

### `GenericHandlerFunc`

Accepts exactly `func(context.Context, V, O) error`, with one option. For non-string values it requires values assignable to `V` or `O`; for strings it uses `StringDecode`. Nil values become the corresponding zero value. It is suitable for a typed handler with exactly one option; use `AdaptHandlerFunc` or generated adapters when the handler needs multiple options.

## Rule error handling

Missing rule names, invalid registrations, conversion errors, and handler errors are returned to the caller. Struct handler errors include the field name. Validation stops on the first failure, so later rules and fields are not evaluated.
