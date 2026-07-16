package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"tbk/internal/config"

	"go.uber.org/zap"
)

type HTTPAdapter struct {
	name   string
	cfg    config.PlatformConfig
	client *http.Client
	log    *zap.Logger
}

func NewHTTPAdapter(name string, cfg config.PlatformConfig, log *zap.Logger) *HTTPAdapter {
	return &HTTPAdapter{
		name:   name,
		cfg:    cfg,
		client: &http.Client{Timeout: 10 * time.Second},
		log:    log,
	}
}

func (a *HTTPAdapter) Name() string {
	return a.name
}

func (a *HTTPAdapter) Search(ctx context.Context, req SearchRequest) ([]Product, error) {
	start := time.Now()
	values := url.Values{}
	values.Set("app_key", a.cfg.AppKey)
	values.Set("adzone_id", a.cfg.AdzoneID)
	values.Set("keyword", req.Query)
	values.Set("query_type", string(req.QueryType))
	values.Set("limit", fmt.Sprint(req.Limit))

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, a.cfg.Endpoint+"?"+values.Encode(), nil)
	if err != nil {
		return nil, err
	}

	resp, err := a.client.Do(httpReq)
	if err != nil {
		a.log.Error("platform request failed",
			zap.String("platform", a.name),
			zap.String("request", redactURL(httpReq.URL.String())),
			zap.Duration("latency", time.Since(start)),
			zap.Error(err),
		)
		return nil, err
	}
	defer resp.Body.Close()

	body, readErr := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	a.log.Info("platform request completed",
		zap.String("platform", a.name),
		zap.String("request", redactURL(httpReq.URL.String())),
		zap.Int("status", resp.StatusCode),
		zap.Duration("latency", time.Since(start)),
		zap.String("response", string(body)),
	)
	if readErr != nil {
		return nil, readErr
	}
	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("%s returned status %d", a.name, resp.StatusCode)
	}

	// Vendor response shapes differ. This accepts a normalized response first,
	// so platform-specific mappers can be added without changing service code.
	var products []Product
	if err := json.Unmarshal(body, &products); err == nil {
		for i := range products {
			products[i].Platform = a.name
			products[i].RawPayload = string(body)
		}
		return products, nil
	}
	return nil, fmt.Errorf("%s response mapper is not configured", a.name)
}

func redactURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	q := u.Query()
	for _, key := range []string{"app_secret", "access_token", "token"} {
		if q.Has(key) {
			q.Set(key, "***")
		}
	}
	u.RawQuery = q.Encode()
	return u.String()
}
