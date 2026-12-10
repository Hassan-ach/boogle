package store

import "github.com/Hassan-ach/boogle/services/engine/internal/util"

type StoreConfig struct {
	DB             PsqlConfig
	PageSize       int
	CandidateLimit int
}

func NewStoreConfig() StoreConfig {
	pageSize := util.GetIntWithDefault("PAGE_SIZE", 20)
	if pageSize < 1 {
		pageSize = 20
	}

	candidateLimit := util.GetIntWithDefault("RANKER_MAX_RESULTS", 100)
	if candidateLimit < pageSize {
		candidateLimit = pageSize
	}

	return StoreConfig{
		DB:             NewDatabaseConfig(),
		PageSize:       pageSize,
		CandidateLimit: candidateLimit,
	}
}
