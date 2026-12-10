package domain

import "time"

type ExecutionStatus string

const (
	ExecutionPending           ExecutionStatus = "pending"
	ExecutionRunning           ExecutionStatus = "running"
	ExecutionWaitingForChoices ExecutionStatus = "waiting_for_choices"
	ExecutionCompleted         ExecutionStatus = "completed"
	ExecutionFailed            ExecutionStatus = "failed"
)

type TurnResult struct {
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

type LifeState struct {
	ID          string
	CharacterID string
	Age         uint16
	Turn        uint64
	Year        int
	Month       int
	Day         int
}

type ExecutionState struct {
	Life         *LifeState
	PendingEvent *PendingEvent
}

type TurnExecution struct {
	ID          string
	CharacterID string
	TargetTurn  uint64
	Status      ExecutionStatus
	CurrentStep int
	TotalSteps  int
	OwnerID     string
	LeaseUntil  *time.Time
	State       *ExecutionState
	Result      *TurnResult
	StartedAt   time.Time
	CompletedAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewTurnExecution(
	id string,
	characterID string,
	targetTurn uint64,
	totalSteps int,
	now time.Time,
) *TurnExecution {
	return &TurnExecution{
		ID:          id,
		CharacterID: characterID,
		TargetTurn:  targetTurn,
		Status:      ExecutionPending,
		TotalSteps:  totalSteps,
		State:       &ExecutionState{},
		StartedAt:   now,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func (e *TurnExecution) Start(ownerID string, now, leaseUntil time.Time) {
	e.Status = ExecutionRunning
	e.OwnerID = ownerID
	e.LeaseUntil = &leaseUntil

	if e.StartedAt.IsZero() {
		e.StartedAt = now
	}

	e.UpdatedAt = now
}

func (e *TurnExecution) WaitForChoices(now time.Time) {
	e.Status = ExecutionWaitingForChoices
	e.OwnerID = ""
	e.LeaseUntil = nil
	e.UpdatedAt = now
}

func (e *TurnExecution) Complete(result *TurnResult, now time.Time) {
	e.Status = ExecutionCompleted
	e.Result = result
	e.OwnerID = ""
	e.LeaseUntil = nil
	e.CompletedAt = &now
	e.UpdatedAt = now
}

func (e *TurnExecution) Fail(now time.Time) {
	e.Status = ExecutionFailed
	e.OwnerID = ""
	e.LeaseUntil = nil
	e.UpdatedAt = now
}
