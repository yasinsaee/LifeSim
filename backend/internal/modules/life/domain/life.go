package domain

type Life struct {
	ID              string
	CharacterID     string
	BirthDate       Date
	CurrentDate     Date
	Age             uint16
	Turn            uint64
	Status          Status
	LastExecutionID string
}

func NewLife(id string, characterID string, birthDate Date, currentDate Date) (*Life, error) {
	if id == "" {
		return nil, ErrInvalidID
	}

	if characterID == "" {
		return nil, ErrInvalidCharacterID
	}

	age, err := birthDate.AgeAt(currentDate)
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

	l.CurrentDate = nextDate
	l.Turn++

	age, err := l.BirthDate.AgeAt(l.CurrentDate)
	if err != nil {
		return err
	}

	l.Age = age

	return nil
}

func (l *Life) End() error {
	if l.Status != StatusAlive {
		return ErrLifeAlreadyEnded
	}

	l.Status = StatusDead
	return nil
}
