package main

import(
	"fmt"
)

type Person struct{
	name string
	age int
}

func mapStr(list []string, mapFunc func(string)int)(resultList []int){
	for _, value := range list{
		mappedValue := mapFunc(value)
		resultList = append(resultList, mappedValue)
	}
	return
}

func mapPerson(list []Person, mapFunc func(Person)int)(resultList []int){
	for _, value := range list{
		mappedValue := mapFunc(value)
		resultList = append(resultList, mappedValue)
	}
	return
}

func main(){
	fmt.Println("--------------- Map Str to AscII")
	myArray := []string{"a","b","c","d"}
	ascIIChars := mapStr(myArray, func(letter string)int{
		return int([]byte(letter)[0]) // return the ascii number of the letter
	})
	fmt.Println("original:", myArray)
	fmt.Println("mapped:", ascIIChars)

	fmt.Println("--------------- Map to get only a field from Person")
	p1 := Person{"joao", 12}
	p2 := Person{"jose", 18}
	p3 := Person{"maria", 7}
	p4 := Person{"ana", 20}
	people := []Person{p1,p2,p3,p4}
	ages := mapPerson(people, func(person Person)int{
		return person.age // return the age of each person
	})
	fmt.Println("Ages:", ages)	
}