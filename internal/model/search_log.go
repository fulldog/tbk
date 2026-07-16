package model

import "time"

type SearchLog struct {
	ID          uint64    `gorm:"primaryKey" json:"id"`
	UserID      *uint64   `gorm:"index" json:"user_id"`
	Query       string    `gorm:"size:512;not null" json:"query"`
	QueryType   string    `gorm:"size:16;not null" json:"query_type"`
	Platforms   string    `gorm:"size:255;not null" json:"platforms"`
	ResultCount int       `gorm:"not null;default:0" json:"result_count"`
	RawRequest  string    `gorm:"type:json" json:"raw_request"`
	RawResponse string    `gorm:"type:json" json:"raw_response"`
	LatencyMs   int64     `gorm:"not null;default:0" json:"latency_ms"`
	CreatedAt   time.Time `json:"created_at"`
}
