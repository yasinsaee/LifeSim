package domain

type Life struct {
	ID              string
	CharacterID     string
	BirthDate       Date
	CurrentDate     Date
	Age             uint16
	Turn            uint64
	Status          Status
	Attributes      Attributes
	Money           int64
	History         []HistoryEntry
	LastExecutionID string
	Revision        uint64
}

func NewLife(id string, characterID string, birthDate Date, currentDate Date, dice Dice) (*Life, error) {
	if id == "" {
		return nil, ErrInvalidID
	}

	if characterID == "" {
		return nil, ErrInvalidCharacterID
	}

	if !birthDate.IsValid() || !currentDate.IsValid() {
		return nil, ErrInvalidDate
	}

	age, err := birthDate.AgeAt(currentDate)
	if err != nil {
		return nil, err
	}

	if dice == nil {
		return nil, ErrInvalidDice
	}
	attributes, err := NewRandomAttributes(dice)
	if err != nil {
		return nil, err
	}

	return &Life{
		ID:          id,
		CharacterID: characterID,
		BirthDate:   birthDate,
		CurrentDate: currentDate,
		Age:         age,
		Turn:        0,
		Status:      StatusAlive,
		Attributes:  attributes,
		Money:       0,
		History:     make([]HistoryEntry, 0),
	}, nil
}

func (l *Life) AdvanceTurn() error {
	if l.Status != StatusAlive {
		return ErrLifeAlreadyEnded
	}

	nextDate, err := l.CurrentDate.AddYears(1)
	if err != nil {
		return err
	}

	nextAge, err := l.BirthDate.AgeAt(nextDate)
	if err != nil {
		return err
	}

	l.CurrentDate = nextDate
	l.Age = nextAge
	l.Turn++

	return nil
}

func (l *Life) ApplyEffect(delta Delta, money int64, note string) error {
	if l.Status != StatusAlive {
		return ErrLifeAlreadyEnded
	}

	if note == "" {
		return ErrInvalidHistoryEntry
	}

	if (money > 0 && l.Money > int64(^uint64(0)>>1)-money) ||
		(money < 0 && l.Money < -int64(^uint64(0)>>1)-1-money) {
		return ErrInvalidMoney
	}

	entry, err := NewHistoryEntry(l.Turn, l.Age, l.CurrentDate, note)
	if err != nil {
		return err
	}

	l.Attributes.Apply(delta)
	l.Money += money
	l.History = append(l.History, entry)

	if l.Attributes.Health == 0 {
		return l.End()
	}

	return nil
}

func (l *Life) End() error {
	if l.Status != StatusAlive {
		return ErrLifeAlreadyEnded
	}

	l.Status = StatusDead
	return nil
}
