# `govld` handler generation

Use `govld` when a typed validation function has a value and zero or more typed options, and you want a generated `HandlerFunc`-compatible wrapper.

## Source declaration

Put the generation directive in a Go source file in the same package as the validation function:

```go
//go:generate govld -pkg .

//govld:gen
func ValidateUID(ctx context.Context, value int64, min int64) error {
	if value < min {
		return fmt.Errorf("uid %d is less than minimum %d", value, min)
	}
	return nil
}
```

The marker must be an exact doc comment `//govld:gen`. The generator emits a wrapper for functions with `context.Context` as the first parameter and at least one value parameter. To produce a usable wrapper, declare one `error` result. The value comes second; any later parameters become rule options.

## Generate and register

Install the command if it is not already available, then run generation from the module package:

```bash
go install go.osspkg.com/validate/cmd/govld@latest
go generate ./...
```

The tool writes `adapt_handlers_gen.go` in each package with marked functions. It creates `ValidateUIDAdaptHandler` for `ValidateUID`:

```go
err := v.Register(validate.Rule{
	Name:   "uid",
	Handle: validate.HandlerFunc(ValidateUIDAdaptHandler),
})
```

Generated wrappers accept values of the declared type or strings decoded with `StringDecode`. When the function declares options, the wrapper requires exactly that many; each option must have its declared type or be a decodable string. With no declared options, extra options are ignored. Generated wrappers reject nil values.
