package model

import (
	"time"
)

type AuditableEntity struct {
	CreatedBy string    `gorm:"size:150;not null"`
	CreatedAt time.Time `gorm:"not null"`
	UpdatedBy string    `gorm:"size:150";null`
	UpdatedAt time.Time `gorm:"null"`
}
