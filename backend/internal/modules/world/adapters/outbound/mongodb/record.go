
package mongodb

import "github.com/yasinsaee/LifeSim/backend/internal/modules/world/domain"

type CountryRecord struct {
	ID                string            `bson:"_id"`
	Name              string            `bson:"name"`
	ISO2              string            `bson:"iso2"`
	ISO3              string            `bson:"iso3"`
	Continent         string            `bson:"continent"`
	Currency          domain.Currency   `bson:"currency"`
	OfficialLanguages []domain.Language `bson:"official_languages"`
	TimeZone          string            `bson:"time_zone"`
}

type RegionRecord struct {
	ID        string `bson:"_id"`
	CountryID string `bson:"country_id"`
	ParentID  string `bson:"parent_id,omitempty"`
	Name      string `bson:"name"`
	Code      string `bson:"code,omitempty"`
	Type      string `bson:"type"`
}

type CityRecord struct {
	ID          string              `bson:"_id"`
	CountryID   string              `bson:"country_id"`
	RegionID    string              `bson:"region_id,omitempty"`
	Name        string              `bson:"name"`
	Coordinates domain.Coordinates  `bson:"coordinates"`
	Population  domain.Population   `bson:"population"`
	TimeZone    string              `bson:"time_zone"`
	IsCapital   bool                `bson:"is_capital"`
}

func countryToRecord(c *domain.Country) CountryRecord {
	return CountryRecord{
		ID:                c.ID,
		Name:              c.Name,
		ISO2:              c.ISO2,
		ISO3:              c.ISO3,
		Continent:         string(c.Continent),
		Currency:          c.Currency,
		OfficialLanguages: c.OfficialLanguages,
		TimeZone:          c.TimeZone,
	}
}

func (r CountryRecord) toDomain() *domain.Country {
	return &domain.Country{
		ID:                r.ID,
		Name:              r.Name,
		ISO2:              r.ISO2,
		ISO3:              r.ISO3,
		Continent:         domain.Continent(r.Continent),
		Currency:          r.Currency,
		OfficialLanguages: r.OfficialLanguages,
		TimeZone:          r.TimeZone,
	}
}

func regionToRecord(r *domain.Region) RegionRecord {
	return RegionRecord{
		ID:        r.ID,
		CountryID: r.CountryID,
		ParentID:  r.ParentID,
		Name:      r.Name,
		Code:      r.Code,
		Type:      string(r.Type),
	}
}

func (r RegionRecord) toDomain() *domain.Region {
	return &domain.Region{
		ID:        r.ID,
		CountryID: r.CountryID,
		ParentID:  r.ParentID,
		Name:      r.Name,
		Code:      r.Code,
		Type:      domain.RegionType(r.Type),
	}
}

func cityToRecord(c *domain.City) CityRecord {
	return CityRecord{
		ID:          c.ID,
		CountryID:   c.CountryID,
		RegionID:    c.RegionID,
		Name:        c.Name,
		Coordinates: c.Coordinates,
		Population:  c.Population,
		TimeZone:    c.TimeZone,
		IsCapital:   c.IsCapital,
	}
}

func (r CityRecord) toDomain() *domain.City {
	return &domain.City{
		ID:          r.ID,
		CountryID:   r.CountryID,
		RegionID:    r.RegionID,
		Name:        r.Name,
		Coordinates: r.Coordinates,
		Population:  r.Population,
		TimeZone:    r.TimeZone,
		IsCapital:   r.IsCapital,
	}
}
