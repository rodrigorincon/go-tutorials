# Context in Go

### What is context

`context` is a native package that tells functions **when they must stop**. It's a value, passed from function to function, that carries:

1. **a cancellation signal**: "nobody needs this anymore, stop"
2. **a deadline**: "you have until this time to finish"
3. **values of the request**: like a request id, used in logs

Imagine a user that opens a report page. The server calls the database and two APIs. If the user closes the page, all this work is useless. Without context, everything runs until the end. With context, one signal stops all of them:

```
user closes the page
        │
     handler (r.Context() is canceled)
        ├──> database query   stops
        ├──> API 1            stops
        └──> API 2            stops
```

> **Context doesn't stop anything by force**! It only sends a warning and each function must check it and return. A function that ignores its context runs until the end.

### How it's used

There are always two sides:

**Who calls** creates the context and decides when it ends:

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

err := doWork(ctx)
```

**Who works** receives the context and respects it, in one of these ways:

```go
// 1. passing it to a function built to work with context (the most common)
req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
rows, err := db.QueryContext(ctx, "SELECT name FROM users")

// 2. checking it in each iteration of a loop
if err := ctx.Err(); err != nil {
  return err
}

// 3. waiting for a channel or for the end of the context, what happens first
select {
case value := <-result:
	return value, nil
case <-ctx.Done():
	return 0, ctx.Err()
}
```

### Creating a context

| Function | When to use |
|---|---|
| `context.Background()` | the origin of all contexts. Used in `main`, tests and program start |
| `context.TODO()` | temporary, when you still don't know which context to use |
| `context.WithCancel(parent)` | stop when you call `cancel()` |
| `context.WithTimeout(parent, duration)` | stop after some time |
| `context.WithDeadline(parent, time)` | stop at a specific time |
| `context.WithCancelCause(parent)` | like `WithCancel`, but stores the reason. Read it with `context.Cause(ctx)` |
| `context.WithoutCancel(parent)` | a child context continues running after the parents ends, ignoring canceling signal |
| `context.WithValue(parent, key, value)` | store internal values in the context, usually data that many layers must read. ID, current user, logger object, language...  |
| `signal.NotifyContext(parent, signals...)` | stop when the program receives a signal, like Ctrl+C |
| `r.Context()` | already exists in each HTTP request received by a server |

### Context Trees

Contexts form a tree. It means a context can have a context parent. If we create a context and inside its function we create another context, this second context is child from the first.

Cancel a parent cancels all its children, but canceling a child doesn't affect the parent. A child never lives more than its parent. If we define a parent context to finish in 5 seconds and a child to finish in 10, the child will be forced finished by the parent when it ends in the 5th second.

**The force endings are always top-down**.

An exception is `context.WithoutCancel(parent)` is used. This function is used for optional tasks, logs or auditory that must not stop if a request fails.

### Why it stopped

`ctx.Err()` returns `nil` while the context is active. After that, it returns one of these errors. Check them with `errors.Is` (see `error-handling`):

- `context.DeadlineExceeded`: the time is over
- `context.Canceled`: someone called `cancel()`, or the client disconnected

### Functions that don't accept context

Functions that receives a context stops in the middle and returns an error if context ends (e.g. databases and HTTP functions). But if you are using an old library or writing a long process you need to verify every time if the context was ended to stop the process and doesn't waste process and time in a useless work.

One way is divide your process in little steps functions and between each step, check the context (as did in `06-multi-step-action.go`). For it, the variables used in many steps must be a shared variable in the parent function while each step is a closure function, so the steps can read and write the same variable.

But if you are using an old library or function that you can't change, run it in a goroutine and use `select` to wait for parent function return **or** for the end of the context:

```go
done := make(chan error, 1) // the buffer is essential

go func() {
	done <- blockingFunction()
}()

