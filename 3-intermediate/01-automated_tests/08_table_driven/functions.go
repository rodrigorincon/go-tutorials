package some_package

import("errors")

func StudentPass(grades []int, average int)bool{
	if( len(grades) == 0 ){
		return false
	}

	total := 0
	for _, grade := range(grades) {
		total += grade
	}
	studentAverage := float32(total) / float32(len(grades))
	return studentAverage >= float32(average)
}

func Divide(a int, b int)(int, error){
	if( b == 0 ){
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}
