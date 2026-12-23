package some_package

import(
	"testing"
  	"github.com/stretchr/testify/assert" // run "go get github.com/stretchr/testify" to install the library
  	"github.com/stretchr/testify/mock"
)

// lib documentation: https://pkg.go.dev/github.com/stretchr/testify@v1.10.0/assert
// lib documentation (mock): https://pkg.go.dev/github.com/stretchr/testify@v1.10.0/mock
type mockApiFunc struct { 
	mock.Mock 
}
func (m *mockApiFunc) FakeApiValidateIdNumber(identity string)bool {
	args := m.Called(identity)
  return args.Bool(0)
}

func TestValidPerson(t *testing.T){
	var m mockApiFunc
	identityNumber := "123.123.123-12"
	m.On("FakeApiValidateIdNumber", identityNumber).Return(true).Once()

	// swap the original var (that points to function) to the mock and back to orignal in the end
	originalFunc := validateIdNumberVar
	validateIdNumberVar = m.FakeApiValidateIdNumber
	t.Cleanup(func() {
		validateIdNumberVar = originalFunc
	})

	person := CreatePerson(identityNumber, "jhon")
	assert.Equal(t, 123, person.Id)
	assert.Equal(t, "jhon", person.Name)
	assert.Equal(t, identityNumber, person.IdentityNumber)
	m.AssertExpectations(t)
}

func TestInalidPerson(t *testing.T){
	var m mockApiFunc
	identityNumber := "123.123.123-12"
	m.On("FakeApiValidateIdNumber", identityNumber).Return(false).Once()

	// swap the original var (that points to function) to the mock and back to orignal in the end
	originalFunc := validateIdNumberVar
	validateIdNumberVar = m.FakeApiValidateIdNumber
	t.Cleanup(func() {
		validateIdNumberVar = originalFunc
	})

	person := CreatePerson(identityNumber, "jhon")
	assert.Nil(t, person)
	m.AssertExpectations(t)
}