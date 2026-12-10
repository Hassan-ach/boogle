package messaging

type IndexerJob struct {
	PageId string `json:"page_id"`
}

func NewIndexerJobPayload(pageId string) []byte {
	return []byte(`{"page_id":"` + pageId + `"}`)
}
