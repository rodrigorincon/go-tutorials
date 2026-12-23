package some_package

import(
	"slices"
	"errors"
)

// we can't mock methods, so we need to transform their methods in interfaces, so that way the mock is another implementation of
// the interface
type competitionPlayerMethods interface {
	HasPlayer(player string) bool
	GetPlayerPosition(player string) int
}

type Competition struct{
	Name string
	Players []string
	Prizes []string
	testMethods competitionPlayerMethods // only filled in tests, to receive the mock
}
// methods to be mocked
func (c Competition) HasPlayer(player string)bool{
	return slices.Contains(c.Players, player)
}
func (c Competition) GetPlayerPosition(player string)int{
	return slices.Index(c.Players, player)
}

// we wrap the methods in a new method, that decides if use the real version or mocked versions
func (c Competition) methods() competitionPlayerMethods{
	if( c.testMethods != nil ){ return c.testMethods }
	return c
}

// method that calls other methods
func (c Competition) PrizeAwarded(player string) (prize string, err error){
	if( len(c.Prizes) == 0 ){ return "", errors.New("don't have prizes") }
	if( !c.methods().HasPlayer(player) ){ return "", errors.New("player is not participating of this competition") }
	position := c.methods().GetPlayerPosition(player)

	if( position >= len(c.Prizes) ){
		return "", errors.New("player doesn't win any prize")
	}

	return c.Prizes[position], nil
}