
package domain

type Population struct {
	Total uint64 `json:"total"`
}

func NewPopulation(total uint64) (Population, error) {
	return Population{Total: total}, nil
}
