package playerchoiceadapter

import (
	"context"

	eventapp "github.com/yasinsaee/LifeSim/backend/internal/modules/event/application"
	eventdomain "github.com/yasinsaee/LifeSim/backend/internal/modules/event/domain"
	playerchoiceapp "github.com/yasinsaee/LifeSim/backend/internal/modules/playerchoice/application"
)

type EventProvider struct {
	events eventapp.UseCases
}

func NewEventProvider(events eventapp.UseCases) *EventProvider {
	return &EventProvider{events: events}
}

func (p *EventProvider) GetByID(ctx context.Context, id string) (*eventdomain.Event, error) {
	return p.events.GetByID(ctx, id)
}

var _ playerchoiceapp.EventProvider = (*EventProvider)(nil)
