package platform

import (
	"context"
	"time"
)

type QueryType string

const (
	QueryTypeKeyword QueryType = "keyword"
	QueryTypeLink    QueryType = "link"
)

type SearchRequest struct {
	Query     string    `json:"query"`
	QueryType QueryType `json:"query_type"`
	Limit     int       `json:"limit"`
}

type Product struct {
	Platform            string    `json:"platform"`
	ItemID              string    `json:"item_id"`
	Title               string    `json:"title"`
	ShopName            string    `json:"shop_name"`
	ImageURL            string    `json:"image_url"`
	Price               float64   `json:"price"`
	CouponAmount        float64   `json:"coupon_amount"`
	CommissionRate      float64   `json:"commission_rate"`
	EstimatedCommission float64   `json:"estimated_commission"`
	PromotionURL        string    `json:"promotion_url"`
	CouponURL           string    `json:"coupon_url"`
	RawPayload          string    `json:"raw_payload,omitempty"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type Adapter interface {
	Name() string
	Search(ctx context.Context, req SearchRequest) ([]Product, error)
}