select {
case err := <-done: // when blocking function ends
	return err
case <-ctx.Done(): // when context is ended. But blockingFunction is still running
}
```

> Very important: `select` defines when you **stop waiting**, not when the function **stops running**. In Go, it's impossible to kill a goroutine from the outside. **With this solution the blockingFunction will run until the end even context ends first**!

**So, be careful with**:

- **Unnecessary work:** the function continues until its end, using CPU and memory. It can also cause side effects, like saving in the database after you have already returned an error
- **Goroutine leak:** without the channel buffer, the goroutine would be blocked forever in `done <-`, because nobody is receiving anymore. The buffer doesn't help if the function itself never returns
- **Data race:** send the result through the channel. If the goroutine writes in a variable that you read after `ctx.Done()`, both access it at the same time
- **Tie:** if both channels are ready at the same time, `select` chooses one of them randomly

Use it only as the last option.

### What Solution uses in each case

| Situation | Best option |
|---|---|
| the operation accepts `ctx` (HTTP, database, `exec.CommandContext`) | pass the `ctx`, without goroutine or `select` |
| many steps in sequence | check `ctx.Err()` between the steps (see `06-multi-step-action.go`) |
| old library that doesn't accept `ctx` or function that you can't change | goroutine + `select` (see `15-function-without-context.go`) |

### Where use it

Use a context when work belongs to a **request or task and needs to be canceled, timed out, or associated with request-scoped metadata**. Common scenarios include:

- **External API calls:** pass a context with a timeout to `http.NewRequestWithContext` so a slow service call doesn't hold up the caller indefinitely.
- **Downloading data:** use `r.Context()` for database queries or downstream API calls (download or streaming data), so the work can stop if the client disconnects or the request is canceled.
- **Databases and external tools:** database, gRPC, Redis, Kafka and cloud-client libraries used to accept a context to bound or cancel their operations.
- **Concurrent work (goroutines):** pass the same request/task context to goroutines, worker pools, or parallel API calls. Canceling it signals all of them to stop; use a `WaitGroup` or another synchronization mechanism when you also need to wait for them to finish.
- **WebSockets and other long-lived connections:** use a connection-scoped context to coordinate reader/writer goroutines and cancel them when the connection closes or the server shuts down. 
  - Don't assume an upgraded WebSocket can keep using the HTTP request context after its handler returns; its lifetime is often shorter than the socket's, so follow the WebSocket library's lifecycle and create/cancel a context for the connection when needed.
- **Background jobs and periodic tasks:** use a service-level context to stop workers during shutdown, and per-operation deadlines for individual jobs.
- **Subprocesses and graceful shutdown:** pass a context to commands that should be canceled, and use cancellation to begin stopping servers and other components cleanly.

> Contexts are not limited to network calls or goroutines. The key question is whether the work should stop when its parent request/task is canceled or its deadline expires.

### Examples

| Use case | File |
|---|---|
| call an external API with a time limit | `01-timeout.go` |
| cancel a long task manually in the code | `02-manual-cancel.go` |
| wait for a result or for the end of the context (basic `select` and channels) | `03-select-done.go` |
| relation between parent and child contexts | `04-parent-and-child.go` |
| web server: stop when the client leaves or takes too long | `05-http-server.go` |
| many steps in sequence: check the context in a single place | `06-multi-step-action.go` |
| parallel calls: the first error cancels the others | `07-first-error-cancels-all.go` |
| multi-threads: many goroutines sharing tasks | `08-worker-pool.go` |
| parallel calls: use the first successful answer | `09-fastest-response.go` |
| background task that runs from time to time | `10-periodic-task.go` |
| try again when it fails | `11-retry.go` |
| run a program of the operating system | `12-external-command.go` |
| finish a server without interrupting the requests | `13-graceful-shutdown.go` |
| request id in the logs | `14-request-values.go` |
| call a function that doesn't accept context | `15-function-without-context.go` |
| stop by timeout or by ctrl+c, whichever comes first | `16-timeout-and-ctrl-c.go` |

Run each one with `go run 01-timeout.go`. They use local servers, so internet isn't necessary (except for `06-multi-step-action.go`). If you're new to goroutines and channels, read `03` before `06`.

### Good practices

- `ctx` is always the first param: `func FetchUser(ctx context.Context, id string)`
- Always call `cancel`, usually with `defer cancel()`. Without it, the timer and the child stay in memory until the parent ends or the time is over
- Inside a loop, don't use `defer cancel()`: it only runs at the end of the function. Call `cancel()` in each iteration (see `11-retry.go`)
- Pass on the `ctx` you received. Creating a `context.Background()` in the middle of the way breaks the chain, and the cancellation doesn't arrive
- **Don't store the context in a struct and never pass `nil`**
- `WithValue` is only for data of the request (request id, logged user). Common data must be normal params
- `cancel()` doesn't wait for the goroutines to finish. If you need it, use a `sync.WaitGroup` or a channel
- `time.Sleep` ignores the context. Use `select` with `time.After` (see `03-select-done.go`)
