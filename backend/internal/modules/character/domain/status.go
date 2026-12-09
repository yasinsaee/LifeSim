package domain

// Status says whether the life is still going.
type Status string

const (
	StatusAlive Status = "alive"
	StatusDead  Status = "dead"
)

// Stage is the life stage derived from age. Other modules use it to decide
// what a character may do (school, work, retirement...).
type Stage string

const (
	StageBaby   Stage = "baby"   // 0-2
	StageChild  Stage = "child"  // 3-12
	StageTeen   Stage = "teen"   // 13-17
	StageAdult  Stage = "adult"  // 18-64
	StageSenior Stage = "senior" // 65+
)

func StageOf(age int) Stage {
	switch {
	case age < 3:
		return StageBaby
	case age < 13:
		return StageChild
	case age < 18:
		return StageTeen
	case age < 65:
		return StageAdult
	default:
		return StageSenior
	}
}
