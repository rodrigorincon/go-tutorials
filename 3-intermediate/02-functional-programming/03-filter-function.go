package main

import(
	"fmt"
)

type Person struct{
	name string
	age int
}

func filterInt(list []int, filterFunc func(int)bool)(resultList []int){
	for _, value := range list{
		if( filterFunc(value) ){
			resultList = append(resultList, value)
		}
	}
	return
}

func filterPerson(list []Person, filterFunc func(Person)bool)(resultList []Person){
	for _, value := range list{
		if( filterFunc(value) ){
			resultList = append(resultList, value)
		}
	}
	return
}

func findPerson(list []Person, filterFunc func(Person)bool)(*Person){
	for _, value := range list{
		if( filterFunc(value) ){
			return &value
		}
	}
	return nil
}

func main(){
	fmt.Println("--------------- Filter int")
	
	myArray := []int{1,2,3,4,5,6,7,8,9,0}
	evenNumbers := filterInt(myArray, func(value int)bool{
		return value % 2 == 0 // return only even numbers
	})
	oddNumbers := filterInt(myArray, func(value int)bool{
		return value % 2 != 0 // return only odd numbers
	})
	fmt.Println("original:", myArray)
	fmt.Println("filtered:", evenNumbers)
	fmt.Println("other filter:", oddNumbers)

	fmt.Println("-------------- Filter person")

	p1 := Person{"joao", 12}
	p2 := Person{"jose", 18}
	p3 := Person{"maria", 7}
	p4 := Person{"ana", 20}
	people := []Person{p1,p2,p3,p4}

	legalAgePeople := filterPerson(people, func(person Person)bool{
		return person.age >= 18
	})
	fmt.Println("original:", people)
	fmt.Println("filtered:", legalAgePeople)

	fmt.Println("-------------- Find person")

	person := findPerson(people, func(person Person)bool{
		return person.name == "maria"
	})
	if(person != nil){
		fmt.Println("Pessoa encontrada: ", person)
	}else{
		fmt.Println("Pessoa NÃO encontrada")
	}

	person = findPerson(people, func(person Person)bool{
		return person.name == "paulo"
	})
	if(person != nil){
		fmt.Println("Pessoa encontrada: ", person)
	}else{
		fmt.Println("Pessoa NÃO encontrada")
	}
}