package domain

type Dice interface {
	IntN(n int) int
}
