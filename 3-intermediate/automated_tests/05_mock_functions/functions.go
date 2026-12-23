package some_package

type Person struct{
	Id int
	IdentityNumber string
	Name string
}

// it's not possible to mock a function, because it changes its behavior in execution time. So to mock or we pass the function as param
// (in tests we pass a different function than in prod) or use interfaces to swap the functions/methods
func CreatePerson(identityNumber string, name string, validateIdNumber func(string) bool) *Person{
	if( !validateIdNumber(identityNumber) ){ return nil }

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
