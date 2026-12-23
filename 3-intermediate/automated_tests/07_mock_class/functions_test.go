package some_package

import(
	"testing"
  	"github.com/stretchr/testify/assert" // run "go get github.com/stretchr/testify" to install the library
  	"github.com/stretchr/testify/mock"
)

// lib documentation: https://pkg.go.dev/github.com/stretchr/testify@v1.10.0/assert
// lib documentation (mock): https://pkg.go.dev/github.com/stretchr/testify@v1.10.0/mock
type mockClass struct { 
	mock.Mock
	Competition
}
// mocking the methods
func (m *mockClass) HasPlayer(player string)bool {
	args := m.Called(player)
  return args.Bool(0) // return the value defined in the test as the response for this method
}
func (m *mockClass) GetPlayerPosition(player string)int {
	args := m.Called(player)
  return args.Int(0) // return the value defined in the test as the response for this method
}

func TestStruct(t *testing.T){
	var m mockClass = mockClass{
		Competition: Competition{
			Name: "my game",
			Prizes: []string{"travel", "book", "cookie"},
		},
	}
	m.Competition.testMethods = &m // fill testMethods with mocked functions, so methods() can use them instead original version
	m.On("HasPlayer", "jhon").Return(true).Once() // when runs this method with this param, return this response
	m.On("GetPlayerPosition", "jhon").Return(1).Once() // when runs this method with this param, return this response
	
	prize, err := m.PrizeAwarded("jhon")
	assert.Nil(t, err)
	assert.Equal(t, "book", prize)

	// second test, testing if jhon is not playing
	m.On("HasPlayer", "jhon").Return(false).Once()
	
	prize, err = m.PrizeAwarded("jhon")
	assert.Error(t, err)
	assert.Equal(t, "player is not participating of this competition", err.Error())
	assert.Empty(t, prize) // assert.Empty checks if value is "", nil, false, 0 or []
	m.AssertNumberOfCalls(t, "GetPlayerPosition", 1)

	// third test, testing if jhon didnt win a prize
	m.On("HasPlayer", "jhon").Return(true).Once()
	m.On("GetPlayerPosition", "jhon").Return(5).Once()
	
	prize, err = m.PrizeAwarded("jhon")
	assert.Error(t, err)
	assert.Equal(t, "player doesn't win any prize", err.Error())
	assert.Empty(t, prize)

	//additional methods
	methodWasCalled := m.AssertCalled(t, "GetPlayerPosition", "jhon") // check if a method was called. You can pass params to check if the method receives these specifics args
	assert.True(t, methodWasCalled)
	methodCalled2Times := m.AssertNumberOfCalls(t, "GetPlayerPosition", 2) // check if a method was called only X times
	assert.True(t, methodCalled2Times)
	m.AssertExpectations(t)

}