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

type LifeStateRecord struct {
	ID          string `bson:"id"`
	CharacterID string `bson:"character_id"`
	Age         uint16 `bson:"age"`
	Turn        uint64 `bson:"turn"`
	Year        int    `bson:"year"`
	Month       int    `bson:"month"`
	Day         int    `bson:"day"`
}

type PendingEventRecord struct {
	EventID string `bson:"event_id"`
	Turn    uint64 `bson:"turn"`
}

type ExecutionStateRecord struct {
	Life         *LifeStateRecord    `bson:"life,omitempty"`
	PendingEvent *PendingEventRecord `bson:"pending_event,omitempty"`
}

type ExecutionRecord struct {
	ID          string                 `bson:"_id"`
	CharacterID string                 `bson:"character_id"`
	TargetTurn  uint64                 `bson:"target_turn"`
	Status      domain.ExecutionStatus `bson:"status"`
	CurrentStep int                    `bson:"current_step"`
	TotalSteps  int                    `bson:"total_steps"`

	OwnerID    string     `bson:"owner_id,omitempty"`
	LeaseUntil *time.Time `bson:"lease_until,omitempty"`

	State       *ExecutionStateRecord `bson:"state,omitempty"`
	Result      *TurnResultRecord     `bson:"result,omitempty"`
	StartedAt   time.Time             `bson:"started_at"`
	CompletedAt *time.Time            `bson:"completed_at,omitempty"`
	CreatedAt   time.Time             `bson:"created_at"`
	UpdatedAt   time.Time             `bson:"updated_at"`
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

	if e.State != nil {
		record.State = &ExecutionStateRecord{}

		if e.State.Life != nil {
			record.State.Life = &LifeStateRecord{
				ID:          e.State.Life.ID,
				CharacterID: e.State.Life.CharacterID,
				Age:         e.State.Life.Age,
				Turn:        e.State.Life.Turn,
				Year:        e.State.Life.Year,
				Month:       e.State.Life.Month,
				Day:         e.State.Life.Day,
			}
		}

		if e.State.PendingEvent != nil {
			record.State.PendingEvent = &PendingEventRecord{
				EventID: e.State.PendingEvent.EventID,
				Turn:    e.State.PendingEvent.Turn,
			}
		}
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

	if r.State != nil {
		execution.State = &domain.ExecutionState{}

		if r.State.Life != nil {
			execution.State.Life = &domain.LifeState{
				ID:          r.State.Life.ID,
				CharacterID: r.State.Life.CharacterID,
				Age:         r.State.Life.Age,
				Turn:        r.State.Life.Turn,
				Year:        r.State.Life.Year,
				Month:       r.State.Life.Month,
				Day:         r.State.Life.Day,
			}
		}

		if r.State.PendingEvent != nil {
			execution.State.PendingEvent = &domain.PendingEvent{
				EventID: r.State.PendingEvent.EventID,
				Turn:    r.State.PendingEvent.Turn,
			}
		}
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
