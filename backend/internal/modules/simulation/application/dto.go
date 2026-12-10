package application

type AdvanceInput struct {
	CharacterID  string
	ExpectedTurn uint64
}

type ResumeInput struct {
	CharacterID  string
	ExpectedTurn uint64
}

type TurnState struct {
	CharacterID    string
	ExpectedTurn   uint64
	ExecutionID    string
	Life           *LifeState
	PendingEvent   *PendingEvent
	SelectedChoice *SelectedChoice
}

type LifeState struct {
	ID          string
	CharacterID string
	Age         uint16
	Turn        uint64
	Year        int
	Month       int
	Day         int
}

type PendingEvent struct {
	EventID string
	Turn    uint64
}

type SelectedChoice struct {
	LifeID   string
	EventID  string
	ChoiceID string
	Turn     uint64
}