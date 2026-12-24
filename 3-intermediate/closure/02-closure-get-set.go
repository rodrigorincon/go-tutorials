package main

import(
	"fmt"
)

// one feature of closure is the only way to access the data is by the function, so the variable becomes private and we can create
// getter and setter for it
func myFunction()(func()int, func(int)){
	data := 0
	
	getter := func ()int{
		return data
	}
	
	setter := func (param int){
		data = param
	}

	return getter, setter
}

func main(){
	getData, setData := myFunction()

	setData(5)
	fmt.Println("Data: ", getData())
	setData(1)
	fmt.Println("Data: ", getData())
	setData(68)
	fmt.Println("Data: ", getData())
}