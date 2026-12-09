package domain

const (
	MinAttribute = 0
	MaxAttribute = 100
)

// Attributes are the 0-100 meters of a character.
type Attributes struct {
	Health    int
	Happiness int
	Smarts    int
	Looks     int
}

// Delta is a signed change to Attributes.
type Delta struct {
	Health    int
	Happiness int
	Smarts    int
	Looks     int
}

// Apply returns new Attributes with d added, clamped to 0-100.
func (a Attributes) Apply(d Delta) Attributes {
	return Attributes{
		Health:    clamp(a.Health + d.Health),
		Happiness: clamp(a.Happiness + d.Happiness),
		Smarts:    clamp(a.Smarts + d.Smarts),
		Looks:     clamp(a.Looks + d.Looks),
	}
}

// RandomAttributes rolls the starting meters of a newborn (30-90 each).
func RandomAttributes(d Dice) Attributes {
	roll := func() int { return 30 + d.IntN(61) }
	return Attributes{Health: roll(), Happiness: roll(), Smarts: roll(), Looks: roll()}
}

func clamp(v int) int { return max(MinAttribute, min(MaxAttribute, v)) }
