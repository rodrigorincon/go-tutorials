package main

import("fmt")

// the trap: an "error" can be different from nil even when there is no error

type AgeError struct{
	Age int
}

func (ae *AgeError) Error()string{
	return fmt.Sprintf("invalid age: %d", ae.Age)
}

// WRONG: error is an interface, and an interface stores two things: type and value.
// Here it returns (type *AgeError, value nil). An interface is only nil when both are nil
func validateWrong(age int)error{
	var err *AgeError // nil pointer
	if( age < 0 ){
		err = &AgeError{Age: age}
	}
	return err
}

// RIGHT: return nil directly
func validateRight(age int)error{
	if( age < 0 ){
		return &AgeError{Age: age}
	}
	return nil
}

func main(){
	// 20 is a valid age, so both should be nil
	wrong := validateWrong(20)
	fmt.Println(wrong != nil)      // true (must be false)
	fmt.Printf("%T\n", wrong)      // *main.AgeError (the type is there, that's why it isn't nil)

	right := validateRight(20)
	fmt.Println(right != nil)      // false
	fmt.Printf("%T\n", right)      // <nil>

	err := validateRight(-1)
	fmt.Println(err != nil)				 // true
	fmt.Println(err) 							 // invalid age: -1
}
