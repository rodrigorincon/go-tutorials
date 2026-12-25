package main

import(
	"errors"
	"fmt"
)

// in Go exists the concept of sentinel: an error saved in a component variable, so who calls the function can identify it.
// Works like a Error child class, but remember that's not it, just looks like. It's an Error object instance with a specific 
// error message that can be reused in many places and used in conditional clauses to ensure an error is its type. And you just
// need to change the error message in a single place.
// By convention the name starts with Err (or err, if it's private)
var ErrNoPrize = errors.New("player doesn't win any prize")
var ErrPlayerNotFound = errors.New("player is not participating of this competition")

func prizeAwarded(player string)(string, error){
	positions := map[string]int{"joao": 1, "maria": 2, "jose": 3, "pedro": 4}
	prizes := []string{"travel", "book", "cookie"}

	position, ok := positions[player]
	if( !ok ){
		return "", ErrPlayerNotFound
	}
	if( position > len(prizes) ){
		return "", ErrNoPrize
	}
	return prizes[position-1], nil
}

func main(){
	for _, player := range([]string{"maria", "jose", "pedro", "bob"}) {
		prize, err := prizeAwarded(player)

		// BAD: if err.Error() == "player doesn't win any prize". It breaks if someone changes the text
		// GOOD: errors.Is compares the error itself, not the message (compares if it's the same instance)
		switch {
		case err == nil:
			fmt.Println(player, "won a", prize)
		case errors.Is(err, ErrNoPrize):
			fmt.Println(player, "played, but won nothing")
		case errors.Is(err, ErrPlayerNotFound):
			fmt.Println(player, "needs to register first")
		default:
			fmt.Println("unexpected error:", err)
		}
	}

	// two errors with the same text are different errors
	fmt.Println(errors.New("same text") == errors.New("same text")) // false
}
