
package mongodb

import (
	"time"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/simulation/domain"
)

type TurnResultRecord struct {
	CharacterID string `bson:"character_id"`
	Age         uint16 `bson:"age"`
	Turn        uint64 `bson:"turn"`
	Year        int    `bson:"year"`
	Month       int    `bson:"month"`
	Day         int    `bson:"day"`
}

type ExecutionRecord struct {
	ID          string                  `bson:"_id"`
	CharacterID string                  `bson:"character_id"`
	TargetTurn  uint64                  `bson:"target_turn"`
	Status      domain.ExecutionStatus  `bson:"status"`
	CurrentStep int                     `bson:"current_step"`
	TotalSteps  int                     `bson:"total_steps"`

	OwnerID    string     `bson:"owner_id"`
	LeaseUntil *time.Time `bson:"lease_until,omitempty"`

	Result      *TurnResultRecord `bson:"result,omitempty"`
	StartedAt   time.Time         `bson:"started_at"`
	CompletedAt *time.Time        `bson:"completed_at,omitempty"`
	CreatedAt   time.Time         `bson:"created_at"`
	UpdatedAt   time.Time         `bson:"updated_at"`
}

func toRecord(e *domain.TurnExecution) *ExecutionRecord {
	record := &ExecutionRecord{
		ID:          e.ID,
		CharacterID: e.CharacterID,
		TargetTurn:  e.TargetTurn,
		Status:      e.Status,
		CurrentStep: e.CurrentStep,
		TotalSteps:  e.TotalSteps,
		OwnerID:     e.OwnerID,
		LeaseUntil:  e.LeaseUntil,
		StartedAt:   e.StartedAt,
		CompletedAt: e.CompletedAt,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
	}

	if e.Result != nil {
		record.Result = &TurnResultRecord{
			CharacterID: e.Result.CharacterID,
			Age:         e.Result.Age,
			Turn:        e.Result.Turn,
			Year:        e.Result.Year,
			Month:       e.Result.Month,
			Day:         e.Result.Day,
		}
	}

	return record
}

func toDomain(r *ExecutionRecord) *domain.TurnExecution {
	execution := &domain.TurnExecution{
		ID:          r.ID,
		CharacterID: r.CharacterID,
		TargetTurn:  r.TargetTurn,
		Status:      r.Status,
		CurrentStep: r.CurrentStep,
		TotalSteps:  r.TotalSteps,
		OwnerID:     r.OwnerID,
		LeaseUntil:  r.LeaseUntil,
		StartedAt:   r.StartedAt,
		CompletedAt: r.CompletedAt,
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
	}

	if r.Result != nil {
		execution.Result = &domain.TurnResult{
			CharacterID: r.Result.CharacterID,
			Age:         r.Result.Age,
			Turn:        r.Result.Turn,
			Year:        r.Result.Year,
			Month:       r.Result.Month,
			Day:         r.Result.Day,
		}
	}

	return execution
}
