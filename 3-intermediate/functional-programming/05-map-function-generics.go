package main

import (
	"fmt"
	"strings"
)

type Person struct {
	name string
	age  int
}

// can't do mapStr(list []string, mapFunc func(string) any) (resultList []any). We can pass a param any in a function header 
// (but not recommended) but we need to typecast it every time. Use generics is better
func mapStr[R any](list []string, mapFunc func(string) R) (resultList []R) {
	for _, value := range list {
		mappedValue := mapFunc(value)
		resultList = append(resultList, mappedValue)
	}
	return
}

func mapPerson[R any](list []Person, mapFunc func(Person) R) (resultList []R) {
	for _, value := range list {
		mappedValue := mapFunc(value)
		resultList = append(resultList, mappedValue)
	}
	return
}

func main() {
	myArray := []string{"a", "b", "c", "d"}
	fmt.Println("original:", myArray)
	
	asciiChars := mapStr(myArray, func(letter string) int {
		return int([]byte(letter)[0])
	})
	fmt.Println("mapped to ASCII:", asciiChars)

	upperLetters := mapStr(myArray, func(letter string) string {
		return strings.ToUpper(letter)
	})
	fmt.Println("converted do uppercase:", upperLetters)

	fmt.Println("--------------- Map Person to fields")
	people := []Person{
		{"joao", 12},
		{"jose", 18},
		{"maria", 7},
		{"ana", 20},
	}
	ages := mapPerson(people, func(person Person) int {
		return person.age
	})
	names := mapPerson(people, func(person Person) string {
		return person.name
	})
	fmt.Println("ages:", ages)
	fmt.Println("names:", names)
}