package handlers

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Hassan-ach/boogle/services/engine/internal/service"
	"github.com/Hassan-ach/boogle/services/engine/internal/store"

	"github.com/Hassan-ach/boogle/services/engine/view/page/result"

	"github.com/labstack/echo/v5"
)

const (
	maxQueryRunes  = 200
	maxQueryTokens = 10
)

type SearchingHandler struct {
	Ranker  service.Ranker
	Speller service.Speller
	Store   store.Store
}

func NewSearchHandler(store store.Store, ranker service.Ranker, speller service.Speller) *SearchingHandler {
	return &SearchingHandler{Ranker: ranker, Speller: speller, Store: store}
}

func (h SearchingHandler) Handle(c *echo.Context) error {
	tokens := queryTokens(c.QueryParam("query"))
	filter := c.QueryParam("tab")
	if filter == "" {
		filter = "all"
	}

	switch filter {
	case "images":
		return handleImagesTab(c)
	case "graph":
		return handleGraphTab(c)
	}

	return h.handleAllTab(c, tokens)
}

func (h SearchingHandler) handleAllTab(c *echo.Context, tokens []string) error {
	ctx := c.Request().Context()

	currentPage := getPageNum(c)

	sugs := tokens
	if len(tokens) > 0 {
		sugs = h.Speller.GetSuggestions(strings.Join(tokens, " "))
	}

	totalResults, err := h.Store.GetTotalResults(ctx, sugs)
	if err != nil {
		return err
	}

	data, err := h.Store.GetData(ctx, sugs)
	if err != nil {
		return err
	}

	ranked, err := h.Ranker.Rank(data)
	if err != nil {
		return err
	}

	pageSize := h.Store.PageSize()
	if pageSize < 1 {
		pageSize = 20
	}

	reachable := len(ranked)
	if totalResults < reachable {
		reachable = totalResults
	}
	totalPages := (reachable + pageSize - 1) / pageSize
	if totalPages < 1 {
		totalPages = 1
	}
	currentPage = clampPage(currentPage, totalPages)

	start := (currentPage - 1) * pageSize
	if start > len(ranked) {
		start = len(ranked)
	}
	end := start + pageSize
	if end > len(ranked) {
		end = len(ranked)
	}

	isHtmx := c.Request().Header.Get("HX-Request") == "true"

	return render(c, result.ShowAll(ranked[start:end], reachable, totalPages, currentPage, isHtmx))
}

func handleImagesTab(c *echo.Context) error {
	isHtmx := c.Request().Header.Get("HX-Request") == "true"
	return render(c, result.ShowImages(nil, isHtmx))
}

func handleGraphTab(c *echo.Context) error {
	isHtmx := c.Request().Header.Get("HX-Request") == "true"
	return render(c, result.ShowGraph(nil, isHtmx))
}

func queryTokens(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}

	if utf8.RuneCountInString(raw) > maxQueryRunes {
		runes := []rune(raw)
		raw = string(runes[:maxQueryRunes])
	}

	tokens := strings.Fields(strings.ToLower(raw))
	if len(tokens) > maxQueryTokens {
		tokens = tokens[:maxQueryTokens]
	}
	return tokens
}

func getPageNum(c *echo.Context) int {
	if v, err := strconv.Atoi(c.QueryParam("page")); err == nil && v > 0 {
		return v
	}
	return 1
}

func clampPage(page, totalPages int) int {
	if page < 1 {
		return 1
	}
	if page > totalPages {
		return totalPages
	}
	return page
}
