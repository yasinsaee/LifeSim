package application

type CountryFilter struct {
	Continent string
	Limit     int64
	Offset    int64
}

type CreateCountryInput struct {
	ID                string
	Name              string
	ISO2              string
	ISO3              string
	Continent         string
	Currency          CurrencyInput
	OfficialLanguages []LanguageInput
	TimeZone          string
}

type CurrencyInput struct {
	Code   string
	Name   string
	Symbol string
}

type LanguageInput struct {
	Code string
	Name string
}

type CreateRegionInput struct {
	ID        string
	CountryID string
	ParentID  string
	Name      string
	Code      string
	Type      string
}

type CreateCityInput struct {
	ID         string
	CountryID  string
	RegionID   string
	Name       string
	Latitude   float64
	Longitude  float64
	Population uint64
	TimeZone   string
	IsCapital  bool
}
