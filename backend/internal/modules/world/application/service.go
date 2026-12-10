package application

import (
	"context"
	"errors"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/world/domain"
)

var (
	ErrCountryNotFound = errors.New("country not found")
	ErrRegionNotFound  = errors.New("region not found")
	ErrCityNotFound    = errors.New("city not found")
)

type Service struct {
	countries CountryRepository
	regions   RegionRepository
	cities    CityRepository
}

func NewService(
	countries CountryRepository,
	regions RegionRepository,
	cities CityRepository,
) *Service {
	return &Service{
		countries: countries,
		regions:   regions,
		cities:    cities,
	}
}

func (s *Service) CreateCountry(
	ctx context.Context,
	input CreateCountryInput,
) (*domain.Country, error) {
	currency, err := domain.NewCurrency(
		input.Currency.Code,
		input.Currency.Name,
		input.Currency.Symbol,
	)
	if err != nil {
		return nil, err
	}

	languages := make([]domain.Language, 0, len(input.OfficialLanguages))
	if len(input.OfficialLanguages) > 0 {
		for _, item := range input.OfficialLanguages {
			language, err := domain.NewLanguage(item.Code, item.Name)
			if err != nil {
				return nil, err
			}

			languages = append(languages, language)
		}
	}

	country, err := domain.NewCountry(
		input.ID,
		input.Name,
		input.ISO2,
		input.ISO3,
		domain.Continent(input.Continent),
		currency,
		languages,
		input.TimeZone,
	)
	if err != nil {
		return nil, err
	}

	if _, err := s.countries.GetByCode(ctx, country.ISO2); err == nil {
		return nil, domain.ErrInvalidCode
	}

	if err := s.countries.Create(ctx, country); err != nil {
		return nil, err
	}

	return country, nil
}

func (s *Service) GetCountry(
	ctx context.Context,
	id string,
) (*domain.Country, error) {
	country, err := s.countries.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if country == nil {
		return nil, ErrCountryNotFound
	}

	return country, nil
}

func (s *Service) CreateRegion(
	ctx context.Context,
	input CreateRegionInput,
) (*domain.Region, error) {
	country, err := s.countries.GetByID(ctx, input.CountryID)
	if err != nil {
		return nil, err
	}
	if country == nil {
		return nil, ErrCountryNotFound
	}

	if input.ParentID != "" {
		parent, err := s.regions.GetByID(ctx, input.ParentID)
		if err != nil {
			return nil, err
		}
		if parent == nil || parent.CountryID != input.CountryID {
			return nil, ErrRegionNotFound
		}
	}

	region, err := domain.NewRegion(
		input.ID,
		input.CountryID,
		input.ParentID,
		input.Name,
		input.Code,
		domain.RegionType(input.Type),
	)
	if err != nil {
		return nil, err
	}

	if err := s.regions.Create(ctx, region); err != nil {
		return nil, err
	}

	return region, nil
}

func (s *Service) CreateCity(
	ctx context.Context,
	input CreateCityInput,
) (*domain.City, error) {
	country, err := s.countries.GetByID(ctx, input.CountryID)
	if err != nil {
		return nil, err
	}
	if country == nil {
		return nil, ErrCountryNotFound
	}

	if input.RegionID != "" {
		region, err := s.regions.GetByID(ctx, input.RegionID)
		if err != nil {
			return nil, err
		}
		if region == nil || region.CountryID != input.CountryID {
			return nil, ErrRegionNotFound
		}
	}

	coordinates, err := domain.NewCoordinates(
		input.Latitude,
		input.Longitude,
	)
	if err != nil {
		return nil, err
	}

	population, err := domain.NewPopulation(input.Population)
	if err != nil {
		return nil, err
	}

	city, err := domain.NewCity(
		input.ID,
		input.CountryID,
		input.RegionID,
		input.Name,
		coordinates,
		population,
		input.TimeZone,
		input.IsCapital,
	)
	if err != nil {
		return nil, err
	}

	if err := s.cities.Create(ctx, city); err != nil {
		return nil, err
	}

	return city, nil
}
