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

type TurnStatus string

const (
	TurnStatusCompleted         TurnStatus = "completed"
	TurnStatusWaitingForChoices TurnStatus = "waiting_for_choices"
)

type TurnResponse struct {
	Status       TurnStatus
	Life         *LifeState
	PendingEvent *EventDetails
}

type EventDetails struct {
	ID          string
	Code        string
	Title       string
	Description string
	Choices     []EventChoice
}

type EventChoice struct {
	ID          string
	Text        string
	Description string
	Effect      EventEffect
}

type EventEffect struct {
	Health    int
	Happiness int
	Smarts    int
	Looks     int
	Money     int64
}

type EffectInput struct {
	CharacterID  string
	ExpectedTurn uint64
	EffectID     string
	Effect       EventEffect
	Note         string
}