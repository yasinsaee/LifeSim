
package application

import (
	"context"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/world/domain"
)

type CountryRepository interface {
	Create(ctx context.Context, country *domain.Country) error
	GetByID(ctx context.Context, id string) (*domain.Country, error)
	GetByCode(ctx context.Context, code string) (*domain.Country, error)
	List(ctx context.Context, filter CountryFilter) ([]*domain.Country, error)
}

type RegionRepository interface {
	Create(ctx context.Context, region *domain.Region) error
	GetByID(ctx context.Context, id string) (*domain.Region, error)
	ListByCountry(ctx context.Context, countryID string) ([]*domain.Region, error)
}

type CityRepository interface {
	Create(ctx context.Context, city *domain.City) error
	GetByID(ctx context.Context, id string) (*domain.City, error)
	ListByRegion(ctx context.Context, regionID string) ([]*domain.City, error)
	ListByCountry(ctx context.Context, countryID string) ([]*domain.City, error)
}
