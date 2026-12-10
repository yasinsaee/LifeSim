package domain

type Attributes struct {
	Health    uint8
	Happiness uint8
	Smarts    uint8
	Looks     uint8
}

func NewRandomAttributes(dice Dice) (Attributes, error) {
	if dice == nil {
		return Attributes{}, ErrInvalidDice
	}

	return Attributes{
		Health:    randomAttribute(dice, 60, 100),
		Happiness: randomAttribute(dice, 40, 100),
		Smarts:    randomAttribute(dice, 30, 100),
		Looks:     randomAttribute(dice, 30, 100),
	}, nil
}

func randomAttribute(dice Dice, min, max int) uint8 {
	return uint8(min + dice.IntN(max-min+1))
}

func NewAttributes(
	health, happiness, smarts, looks uint8,
) (Attributes, error) {
	attrs := Attributes{
		Health:    health,
		Happiness: happiness,
		Smarts:    smarts,
		Looks:     looks,
	}

	if !attrs.IsValid() {
		return Attributes{}, ErrInvalidAttributes
	}

	return attrs, nil
}

func (a Attributes) IsValid() bool {
	return a.Health <= 100 &&
		a.Happiness <= 100 &&
		a.Smarts <= 100 &&
		a.Looks <= 100
}

func (a *Attributes) Apply(delta Delta) {
	a.Health = applyDelta(a.Health, delta.Health)
	a.Happiness = applyDelta(a.Happiness, delta.Happiness)
	a.Smarts = applyDelta(a.Smarts, delta.Smarts)
	a.Looks = applyDelta(a.Looks, delta.Looks)
}

func applyDelta(value uint8, delta int) uint8 {
	result := int(value) + delta

	if result < 0 {
		return 0
	}

	if result > 100 {
		return 100
	}

	return uint8(result)
}
