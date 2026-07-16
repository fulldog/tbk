package platform

import (
	"context"
	"fmt"
	"hash/fnv"
	"math"
	"time"
)

type MockAdapter struct {
	name string
}

func NewMockAdapter(name string) *MockAdapter {
	return &MockAdapter{name: name}
}

func (a *MockAdapter) Name() string {
	return a.name
}

func (a *MockAdapter) Search(ctx context.Context, req SearchRequest) ([]Product, error) {
	limit := req.Limit
	if limit <= 0 || limit > 20 {
		limit = 10
	}
	products := make([]Product, 0, limit)
	for i := 1; i <= limit; i++ {
		price := seededFloat(a.name, req.Query, i, 39, 499)
		coupon := seededFloat(req.Query, a.name, i, 0, 80)
		rate := seededFloat(a.name, req.Query, i, 0.03, 0.28)
		commissionBase := math.Max(price-coupon, 0)
		commission := round2(commissionBase * rate)
		itemID := fmt.Sprintf("%s-%08d", a.name, int(seededFloat(req.Query, a.name, i, 10000000, 99999999)))
		products = append(products, Product{
			Platform:            a.name,
			ItemID:              itemID,
			Title:               fmt.Sprintf("%s %s 精选商品 %d", platformLabel(a.name), req.Query, i),
			ShopName:            fmt.Sprintf("%s官方精选店", platformLabel(a.name)),
			ImageURL:            "https://example.com/product.png",
			Price:               round2(price),
			CouponAmount:        round2(coupon),
			CommissionRate:      round4(rate),
			EstimatedCommission: commission,
			PromotionURL:        fmt.Sprintf("https://promo.example.com/%s/%s", a.name, itemID),
			CouponURL:           fmt.Sprintf("https://coupon.example.com/%s/%s", a.name, itemID),
			RawPayload:          fmt.Sprintf(`{"mock":true,"platform":"%s","query_type":"%s"}`, a.name, req.QueryType),
			UpdatedAt:           time.Now(),
		})
	}
	return products, nil
}

func seededFloat(parts ...interface{}) float64 {
	if len(parts) < 3 {
		return 0
	}
	min, _ := parts[len(parts)-2].(float64)
	max, _ := parts[len(parts)-1].(float64)
	if min == 0 && max == 0 {
		if v, ok := parts[len(parts)-2].(int); ok {
			min = float64(v)
		}
		if v, ok := parts[len(parts)-1].(int); ok {
			max = float64(v)
		}
	}
	h := fnv.New32a()
	for _, part := range parts[:len(parts)-2] {
		_, _ = h.Write([]byte(fmt.Sprint(part)))
	}
	ratio := float64(h.Sum32()%10000) / 10000
	return min + (max-min)*ratio
}

func platformLabel(name string) string {
	switch name {
	case "taobao":
		return "淘宝"
	case "tmall":
		return "天猫"
	case "jd":
		return "京东"
	case "pdd":
		return "拼多多"
	default:
		return name
	}
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func round4(v float64) float64 {
	return math.Round(v*10000) / 10000
}
