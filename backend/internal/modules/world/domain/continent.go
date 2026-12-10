package domain

type Continent string

const (
	ContinentAsia         Continent = "asia"
	ContinentEurope       Continent = "europe"
	ContinentAfrica       Continent = "africa"
	ContinentNorthAmerica Continent = "north_america"
	ContinentSouthAmerica Continent = "south_america"
	ContinentOceania      Continent = "oceania"
	ContinentAntarctica   Continent = "antarctica"
)

func (c Continent) IsValid() bool {
	switch c {
	case ContinentAsia,
		ContinentEurope,
		ContinentAfrica,
		ContinentNorthAmerica,
		ContinentSouthAmerica,
		ContinentOceania,
		ContinentAntarctica:
		return true
	default:
		return false
	}
}
