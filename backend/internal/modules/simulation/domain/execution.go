package domain

import "time"

type ExecutionStatus string

const (
	ExecutionPending   ExecutionStatus = "pending"
	ExecutionRunning   ExecutionStatus = "running"
	ExecutionCompleted ExecutionStatus = "completed"
	ExecutionFailed    ExecutionStatus = "failed"
)

type TurnExecution struct {
	ID          string
	CharacterID string
	TargetTurn  uint64
	Status      ExecutionStatus
	CurrentStep int
	TotalSteps  int
	StartedAt   time.Time
	CompletedAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewTurnExecution(id string, characterID string, targetTurn uint64, totalSteps int, now time.Time) *TurnExecution {
	return &TurnExecution{
		ID:          id,
		CharacterID: characterID,
		TargetTurn:  targetTurn,
		Status:      ExecutionPending,
		CurrentStep: 0,
		TotalSteps:  totalSteps,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func (e *TurnExecution) Start(now time.Time) {
	e.Status = ExecutionRunning
	e.StartedAt = now
	e.UpdatedAt = now
}

func (e *TurnExecution) CompleteStep(now time.Time) {
	e.CurrentStep++
	e.UpdatedAt = now
}

func (e *TurnExecution) Complete(now time.Time) {
	e.Status = ExecutionCompleted
	e.CompletedAt = &now
	e.UpdatedAt = now
}

func (e *TurnExecution) Fail(now time.Time) {
	e.Status = ExecutionFailed
	e.UpdatedAt = now
}
