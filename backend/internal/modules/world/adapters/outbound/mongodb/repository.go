
package mongodb

import (
	"context"

	"github.com/yasinsaee/LifeSim/backend/internal/modules/world/application"
	"github.com/yasinsaee/LifeSim/backend/internal/modules/world/domain"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	countriesCollection = "world_countries"
	regionsCollection   = "world_regions"
	citiesCollection    = "world_cities"
)

type CountryRepository struct {
	collection *mongo.Collection
}

type RegionRepository struct {
	collection *mongo.Collection
}

type CityRepository struct {
	collection *mongo.Collection
}

func NewCountryRepository(db *mongo.Database) *CountryRepository {
	return &CountryRepository{
		collection: db.Collection(countriesCollection),
	}
}

func NewRegionRepository(db *mongo.Database) *RegionRepository {
	return &RegionRepository{
		collection: db.Collection(regionsCollection),
	}
}

func NewCityRepository(db *mongo.Database) *CityRepository {
	return &CityRepository{
		collection: db.Collection(citiesCollection),
	}
}

// Country

func (r *CountryRepository) Create(
	ctx context.Context,
	country *domain.Country,
) error {
	_, err := r.collection.InsertOne(ctx, countryToRecord(country))
	return err
}

func (r *CountryRepository) GetByID(
	ctx context.Context,
	id string,
) (*domain.Country, error) {
	var record CountryRecord

	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&record)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return record.toDomain(), nil
}

func (r *CountryRepository) GetByCode(
	ctx context.Context,
	code string,
) (*domain.Country, error) {
	var record CountryRecord

	err := r.collection.FindOne(
		ctx,
		bson.M{"iso2": code},
	).Decode(&record)

	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return record.toDomain(), nil
}

func (r *CountryRepository) List(
	ctx context.Context,
	filter application.CountryFilter,
) ([]*domain.Country, error) {
	query := bson.M{}

	if filter.Continent != "" {
		query["continent"] = filter.Continent
	}

	opts := options.Find().
		SetSkip(filter.Offset).
		SetLimit(filter.Limit)

	cursor, err := r.collection.Find(ctx, query, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var records []CountryRecord

	if err := cursor.All(ctx, &records); err != nil {
		return nil, err
	}

	result := make([]*domain.Country, 0, len(records))

	for _, record := range records {
		result = append(result, record.toDomain())
	}

	return result, nil
}

// Region

func (r *RegionRepository) Create(
	ctx context.Context,
	region *domain.Region,
) error {
	_, err := r.collection.InsertOne(ctx, regionToRecord(region))
	return err
}

func (r *RegionRepository) GetByID(
	ctx context.Context,
	id string,
) (*domain.Region, error) {
	var record RegionRecord

	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&record)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return record.toDomain(), nil
}

func (r *RegionRepository) ListByCountry(
	ctx context.Context,
	countryID string,
) ([]*domain.Region, error) {
	cursor, err := r.collection.Find(
		ctx,
		bson.M{"country_id": countryID},
	)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var records []RegionRecord

	if err := cursor.All(ctx, &records); err != nil {
		return nil, err
	}

	result := make([]*domain.Region, 0, len(records))

	for _, record := range records {
		result = append(result, record.toDomain())
	}

	return result, nil
}

// City

func (r *CityRepository) Create(
	ctx context.Context,
	city *domain.City,
) error {
	_, err := r.collection.InsertOne(ctx, cityToRecord(city))
	return err
}

func (r *CityRepository) GetByID(
	ctx context.Context,
	id string,
) (*domain.City, error) {
	var record CityRecord

	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&record)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return record.toDomain(), nil
}

func (r *CityRepository) ListByRegion(
	ctx context.Context,
	regionID string,
) ([]*domain.City, error) {
	return r.list(ctx, bson.M{"region_id": regionID})
}

func (r *CityRepository) ListByCountry(
	ctx context.Context,
	countryID string,
) ([]*domain.City, error) {
	return r.list(ctx, bson.M{"country_id": countryID})
}

func (r *CityRepository) list(
	ctx context.Context,
	filter bson.M,
) ([]*domain.City, error) {
	cursor, err := r.collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var records []CityRecord

	if err := cursor.All(ctx, &records); err != nil {
		return nil, err
	}

	result := make([]*domain.City, 0, len(records))

	for _, record := range records {
		result = append(result, record.toDomain())
	}

	return result, nil
}
