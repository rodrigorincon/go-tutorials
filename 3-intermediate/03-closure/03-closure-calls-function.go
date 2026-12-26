package main

import(
	"fmt"
)

func processData() func(){
	remainingTries := 3

	proc := func (){
		fmt.Println("Processing data ")
		fmt.Println("Failed in process data. Try again. You have more ", remainingTries, "tries")
	}
	
	return func (){
		if( remainingTries <= 0){
			fmt.Println("Max tries reached. You can't try anymore")
			return
		}
		remainingTries -= 1
		proc()
	}
}

func main(){
	procVal := processData()
	procVal()
	procVal()
	procVal()
	procVal()
	procVal()
}