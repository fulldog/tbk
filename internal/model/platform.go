package model

import "time"

type PlatformAccount struct {
	ID        uint64    `gorm:"primaryKey" json:"id"`
	Platform  string    `gorm:"size:32;uniqueIndex;not null" json:"platform"`
	AppKey    string    `gorm:"size:255" json:"app_key"`
	AdzoneID  string    `gorm:"size:128" json:"adzone_id"`
	Endpoint  string    `gorm:"size:512" json:"endpoint"`
	Enabled   bool      `gorm:"not null;default:true" json:"enabled"`
	Mock      bool      `gorm:"not null;default:true" json:"mock"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
