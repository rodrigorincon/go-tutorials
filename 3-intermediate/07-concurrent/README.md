# Concurrency in Go

### Difference between concurrency and parallelism

Concurrency is **dealing with many tasks in the same period of time**. Parallelism is **executing many tasks at the same instant**. They're different things:

- **Concurrent:** one cook prepares three dishes. While the rice is boiling, he cuts the vegetables. There is only one person, but nobody waits doing nothing
- **Parallel:** three cooks, each one preparing a dish at the same instant

```
sequential     AAAAAAAA BBBBBBBB

concurrent     AAA BBB AAA BB AAA BBB      (1 core, switching between tasks)

parallel       AAAAAAAA                    (core 1)
               BBBBBBBB                    (core 2)
```

> Observer that a true parallelism is only possible with many cores. Threads, process or any other solution will ensure true parallelism without use more than 1 core. For it you must know if the server you'll run has multi cores and if you need to explicitly inform multi core use in the technology you're using (language, process or thread solution) or if it use it automatically. 
>
> **Go runs it in parallel when there are free CPU cores** automatically. You don't need to configure or map cores manually.

It helps in two situations:

- **Waiting (I/O):** calls to APIs, databases and files. While one waits for the answer, the others work. The gain is big even with a single core
- **Calculating (CPU):** divide heavy work between the cores. Creating more goroutines than cores doesn't make it faster

> Concurrency is not free: the code is harder to read and to test. If a sequential version is fast enough, keep it.

### Process, thread and goroutine

To understand why Go has goroutines, we need to know what existed before them.

- **Process** is a running program. The operating system gives it its own memory, isolated from the others. If one crashes, the others continue. To exchange data, they need files, network, pipes, etc.
- **Thread** is a line of execution inside a process. A process has one or more threads, and all of them share the same memory. The OS creates them and decides which one runs in each core (threads can be multi core).
	- As they share the same memory we can exchange data by shared memory (what is also possible between processes, but much more complicated)
- **Goroutine** is a line of execution inside a Go program. It also shares memory, but who creates and controls it is the **Go runtime, not the OS** (a code that is included in each Go program). **The OS doesn't even know that goroutines exist**.

```
┌──────────────── process (own memory) ─────────────────┐
│                                                       │
│  goroutines   G G G G G G G G G G G G    (thousands)  │
│                    \   |   /                          │
│               Go scheduler (runtime)                  │
│                    /   |   \                          │
│  threads         T1    T2    T3          (a few)      │
└───────────────────┼─────┼─────┼───────────────────────┘
                 OS scheduler
                    │     │     │
  CPU             core1 core2 core3
```

A comparison with a company: the process is the building, with its own walls and resources. The threads are the employees, expensive to hire. The goroutines are the tasks: there are thousands of them, and an employee who has a task stopped waiting for an answer takes another one.

| | Process | Thread | Goroutine |
|---|---|---|---|
| Who creates and schedules | OS | OS | Go runtime |
| Memory | isolated | shared in the process | shared in the process |
| Stack | each thread has its own | fixed limit, commonly 8MB reserved on Linux | starts at about 2KB, grows and shrinks |
| Time to create and finish (*) | ~3.8ms | ~55µs | ~0.9µs |
| Switch between them | the most expensive | goes through the OS kernel | inside the program, cheaper |
| How many are usual | dozens | hundreds or a few thousand | hundreds of thousands |
| If one crashes | the others continue | takes down the process | a panic without `recover` takes down the process |
| Naturally parallel | Yes | Depend of the language** | Yes |

(*) measured with `14-process-thread-goroutine.go` in one computer. Run it in yours: the numbers change, but the proportion is similar.

