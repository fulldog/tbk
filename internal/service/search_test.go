package service

import (
	"context"
	"testing"

	"tbk/internal/platform"

	"go.uber.org/zap"
)

func TestDetectQueryType(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want platform.QueryType
	}{
		{name: "keyword", in: "运动鞋", want: platform.QueryTypeKeyword},
		{name: "https link", in: "https://item.taobao.com/item.htm?id=1", want: platform.QueryTypeLink},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DetectQueryType(tt.in); got != tt.want {
				t.Fatalf("DetectQueryType() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestSearchSortsByCommissionDescending(t *testing.T) {
	adapters := []platform.Adapter{
		staticAdapter{name: "low", products: []platform.Product{{ItemID: "1", EstimatedCommission: 1}}},
		staticAdapter{name: "high", products: []platform.Product{{ItemID: "2", EstimatedCommission: 9}}},
		staticAdapter{name: "mid", products: []platform.Product{{ItemID: "3", EstimatedCommission: 5}}},
	}
	svc := NewSearchService(adapters, nil, zap.NewNop())
	result, err := svc.Search(context.Background(), SearchInput{Query: "手机"}, nil)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(result.Products) != 3 {
		t.Fatalf("len(products) = %d, want 3", len(result.Products))
	}
	if result.Products[0].EstimatedCommission != 9 ||
		result.Products[1].EstimatedCommission != 5 ||
		result.Products[2].EstimatedCommission != 1 {
		t.Fatalf("products not sorted by estimated commission desc: %+v", result.Products)
	}
}

type staticAdapter struct {
	name     string
	products []platform.Product
}

func (a staticAdapter) Name() string {
	return a.name
}

func (a staticAdapter) Search(ctx context.Context, req platform.SearchRequest) ([]platform.Product, error) {
	return a.products, nil
}
