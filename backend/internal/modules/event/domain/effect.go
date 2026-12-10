package domain

type Effect struct {
	Health    int   `bson:"health" json:"health"`
	Happiness int   `bson:"happiness" json:"happiness"`
	Smarts    int   `bson:"smarts" json:"smarts"`
	Looks     int   `bson:"looks" json:"looks"`
	Money     int64 `bson:"money" json:"money"`
}