(**) Python and Ruby block different threads run in parallel even in multi core environments. You can avoid it in Python using the library `multiprocessing` instead regular threads. Some languagens that use virtual threads you must configure to allow parallelism (Java and Go allow by default, but Node don't).

The 8MB of a thread are *reserved addresses*, not memory really used. The OS only delivers the parts that the thread touches. Even so, thousands of threads cost much more than thousands of goroutines.

---

> **Resuming**: Goroutines are similar to threads, but lightweight (in memory and time to start up and swap). This gain comes to don't depend to OS to schedule them. Goroutines are true parallel, running automatically in all available cores, and run above threads, using them as their infrastructure.

---

### Why Go works this way

Go was created at Google, for servers that handle many connections at the same time, when multi-core processors were already common. There were two usual options:

1. **One thread for each request:** the code is simple and sequential, but with 10 thousand connections there are 10 thousand threads, most of them only waiting. It costs memory and the OS spends time switching between them
2. **Few threads with callbacks or async/await:** it's light, but the code is divided in pieces. In many languages the functions are also split into two types, because a normal function can't simply wait for an `async` one

Go wanted **the simplicity of the first with the cost of the second**. The solution was to put a scheduler inside the program:

- **Stack that grows:** the runtime starts with a tiny stack and moves it to a bigger one when necessary. So it's cheap to have thousands
- **Many goroutines over few threads (M:N model):** M goroutines are distributed over N threads (M > N)
- **Blocking a goroutine doesn't block the thread:** when a goroutine waits for a channel, mutex, `time.Sleep` or network, the runtime parks it and the thread runs another one
- **No `async` or `await`:** every function is written in the normal way, and the parts inside `go` block will be concurrent.

So this code looks blocking, but the thread is free while the answer doesn't arrive:

```go
resp, err := http.Get(url) // the goroutine waits, the thread doesn't
```

### The price of this choice

- The program carries the runtime inside it (bigger binary)
- Calling C code is more expensive
- There isn't fine control over threads
- Goroutines share memory, so race conditions are possible
- It's impossible to kill a goroutine from outside (context it's a workaround to try do it, but it's no guarantee)

### How the scheduler works

It uses three pieces, known as **GMP**:

- **G** (goroutine): the function and its stack
- **M** (machine): a thread of the OS
- **P** (processor): the permission to run Go code. Each P has a queue of goroutines. The quantity is `GOMAXPROCS`, usually the number of cores

An M needs a P to execute a G (goroutine runs in a thread that runs in a process). With 8 P, at most 8 goroutines execute Go code at the same instant, even if there are 100 thousand waiting.

1. **Waiting in a channel, mutex or network:** the G leaves the thread, and the M takes the next G of the queue
2. **Blocking system call (e.g. reading a file):** the thread is really blocked. The runtime gives its P to another thread, creating one if necessary. For this reason, a program can have more threads than `GOMAXPROCS`
3. **Empty queue:** the P steals goroutines from the queue of another P (*work stealing*)
4. **Goroutine that never stops:** the runtime interrupts it after about 10ms, to give a chance to the others (*preemption*)

A consequence: a **goroutine can start in one thread and continue in another**. That's why Go doesn't give you an official goroutine id or a "thread local" variable. Use `context` to pass data of a request.

#### GOMAXPROCS

You can define how much cores the program will use with `runtime.GOMAXPROCS`. By default it's the number of cores the computer has. You can define as bigger than number of cores, but it's not usual.

### Goroutine code

Write `go` before a function call. The function starts to run separately and the current code continues in the next line, without waiting:

```go
work()    // waits until it ends
go work() // doesn't wait

go func() { // anonymous function, the most common way
	fmt.Println("in another goroutine")
}()
```

What you need to know:

- **`main` doesn't wait for anyone.** When it ends, all the goroutines die in the middle of what they were doing
- **There is no guaranteed order.** If you need order, synchronize
- **The return is discarded.** Use a channel, or a variable read only after the `Wait`
- **It's impossible to kill it from the outside.** It must return by itself, usually when it sees the end of a `ctx`
- **A panic in any goroutine takes down the entire program.** A `recover` only works inside the same goroutine that had the panic

To wait for many goroutines, use `sync.WaitGroup`:

```go
var wg sync.WaitGroup
for _, file := range files {
	wg.Go(func() { // Go 1.25 or later
		download(file)
	})
}
wg.Wait() // continues only when all of them finish
```

In older code you will see `wg.Add(1)` before the `go` and `defer wg.Done()` inside it. It does the same thing.

> **Before writing `go`, answer: how and when will this goroutine end?** If you don't know, it may be blocked forever. This is a **goroutine leak**: its memory is never released, and in a server it accumulates until the program falls.

### Goroutine leak

A goroutine leak happens when a **goroutine never ends**, because it's waiting for something that will never happen or because it's in a loop without exit. Nobody needs it anymore, but it continues to exist until the program ends.

The garbage collector doesn't help here: it doesn't remove blocked goroutines, and everything they reference stays in memory too.

The examples below use channels, `select` and `context`. Channels and `select` are explained in the next topics, and `context` in `../06-context`.

An example: search with a time limit.

```go
func search(ctx context.Context) (string, error) {
	ch := make(chan string) // without buffer: the send waits for a receiver

	go func() {
		ch <- slowQuery() // if the ctx ended first, nobody receives: blocked forever
	}()

	select {
	case result := <-ch:
		return result, nil
	case <-ctx.Done():
		return "", ctx.Err() // returns, and abandons the goroutine
	}
}
```

#### Problems it causes

- **Memory that only grows:** each goroutine keeps its stack (at least 2KB) and all the data it references, which can be much bigger. In a server, it accumulates until the OS kills the program (out of memory)
- **Resources that are never released:** its `defer`s don't run, so files, connections and locks can stay open or held. The program can fall by "too many open files" or by an exhausted connection pool before the memory ends
- **CPU waste:** if the goroutine is in a loop instead of blocked, it continues to work for nothing. Even the blocked ones give more work to the garbage collector
- **It's silent:** there is no error or panic. The deadlock detector only acts when **all** the goroutines are blocked, and in a server there is always one running. Usually it's noticed only after days in production, and a restart hides the problem

#### Common causes and how to avoid them

| Cause | How to avoid |
|---|---|
| sending to a channel that nobody reads anymore | `select` with `ctx.Done()` |
| receiving, or `for range`, from a channel that nobody closes | the sender closes it when it finishes (`defer close(ch)`) |
| infinite loop without exit | `select` with `ctx.Done()` in each iteration |
| network call without time limit | pass a `ctx` with timeout, or use `SetDeadline` |
| `Wait` with a missing `Done` | `wg.Go`, or `defer wg.Done()` in the first line |

In the example, a buffer of 1 is enough. The goroutine puts the result there and ends, even if nobody reads it:

```go
ch := make(chan string, 1)
```

The buffer only solves it when you know how many values will be sent. If `slowQuery` accepts a `ctx`, pass it too, so the work stops earlier instead of continuing for nothing.

For goroutines that send many values or run in a loop, always give them an exit:

```go
func generate(ctx context.Context) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch) // releases who is receiving
		for i := 0; ; i++ {
			select {
			case ch <- i:
			case <-ctx.Done(): // releases this goroutine
				return
			}
		}
	}()
	return ch
}
```

Who calls it must cancel the `ctx` when it doesn't need more values, usually with `defer cancel()`.

> Canceling a `ctx` doesn't kill the goroutine, it's only a warning. If the goroutine doesn't look at `ctx.Done()`, it leaks in the same way.

#### How to detect it

- **`runtime.NumGoroutine()`:** returns how many goroutines exist. If the number only grows while the load is stable, there is probably a leak. It's a good metric to monitor in production
- **`net/http/pprof`:** `/debug/pprof/goroutine?debug=1` groups the goroutines by the line where they are stopped. Thousands in the same line show where the leak is. **Don't expose this address to the internet**
- **`goroutineleak` profile (Go 1.27 or later):** shows only the goroutines that the runtime can prove are blocked forever, in `/debug/pprof/goroutineleak?debug=1`. It doesn't find all of them, such as the ones in an infinite loop or waiting for the network
- **In tests:** `testing/synctest` (Go 1.25 or later) fails if a goroutine created inside `synctest.Test` is still blocked when the test ends. The library `go.uber.org/goleak` does a similar verification in regular tests

### Channels

A channel is a way to 2 goroutines communicates. It's a **typed pipe between goroutines**: one side puts a value and the other takes it. A channel accepts just a specific data type (int, string, bool...) and a defined quantity of values can be stored there in a same time.

Channel does two things at once: **transports the data** and **synchronizes**, because one side waits for the other, freezing until the other side read/write the data.

```go
ch := make(chan int)    // without buffer
ch := make(chan int, 3) // with buffer of 3

ch <- 10          // sends
value := <-ch     // receives
value, ok := <-ch // ok is false if the channel is closed and empty
close(ch)         // tells that no more values will come

for value := range ch { // receives until the channel is closed
}
```

#### With and without buffer

**Without buffer** is like handing a package in person: both sides must be there at the same moment. When the send finishes, you know that the other side received it.

**With buffer** is like a mailbox: you leave the package and go away. You only wait if the box is full (waiting some space be free for write on it), and who receives only waits if it's empty (nothing to read, waits for something be written).

```
without buffer     sender ──value──> receiver        both wait for each other

with buffer (3)    sender ──> [ 1 | 2 |   ] ──> receiver
                              there is space: nobody waits
```

Start without buffer. Use a buffer when you know how many values will be sent, or to absorb peaks. **A bigger buffer doesn't fix a deadlock, it only makes it appear later**.

#### What happens in each state

| Operation | Open | Closed | `nil` |
|---|---|---|---|
| send | sends or blocks | **panic** | blocks forever |
| receive | receives or blocks | remaining values, then the zero value | blocks forever |
| `close` | closes | **panic** | **panic** |

Rules to avoid these panics:

- **Only the sender closes**, never the receiver
- With many senders, wait for all with a `WaitGroup` and close once in the parent
- Closing isn't mandatory. Close only when the receiver needs to know that it's over

#### Value or broadcast

Each value goes to **only one** receiver. So a channel works like a read-one message queue (every data is received by only one receiver). After read, the data is cleaned from the channel.

On the other hand, a `close` is seen by **all** the receivers, so it's used as a signal for everyone. It's how `ctx.Done()` works.

To broadcast or send data to a group of consumers, use a broker/fan-out (a dedicated channel for each subscriber).

#### Direction

Declare in the params what the function can do. The compiler verifies it:

```go
func produce(out chan<- int) {} // can only send
func consume(in <-chan int)  {} // can only receive
```

#### Select

`select` waits for many channels and runs the first that is ready:

```go
select {
case value := <-ch:
	fmt.Println(value)
case <-ctx.Done():
	return ctx.Err()
}
```

The first one to receive a value will be executed and the others will be ignored. `Select` switch is used when many asynchronous events can happen.

- if more than one is ready, the choice is random
- with a `default`, it never blocks
- a `nil` channel is never ready, so it's a way to turn off a case

### Shared memory and race conditions

Goroutines share the memory of the program. This is fast, but dangerous: `counter++` looks like one operation, but it's three (read, add, write), and another goroutine can enter in the middle.

```
goroutine A          goroutine B          counter
reads 5                                   5
                     reads 5              5
writes 6                                  6
                     writes 6             6     <- should be 7
```

There are two different problems:

- **Data race:** two goroutines access the same memory at the same time, at least one of them writes, and there is no synchronization. `-race` can detect it
- **Race condition:** the result depends on the order in which things happen. It can exist **even with all the accesses protected**, and `-race` doesn't detect it

An example of the second: each method has its lock, but between the verification and the withdrawal the lock is released, and another goroutine can withdraw the same money.

```go
if account.Balance() >= 100 { // two goroutines can pass here
	account.Subtract(100)     // and both withdraw
}
```

The solution is to do both things inside the same lock (see `09-mutex.go`).

> A data race isn't only "an old value". The compiler and the processor can change the order of the operations, and big values (interface, slice, string) can be read half old and half new. A map with concurrent writes can kill the program with a `fatal error`, which `recover` can't stop. **There is no harmless data race.**

#### How to solve it

In order of preference:

**1. Don't share.** Each goroutine works with its own data, and joins the results in the end. Data that nobody changes can be read by everyone without protection.

**2. Pass the data by a channel.** Only one goroutine is the owner at a time. After sending a pointer, slice or map, don't use it anymore: the channel copies the reference, not the content.

> The famous phrase of Go: *"Do not communicate by sharing memory; instead, share memory by communicating."* Always prefer use channels instead shared memory. Channels are a higher level abstraction than shared memory and mutexes, even if channels use them under the hood.

**3. Protect with a mutex.** Only one goroutine enters at a time:

```go
type Counter struct {
	mu    sync.Mutex
	value int
}

func (c *Counter) Increment() { // pointer: a copy of the mutex protects nothing, each one will change your own copy
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value++
}

func (c *Counter) ReadVal()int { // Reading needs the lock too
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}
```

Reading needs the lock too. `sync.RWMutex` allows many readers together, and is worth it with many reads that aren't too short.

**4. Use atomic** for a single number, boolean or pointer: `atomic.Int64`, `atomic.Bool`, `atomic.Pointer[T]`.

#### Which one to use

| Situation | Best option |
|---|---|
| wait for goroutines to finish | `sync.WaitGroup` |
| wait, get the first error and cancel the others | `errgroup` (see `../06-context/07-first-error-cancels-all.go`) |
| pass results or jobs to another goroutine | channel |
| tell everyone to stop | `context` (or closing a channel) |
| protect a map, cache or struct | `sync.Mutex` |
| the same, with many slow reads and few writes | `sync.RWMutex` |
| simple counter or flag | `sync/atomic` |
| create something only once | `sync.Once` or `sync.OnceValue` |
| limit how many run at the same time | worker pool or semaphore |

A simple rule: **channel to transfer data or coordinate steps, mutex to protect a state that stays in the same place**. Using a mutex isn't "less Go", choose the simplest one.

#### Why synchronization makes it visible

Without synchronization, there is no guarantee that a goroutine sees what the other wrote, even some time later. The Go memory model calls this guarantee *happens before*. It's created by:

- a send in a channel, before the receive of that value is completed
- a `close`, before a receive that returns because of it
- an `Unlock`, before the next `Lock`
- the end of the goroutine (`Done`), before the return of `Wait`
- the `go` command, before the start of the goroutine

`time.Sleep` isn't in this list. **Sleep never synchronizes anything.**

### Finding race conditions with -race

```bash
go run -race 08-race-condition.go
go test -race ./...
go test -race -count=10 ./...   # repeats, because the bug may not appear every time
```

The report shows the two lines in conflict and where each goroutine was created. Be careful with:

- it only detects what was **executed**. No report doesn't prove that there is no race, so write tests that use the code in many goroutines (see `13-race-test`)
- the program becomes much slower and uses more memory: use it in development, tests and CI
- it usually needs a C compiler (`gcc`) installed on Linux

Another tool is `go vet`, that warns about a copied mutex, for example.

### Deadlock

It happens when goroutines wait for something that will never happen. If **all** of them are blocked, Go realizes a deadlock happened and ends the program. If only some are blocked, **there is no error**: the program hangs or leaks goroutines. The common causes:

- sending without buffer, with no one in another goroutine to receive
- `for range` in a channel that nobody closes
- `Add` without the corresponding `Done`
- two locks taken in inverted orders. Always take them in the same order
- calling a method that does `Lock` when you already have the same lock

> Always be careful with every lock created and workflows executed after a lock. Standardize the order of locks for always do in same order. Pay strong attention with close channels (close them in sender side), channels without buffer and Done WaitGroups.

### Sockets: communication between processes

A socket is **one end of a connection, controlled by the operating system**. It's used to talk to **another process**, in the same machine or in another one through the network. In Go, it's in the package `net`. It's not usual use it between threads because is too heavy and threads/goroutines share memory.

**Sockets aren't used between goroutines.** It's from inter-process communication. Sockets become everything heavy without any gain.

| Who is talking | What to use |
|---|---|
| goroutines of the same program | channel, mutex, `atomic` |
| parent and child processes | pipes (stdin/stdout with `os/exec`) |
| processes in the same machine | Unix socket or TCP in `localhost` |
| different machines | TCP, UDP or something built over them (HTTP, gRPC, WebSocket) |

#### Where goroutines and sockets meet

Goroutines don't talk to each other **through** the socket, they **serve** the sockets, usually one or two for each connection. In a chat, both tools work together:

```
client (process) ──> socket ──> goroutine ──> channel ──> goroutine ──> socket ──> client (process)
```

Be careful with:

- **TCP is a stream of bytes, not of messages.** One message can arrive in pieces, or two can arrive together. Define where each one ends (e.g. with `\n`)
- **Set a time limit** with `SetDeadline`. Without it, a client that stops answering can hold a goroutine forever
- `Accept` and `Read` don't receive `ctx`. To interrupt them, close the listener or the connection

> In daily work it's rare to use sockets directly. `net/http`, gRPC and the database drivers already use them internally. Use `net` for your own protocols, proxies or to learn.

See everything working in `15-tcp-chat`.

### Examples

| Topic | File |
|---|---|
| start goroutines, order and the end of main | `01-goroutines.go` |
| wait for many goroutines | `02-waitgroup.go` |
| channels with and without buffer | `03-channels-buffer.go` |
| channel of `any`, of a generic type and of a struct | `04-channel-types.go` |
| close, range, direction and broadcast | `05-close-range-direction.go` |
| cause, read and fix deadlocks | `06-deadlock.go` |
| timeout, default and nil channel | `07-select.go` |
| cause and detect a race condition | `08-race-condition.go` |
| protect the memory with Mutex and RWMutex | `09-mutex.go` |
| atomic operations and run only once | `10-atomic-once.go` |
| divide jobs between fixed goroutines | `11-worker-pool.go` |
| steps in sequence and limit of concurrency | `12-pipeline-semaphore.go` |
| test concurrent code | `13-race-test` |
| **extra:** compare process, thread and goroutine (only Linux) | `14-process-thread-goroutine.go` |
| **extra:** TCP chat, joining sockets, goroutines, channels and mutex | `15-tcp-chat` |

Run each one with `go run 01-goroutines.go`. For the `13`, enter the folder and run `go test -race`. Some files accept arguments, explained in their first lines.

For the `15`, run `go run ./15-tcp-chat/server` in one terminal and `go run ./15-tcp-chat/client` in two or more others.

Suggested exercise: in `03`, `09` and `11`, remove a buffer, a `Lock` or a `close`, try to guess what will happen and run it again, with and without `-race`.

### Good practices

- Know how each goroutine ends before creating it
- Let who calls decide about concurrency: prefer a normal function, that can be called with `go`, instead of a function that hides a goroutine
- Limit the quantity. Goroutines are cheap, but connections, memory and API limits aren't
- Never use `time.Sleep` to wait for a goroutine
- Keep the mutex next to the data it protects, and hold the lock for a short time
- Never copy a struct that has a `Mutex` or a `WaitGroup`. Pass a pointer
- Pass a `ctx` to goroutines that wait or take a long time, so they can be canceled (see `../06-context`)
- Run the tests with `-race` in the CI
