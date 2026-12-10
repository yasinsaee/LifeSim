package domain

import (
	"strings"
	"time"
	"unicode/utf8"
)

const maxNameLen = 40

type Dice interface{ IntN(n int) int }

type HistoryEntry struct {
	Age  int
	Text string
}

type Character struct {
	ID         string
	Name       string
	Gender     Gender
	Age        int
	Status     Status
	Attributes Attributes
	Money      int
	History    []HistoryEntry
	Version    int64
	BirthDate  time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func New(id, name string, gender Gender, attrs Attributes, now time.Time) (*Character, error) {
	name = strings.TrimSpace(name)
	if n := utf8.RuneCountInString(name); n == 0 || n > maxNameLen {
		return nil, ErrInvalidName
	}
	if !gender.Valid() {
		return nil, ErrInvalidGender
	}
	c := &Character{
		ID:         id,
		Name:       name,
		Gender:     gender,
		Status:     StatusAlive,
		Attributes: attrs,
		BirthDate:  now,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	c.record(name + " was born.")
	return c, nil
}

func (c *Character) IsAlive() bool { return c.Status == StatusAlive }

func (c *Character) Stage() Stage { return StageOf(c.Age) }

func (c *Character) AgeUp(dice Dice) error {
	if !c.IsAlive() {
		return ErrDead
	}
	c.Age++
	if c.Age >= 40 {
		c.Attributes = c.Attributes.Apply(Delta{Health: -1 - (c.Age-40)/20})
	}
	switch {
	case c.Age >= 70 && dice.IntN(100) < (c.Age-69)*2:
		c.Die("You died peacefully of old age.")
	case c.Attributes.Health == MinAttribute:
		c.Die("Your health gave out.")
	}
	return nil
}

func (c *Character) ApplyEffect(d Delta, money int, note string) error {
	if !c.IsAlive() {
		return ErrDead
	}
	c.Attributes = c.Attributes.Apply(d)
	c.Money += money
	if note != "" {
		c.record(note)
	}
	if c.Attributes.Health == MinAttribute {
		c.Die("Your health gave out.")
	}
	return nil
}

func (c *Character) Die(cause string) {
	c.Status = StatusDead
	c.record(cause)
}

func (c *Character) record(text string) {
	c.History = append(c.History, HistoryEntry{Age: c.Age, Text: text})
}
