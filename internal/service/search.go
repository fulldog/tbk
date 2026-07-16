package service

import (
	"context"
	"encoding/json"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"tbk/internal/model"
	"tbk/internal/platform"
	"tbk/internal/repository"

	"go.uber.org/zap"
)

type SearchService struct {
	adapters []platform.Adapter
	logs     *repository.SearchLogRepository
	log      *zap.Logger
}

type SearchInput struct {
	Query string `json:"query" binding:"required"`
	Limit int    `json:"limit"`
}

type SearchResult struct {
	Query     string             `json:"query"`
	QueryType platform.QueryType `json:"query_type"`
	Platforms []string           `json:"platforms"`
	Total     int                `json:"total"`
	Products  []platform.Product `json:"products"`
	LatencyMS int64              `json:"latency_ms"`
	Errors    map[string]string  `json:"errors,omitempty"`
}

func NewSearchService(adapters []platform.Adapter, logs *repository.SearchLogRepository, log *zap.Logger) *SearchService {
	return &SearchService{adapters: adapters, logs: logs, log: log}
}

func (s *SearchService) Search(ctx context.Context, input SearchInput, userID *uint64) (*SearchResult, error) {
	start := time.Now()
	query := strings.TrimSpace(input.Query)
	queryType := DetectQueryType(query)
	req := platform.SearchRequest{Query: query, QueryType: queryType, Limit: input.Limit}

	type adapterResult struct {
		name     string
		products []platform.Product
		err      error
	}
	ch := make(chan adapterResult, len(s.adapters))
	var wg sync.WaitGroup
	for _, adapter := range s.adapters {
		wg.Add(1)
		go func(adapter platform.Adapter) {
			defer wg.Done()
			products, err := adapter.Search(ctx, req)
			ch <- adapterResult{name: adapter.Name(), products: products, err: err}
		}(adapter)
	}
	wg.Wait()
	close(ch)

	var products []platform.Product
	platforms := make([]string, 0, len(s.adapters))
	errorsByPlatform := map[string]string{}
	for result := range ch {
		platforms = append(platforms, result.name)
		if result.err != nil {
			errorsByPlatform[result.name] = result.err.Error()
			s.log.Warn("platform search failed", zap.String("platform", result.name), zap.Error(result.err))
			continue
		}
		products = append(products, result.products...)
	}

	sort.SliceStable(products, func(i, j int) bool {
		return products[i].EstimatedCommission > products[j].EstimatedCommission
	})

	latency := time.Since(start)
	result := &SearchResult{
		Query:     query,
		QueryType: queryType,
		Platforms: platforms,
		Total:     len(products),
		Products:  products,
		LatencyMS: latency.Milliseconds(),
	}
	if len(errorsByPlatform) > 0 {
		result.Errors = errorsByPlatform
	}
	s.persistSearchLog(ctx, userID, req, result, latency)
	return result, nil
}

func DetectQueryType(query string) platform.QueryType {
	if _, err := url.ParseRequestURI(query); err == nil && strings.Contains(query, "://") {
		return platform.QueryTypeLink
	}
	if strings.Contains(query, "http://") || strings.Contains(query, "https://") {
		return platform.QueryTypeLink
	}
	return platform.QueryTypeKeyword
}

func (s *SearchService) persistSearchLog(ctx context.Context, userID *uint64, req platform.SearchRequest, result *SearchResult, latency time.Duration) {
	if s.logs == nil {
		return
	}
	rawReq, _ := json.Marshal(req)
	rawResp, _ := json.Marshal(result)
	if err := s.logs.Create(ctx, &model.SearchLog{
		UserID:      userID,
		Query:       req.Query,
		QueryType:   string(req.QueryType),
		Platforms:   strings.Join(result.Platforms, ","),
		ResultCount: result.Total,
		RawRequest:  string(rawReq),
		RawResponse: string(rawResp),
		LatencyMs:   latency.Milliseconds(),
	}); err != nil {
		s.log.Warn("persist search log failed", zap.Error(err))
	}
}
