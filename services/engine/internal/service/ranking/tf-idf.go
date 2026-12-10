package ranking

import (
	"fmt"
	"math"

	"github.com/Hassan-ach/boogle/services/engine/internal/model"
	"github.com/Hassan-ach/boogle/services/engine/internal/store"
)

func tfIdf(data *store.Data) (map[*model.Page]float64, error) {
	wordIdf := data.Idf
	pages := data.Pages
	pageMapper := data.PageMapper
	wordMapper := data.WordMapper
	query := wordMapper.GetValues()

	for _, page := range pages {
		if _, ok := pageMapper.GetIndex(page.ID); !ok {
			panic(fmt.Sprintf("page with ID %s not found in page mapper", page.ID))
		}
	}

	queryVec := queryVector(query, wordIdf, wordMapper)
	docScores := make(map[*model.Page]float64, len(pages))
	for _, page := range pages {
		score := cosineSimilarity(docVector(page, wordIdf, wordMapper, len(query)), queryVec)
		docScores[page] = score
	}

	return docScores, nil
}

func tf(query []string) map[string]int {
	tf := make(map[string]int, len(query))

	for _, word := range query {
		tf[word]++
	}
	return tf
}

func normalizeTFIDF(pages map[*model.Page]float64) {
	if len(pages) == 0 {
		return
	}

	minTFIDF, maxTFIDF := math.Inf(1), math.Inf(-1)
	for _, v := range pages {
		minTFIDF = math.Min(minTFIDF, v)
		maxTFIDF = math.Max(maxTFIDF, v)
	}

	dom := maxTFIDF - minTFIDF
	for p, v := range pages {
		if dom == 0 {
			pages[p] = 0
		} else {
			pages[p] = (v - minTFIDF) / dom
		}
	}
}
