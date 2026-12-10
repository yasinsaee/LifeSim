package mongodb

import (
	"time"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/domain"
)

type ExecutionRecord struct {
	ID          string                 `bson:"_id"`
	CharacterID string                 `bson:"character_id"`
	TargetTurn  uint64                 `bson:"target_turn"`
	Status      domain.ExecutionStatus `bson:"status"`
	CurrentStep int                    `bson:"current_step"`
	TotalSteps  int                    `bson:"total_steps"`
	StartedAt   time.Time              `bson:"started_at"`
	CompletedAt *time.Time             `bson:"completed_at,omitempty"`
	CreatedAt   time.Time              `bson:"created_at"`
	UpdatedAt   time.Time              `bson:"updated_at"`
}

func toRecord(e *domain.TurnExecution) *ExecutionRecord {
	return &ExecutionRecord{
		ID:          e.ID,
		CharacterID: e.CharacterID,
		TargetTurn:  e.TargetTurn,
		Status:      e.Status,
		CurrentStep: e.CurrentStep,
		TotalSteps:  e.TotalSteps,
		StartedAt:   e.StartedAt,
		CompletedAt: e.CompletedAt,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
	}
}

func toDomain(r *ExecutionRecord) *domain.TurnExecution {
	return &domain.TurnExecution{
		ID:          r.ID,
		CharacterID: r.CharacterID,
		TargetTurn:  r.TargetTurn,
		Status:      r.Status,
		CurrentStep: r.CurrentStep,
		TotalSteps:  r.TotalSteps,
		StartedAt:   r.StartedAt,
		CompletedAt: r.CompletedAt,
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
	}
}
