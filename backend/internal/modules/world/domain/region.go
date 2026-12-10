package domain

import "strings"

type RegionType string

const (
	RegionTypeState     RegionType = "state"
	RegionTypeProvince  RegionType = "province"
	RegionTypeTerritory RegionType = "territory"
	RegionTypeCounty    RegionType = "county"
	RegionTypeDistrict  RegionType = "district"
)

func (t RegionType) IsValid() bool {
	switch t {
	case RegionTypeState,
		RegionTypeProvince,
		RegionTypeTerritory,
		RegionTypeCounty,
		RegionTypeDistrict:
		return true
	default:
		return false
	}
}

type Region struct {
	ID        string     `json:"id"`
	CountryID string     `json:"country_id"`
	ParentID  string     `json:"parent_id,omitempty"`
	Name      string     `json:"name"`
	Code      string     `json:"code,omitempty"`
	Type      RegionType `json:"type"`
}

func NewRegion(
	id string,
	countryID string,
	parentID string,
	name string,
	code string,
	regionType RegionType,
) (*Region, error) {
	r := &Region{
		ID:        strings.TrimSpace(id),
		CountryID: strings.TrimSpace(countryID),
		ParentID:  strings.TrimSpace(parentID),
		Name:      strings.TrimSpace(name),
		Code:      strings.TrimSpace(code),
		Type:      regionType,
	}

	if err := r.Validate(); err != nil {
		return nil, err
	}

	return r, nil
}

func (r *Region) Validate() error {
	if r.ID == "" {
		return ErrInvalidID
	}

	if r.CountryID == "" {
		return ErrCountryIDRequired
	}

	if r.Name == "" {
		return ErrInvalidName
	}

	if !r.Type.IsValid() {
		return ErrInvalidRegionType
	}

	if r.ParentID == r.ID && r.ParentID != "" {
		return ErrInvalidParent
	}

	return nil
}
