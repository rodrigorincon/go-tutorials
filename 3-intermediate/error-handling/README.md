# Error handling in Go

Go doesn't have try/catch. An error is a common value, returned by the function (usually the last one), and who calls it decides what to do. `error` is just an interface:

```go
type error interface {
	Error() string
}
```

### Which one to use

| I need to... | Use |
|---|---|
| just say that it failed | `errors.New` or `fmt.Errorf` |
| add context to an error | `fmt.Errorf("doing something: %w", err)` |
| know which error happened | sentinel error + `errors.Is` |
| get data from the error | custom error + `errors.As` |
| return many errors together | `errors.Join` |

### Files

1. `01-sentinel-error.go`: errors saved in variables and `errors.Is`
2. `02-wrapping.go`: difference between `%w` and `%v`, `errors.Unwrap` and `errors.Join`
3. `03-custom-error.go`: errors with data and `errors.As`
4. `04-nil-trap.go`: why `err != nil` can be true without an error

Run each one with `go run FILE.go`.

### Good practices

- Error messages start with lowercase and don't have a final dot, because they are joined with others
- Don't write "failed to" or "error in" in every layer. Say only what was being done: `reading config: %w`
- Handle the error **or** return it, not both. If each layer logs and returns, the same error appears many times in the log
- Never compare the text of `err.Error()`, even in tests. Use `errors.Is` or `errors.As`
- `%w` makes the original error part of what your function promises: other people can depend on it. `%v` hides the origin and can interfere with certain validations. It's preferable to always use `%w`.
- `panic` is for programming mistakes and situations where it's impossible to continue. For expected problems (file not found, invalid input, API offline), return an error

## Sentinel Error

Sentinel error is a Go concept really simple: an error variable with a specified text message. Creates a global (or package) var instance makes readability, reuse, and error messages consistent, keeping the error message in a single place. 

Instead verifying the error type comparing the error message directly as below:

```go
func someFunction(id int) (string, error) {
	if id == 1 {
		return "", errors.New("you don't have permission to access this endpoint")
	}
	return "", errors.New("an unexpected error happened")
}

_, err := someFunction(1)
if err != nil && err.Error() == "an unexpected error happened" {
	panic(err)
}
```

Use sentinel error that way:

```go
var (
	ErrUnexpected   = errors.New("an unexpected error happened")
	ErrNotPermitted = errors.New("you don't have permission to access this endpoint")
)

func someFunction(id int) (string, error) {
	if id == 1 {
		return "", ErrNotPermitted
	}
	return "", ErrUnexpected
}

_, err := someFunction(1)
if errors.Is(err, ErrNotPermitted) {
	panic(err)
}
```
