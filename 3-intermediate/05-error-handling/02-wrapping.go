package main

import(
	"errors"
	"fmt"
	"os"
)

// wrapping: put an error inside another one, to add context without losing the original cause

// %w keeps the original error inside the new one
func readConfig(path string)([]byte, error){
	data, err := os.ReadFile(path)
	if( err != nil ){
		return nil, fmt.Errorf("reading config file: %w", err)
	}
	return data, nil
}

// we can wrap many times, each function adds its own context
func startApp()error{
	_, err := readConfig("missing.txt")
	if( err != nil ){
		return fmt.Errorf("starting app: %w", err)
	}
	return nil
}

// %v copies only the text. The original error is lost. Prefer use %w
func startAppWithoutWrap()error{
	_, err := readConfig("missing.txt")
	if( err != nil ){
		return fmt.Errorf("starting app: %v", err)
	}
	return nil
}

func main(){
	wrapped := startApp()
	notWrapped := startAppWithoutWrap()

	// the messages are identical
	fmt.Println(wrapped)    // starting app: reading config: open missing.txt: no such file or directory
	fmt.Println(notWrapped) // starting app: reading config: open missing.txt: no such file or directory

	// but only the first one still knows the cause. errors.Is opens each layer until find it
	fmt.Println(errors.Is(wrapped, os.ErrNotExist))    // true
	fmt.Println(errors.Is(notWrapped, os.ErrNotExist)) // false

	// == doesn't open the layers, so prefer errors.Is
	fmt.Println(wrapped == os.ErrNotExist) // false

	// errors.Join groups independent errors, like all the invalid fields of a form
	errName := errors.New("name is required")
	errAge := errors.New("age must be positive")
	joined := errors.Join(errName, errAge)
	fmt.Println(joined) // one error per line
	fmt.Println(errors.Is(joined, errAge)) // true
}
