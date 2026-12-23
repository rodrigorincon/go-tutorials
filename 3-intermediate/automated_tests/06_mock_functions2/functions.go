package some_package

type Person struct{
	Id int
	IdentityNumber string
	Name string
}

// it's not possible mock an internal function. To mock it we need to wrap the function in a var and swap the var for the
// mocked response
var validateIdNumberVar = ApiValidateIdNumber

// function that call other function
func CreatePerson(identityNumber string, name string) *Person{
	if( !validateIdNumberVar(identityNumber) ){ return nil }

	return &Person{
		Id: 123,
		IdentityNumber: identityNumber,
		Name: name,
	}
}

// function to be mocked
func ApiValidateIdNumber(identity string)bool{
	// let's imagine here we have an api call to validate it
	return true
}
