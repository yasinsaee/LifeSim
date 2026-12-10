package domain

type HistoryEntry struct {
	Turn uint64
	Age  uint16
	Date Date
	Text string
}

func NewHistoryEntry(turn uint64, age uint16, date Date, text string) (HistoryEntry, error) {
	if !date.IsValid() || text == "" {
		return HistoryEntry{}, ErrInvalidHistoryEntry
	}

	return HistoryEntry{
		Turn: turn,
		Age:  age,
		Date: date,
		Text: text,
	}, nil
}
