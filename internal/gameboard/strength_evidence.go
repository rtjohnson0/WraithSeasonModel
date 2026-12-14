package gameboard

type TeamRating struct {
	Team            int     `json:"team"`
	Games           int     `json:"games"`
	AdjustedOffense float64 `json:"adjustedOffense"`
	AdjustedDefense float64 `json:"adjustedDefense"`
	RawOffense      float64 `json:"rawOffense"`
	RawDefense      float64 `json:"rawDefense"`
	ScheduleDefense float64 `json:"scheduleDefense"`
}
type StrengthEvidence struct {
	Available      bool       `json:"available"`
	Applied        bool       `json:"applied"`
	Through        string     `json:"through"`
	Games          int        `json:"games"`
	Home           TeamRating `json:"home"`
	Away           TeamRating `json:"away"`
	Pace           float64    `json:"pace"`
	RatingMargin   float64    `json:"ratingMargin"`
	ProposedMargin float64    `json:"proposedMargin"`
	Reason         string     `json:"reason"`
}
type MarginEvidence struct {
	Applied        bool    `json:"applied"`
	Active         bool    `json:"active"`
	Games          int     `json:"games"`
	Dates          int     `json:"dates"`
	Band           string  `json:"band"`
	PooledSigma    float64 `json:"pooledSigma"`
	CandidateSigma float64 `json:"candidateSigma"`
	Reason         string  `json:"reason"`
}
type CoverEvidence struct {
	Ready          bool    `json:"ready"`
	N              int     `json:"n"`
	Dates          int     `json:"dates"`
	BaselineLoss   float64 `json:"baselineLoss"`
	CandidateLoss  float64 `json:"candidateLoss"`
	BaselineBrier  float64 `json:"baselineBrier"`
	CandidateBrier float64 `json:"candidateBrier"`
	Through        string  `json:"through"`
	Reason         string  `json:"reason"`
}
