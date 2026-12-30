package main

import (
	"fmt"
	"strings"
)

// THE TYPE OF A CHANNEL
// - "chan T" carries only values of the type T. The compiler refuses any other type
// - T can be anything: int, string, struct, pointer, function, even another channel
//
//                  type is checked...            who receives...                    use when...
// chan struct      when compiling                uses the value directly            you know the type (most cases)
// chan T           when compiling                uses the value directly            the same code serves many types
// chan any         only when running             needs to discover the type first   don't use!

type Person struct {
	Name string
	Age  int
}

// 1. channel of any: accepts everything. DON'T USE IT, it's here just to know that it's possible
//
// NEGATIVE POINTS OF any
// - no help from the compiler: a wrong type is only discovered when running, maybe in production
// - who receives must discover the type (type switch or type assertion) before using the value
// - value.(int) without "ok" causes a PANIC if the type is another one
// - a new type sent by someone may be silently ignored by a receiver that doesn't know it
// - the signature documents nothing: "chan any" doesn't say what comes from there
// - putting a value inside an any may allocate memory, which costs more in code that runs many times
//
// If the types are different but have a behavior in common, prefer an interface with methods, like chan fmt.Stringer
func channelOfAny() {
	ch := make(chan any, 4)
	ch <- 42
	ch <- "hello"
	ch <- Person{Name: "Ana", Age: 30}
	ch <- 3.14 // compiles normally, but the switch below doesn't know float64
	close(ch)  // no more values: it allows the range to end (see 05-close-range-direction.go)

	for value := range ch {
		// value + 1 doesn't compile here: an any has no operations, even if there is an int inside
		switch v := value.(type) {
		case int:
			fmt.Println("int:", v+1)
		case string:
			fmt.Println("string:", strings.ToUpper(v))
		case Person:
			fmt.Println("person:", v.Name)
		default: // without it, the unknown type would disappear without any warning
			fmt.Printf("unknown type: %T\n", v)
		}
	}
}

// the most common accident with any: the assertion of the wrong type
func wrongAssertion() {
	ch := make(chan any, 2)
	ch <- "42" // a string, but the receiver expects an int
	ch <- "42"

	number, ok := (<-ch).(int) // with "ok": no panic, number is the zero value
	fmt.Println(number, ok)    // 0 false

	defer func() { fmt.Println("panic:", recover()) }()
	value := (<-ch).(int)                                                       // without "ok": panic
	fmt.Println("this line is never executed because line above breaks", value) // it's not printed
}

// 2. channel with generics: T is decided by who calls, and from there the channel has only that type.
//
// chan any       one channel, with values of MIXED types
// chan T         each channel has ONE type, but the function works for all of them
//
// WHEN GENERICS ARE ACCEPTABLE
// - the logic is the same for any type, and only the type changes: send, collect, filter, merge channels, worker pool
// - you'd need to copy the same function for int, string, Person...
// - you'd use any only to avoid this copy. Generics avoid it too, without losing the type
//
// WHEN TO AVOID
// - there is only one type: use it directly. Write the concrete code first, and change it when the second type appears
// - the logic changes for each type: use an interface with methods, or separate functions

// [T any] here is NOT the same as chan any: it only says that T has no restriction. The type is still checked
func send[T any](values ...T) <-chan T {
	ch := make(chan T, len(values)) // there is space for all, so it never blocks and doesn't need a goroutine
	for _, value := range values {
		ch <- value
	}
	close(ch)
	return ch
}

func collect[T any](ch <-chan T) []T {
	var channelValues []T
	for value := range ch {
		channelValues = append(channelValues, value)
	}
	return channelValues
}

func channelWithGenerics() {
	// the compiler discovers T by the arguments. It's the same as send[int](1, 2, 3)
	numbers := collect(send(1, 2, 3))
	fmt.Println("int:", numbers[0]+numbers[1]) // it's a real int: no type assertion

	words := collect(send("go", "is", "fun"))
	fmt.Println("string:", strings.Join(words, " "))

	people := collect(send(Person{"Ana", 30}, Person{"Bob", 25}))
	fmt.Println("people:", people[0].Name, people[1].Name)

	// send(1, "go") // compile error: with any, this mistake would only appear when running
}

// 3. channel of a struct: the most common in real code. Use it to send many related data in a single value
//
// chan Person    sends a COPY: the receiver can change it without affecting the sender. It's the safest, start with it
// chan *Person   sends the address: both see the same memory. It avoids copying a big struct, but if one side changes it
//
//	use pointer can create a race condition (see 08-race-condition.go)
func channelOfPerson() {
	ch := make(chan Person)

	go func() {
		defer close(ch)
		ch <- Person{Name: "Ana", Age: 30}
		ch <- Person{Name: "Bob", Age: 25}
		// ch <- "Carl" // compile error: only Person enters here
	}()

	for person := range ch {
		fmt.Println(person.Name, "is", person.Age) // the fields are available directly
	}

	// proof of the copy
	original := Person{Name: "Carl", Age: 40}
	ch2 := make(chan Person, 1)
	ch2 <- original // without the buffer 1 the code will stuck here forever
	received := <-ch2
	received.Age = 99
	fmt.Println("original:", original.Age, "received:", received.Age) // 40 99

	// passing as pointer
	originalPointer := Person{Name: "Carl", Age: 40}
	ch3 := make(chan *Person, 1)
	ch3 <- &originalPointer // without the buffer 1 the code will stuck here forever
	receivedPointer := <-ch3
	receivedPointer.Age = 99
	fmt.Println("original:", originalPointer.Age, "received:", receivedPointer.Age) // 99 99
}

func main() {
	fmt.Println("--- 1. channel of any")
	channelOfAny()
	fmt.Println("--- 1. wrong type assertion")
	wrongAssertion()
	fmt.Println("--- 2. channel with generics")
	channelWithGenerics()
	fmt.Println("--- 3. channel of Person")
	channelOfPerson()

	// WHICH ONE TO USE: start with the concrete type (chan Person). If the same code is needed for other types, use generics.
	// Leave any for the last case, when the type can't be known before running
}
