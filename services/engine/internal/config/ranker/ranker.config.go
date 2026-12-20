package ranker

import "github.com/Hassan-ach/boogle/services/engine/internal/util"

type RankingConfig struct {
	WeightTF float64
}

func NewRankingConfig() RankingConfig {
	return RankingConfig{WeightTF: util.GetFloatWithDefault("RANKER_WEIGHT_TF", 0.5)}
}
