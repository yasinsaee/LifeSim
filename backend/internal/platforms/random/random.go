// Package random provides shared random number generation.
package random

import mathrand "math/rand/v2"

type Dice struct{}

func NewDice() *Dice {
	return &Dice{}
}

func (d *Dice) IntN(n int) int {
	return mathrand.IntN(n)
}