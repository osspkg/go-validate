# String decoding and adapter conversion

Read this when a struct tag passes string options to a typed handler or a value needs conversion before validation.

## `StringDecode`

`StringDecode(dst, text)` takes a pointer as `dst`. For an empty `text`, it returns `nil` immediately and leaves the destination unchanged, before checking whether `dst` is a valid pointer.

| Destination | Conversion |
|---|---|
| `string`, `[]byte` | Copy the text or its bytes. |
| Signed and unsigned integer pointers, `float32`, `float64`, `complex64`, `complex128`, `bool` | Parse with the matching `strconv` parser and destination bit width. |
| `time.Duration` | Parse with `time.ParseDuration`. |
| `time.Time` | Parse RFC3339 text. |
| `io.Writer`, `io.StringWriter` | Write the text to the destination. `io.Writer` is checked first when the destination implements both. |
| `encoding.BinaryUnmarshaler`, `encoding.TextUnmarshaler` | Pass the text bytes to the matching unmarshal method. Binary is checked first. |
| `json.Unmarshaler`, `xml.Unmarshaler` | Pass the text to the matching unmarshal method. JSON is checked first. |
| Struct, map, array, slice pointer | Decode the text as JSON. |

Other destination kinds return an unsupported-type error. Use a custom `HandlerFunc` when an input format or conversion rule is not covered.

## Adapter conversion differences

| Adapter | String input | Non-string input | Options |
|---|---|---|---|
| `AdaptHandlerFunc` | Parses built-in strings, integer types, unsigned integer types, floating-point types, and booleans. It does not generally decode strings into custom types, complex numbers, or time types. | Passes exact types and converts Go-reflection-convertible types. | Requires at least the declared count; extra options are ignored. |
| `GenericHandlerFunc` | Calls `StringDecode` for the generic value and option types. | Requires the exact generic type. | Requires exactly one option. |
| `govld` generated adapter | Calls `StringDecode` for the declared value and option types. | Requires the exact declared type. | Requires an exact count when the function declares options; extra options are ignored when it declares none. |

`AdaptHandlerFunc` and `GenericHandlerFunc` turn nil values into the target type's zero value. Generated `govld` adapters reject nil values because nil does not match the generated type switch.

For `validate` struct tags, option values are strings split at commas. Callback options keep the types supplied by the caller and do not go through these conversions unless the selected handler adapter performs them.
