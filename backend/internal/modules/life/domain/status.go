package domain

type Status string

const (
	StatusAlive Status = "alive"
	StatusDead  Status = "dead"
)

func NewStatus(value string) (Status, error) {
	status := Status(value)

	switch status {
	case StatusAlive, StatusDead:
		return status, nil
	default:
		return "", ErrInvalidStatus
	}
}
