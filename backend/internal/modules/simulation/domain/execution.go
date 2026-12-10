package domain

import "time"

type ExecutionStatus string

const (
	ExecutionPending   ExecutionStatus = "pending"
	ExecutionRunning   ExecutionStatus = "running"
	ExecutionCompleted ExecutionStatus = "completed"
	ExecutionFailed    ExecutionStatus = "failed"
)

type TurnResult struct {
	CharacterID string
	Age         uint16
	Turn        uint64
	Year        int
	Month       int
	Day         int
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
