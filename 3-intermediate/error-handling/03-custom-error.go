package main

import(
	"errors"
	"fmt"
)

// custom error: a type that carries data. Any type with the method "Error() string" is an error

type StatusError struct{
	Code int
	URL string
}

func (se *StatusError) Error()string{
	return fmt.Sprintf("unexpected status %d in %s", se.Code, se.URL)
}

func fetch(url string, status int)error{
	// let's imagine here we have an http call
	if( status != 200 ){
		return &StatusError{Code: status, URL: url}
	}
	return nil
}

func fetchUser(status int)error{
	err := fetch("/users/1", status)
	if( err != nil ){
		return fmt.Errorf("fetching user: %w", err)
	}
	return nil
}

func main(){
	for _, status := range([]int{200, 404, 503}) {
		err := fetchUser(status)
		if( err == nil ){
			fmt.Println(status, "ok")
			continue
		}

		// errors.Is answers "is it this error?"
		// errors.As answers "is it an error of this type?" and fills the variable with it.
		// It opens the layers too, so it works with wrapped errors
		var statusErr *StatusError // must be the same type that was returned (here, a pointer)
		if( errors.As(err, &statusErr) ){ // pay attention to the &. Need to be a pointer to write in it the values
			if( statusErr.Code >= 500 ){
				fmt.Println(statusErr.Code, "server problem, try again later")
			} else {
				fmt.Println(statusErr.Code, "problem in our request to", statusErr.URL)
			}
		}

		// since Go 1.26 we can do the same without declaring the variable before:
		// if statusErr, ok := errors.AsType[*StatusError](err); ok { ... }
	}
}
