package model

import "time"

type UserRole string

const (
	UserRoleMember UserRole = "member"
	UserRoleAdmin  UserRole = "admin"
)

type UserStatus string

const (
	UserStatusActive  UserStatus = "active"
	UserStatusBlocked UserStatus = "blocked"
)

type User struct {
	ID                uint64     `gorm:"primaryKey" json:"id"`
	Mobile            string     `gorm:"size:32;uniqueIndex;not null" json:"mobile"`
	Nickname          string     `gorm:"size:64" json:"nickname"`
	PasswordHash      string     `gorm:"size:255;not null" json:"-"`
	Role              UserRole   `gorm:"type:varchar(16);not null;default:member" json:"role"`
	Status            UserStatus `gorm:"type:varchar(16);not null;default:active" json:"status"`
	TotalCommission   float64    `gorm:"type:decimal(12,2);not null;default:0" json:"total_commission"`
	FrozenCommission  float64    `gorm:"type:decimal(12,2);not null;default:0" json:"frozen_commission"`
	SettledCommission float64    `gorm:"type:decimal(12,2);not null;default:0" json:"settled_commission"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}
