package model

import "time"

type CommissionStatus string

const (
	CommissionStatusFrozen  CommissionStatus = "frozen"
	CommissionStatusSettled CommissionStatus = "settled"
	CommissionStatusInvalid CommissionStatus = "invalid"
)

type CommissionDetail struct {
	ID               uint64           `gorm:"primaryKey" json:"id"`
	UserID           uint64           `gorm:"not null;index" json:"user_id"`
	Platform         string           `gorm:"size:32;not null;index" json:"platform"`
	OrderNo          string           `gorm:"size:128;not null;index" json:"order_no"`
	ItemID           string           `gorm:"size:128;not null;index" json:"item_id"`
	ItemTitle        string           `gorm:"size:512;not null" json:"item_title"`
	Amount           float64          `gorm:"type:decimal(12,2);not null;default:0" json:"amount"`
	CommissionRate   float64          `gorm:"type:decimal(8,4);not null;default:0" json:"commission_rate"`
	CommissionAmount float64          `gorm:"type:decimal(12,2);not null;default:0" json:"commission_amount"`
	Status           CommissionStatus `gorm:"type:varchar(16);not null;default:frozen;index" json:"status"`
	FrozenUntil      *time.Time       `json:"frozen_until"`
	SettledAt        *time.Time       `json:"settled_at"`
	RawPayload       string           `gorm:"type:json" json:"raw_payload"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`
}
