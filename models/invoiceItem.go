package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type InvoiceItem struct {
	ID                  uuid.UUID      `json:"id" gorm:"type:char(36);primaryKey"`
	Amount              string         `json:"amount"`
	InvoiceID           uuid.UUID      `json:"invoice_id"`
	SubscriptionCycleId uuid.UUID      `json:"subscription_cycle_id"`
	DeletedAt           gorm.DeletedAt `json:"deleted_at" gorm:"index"`
	CreatedAt           time.Time      `json:"created_at"`
	UpdatedAt           time.Time      `json:"updated_at"`

	Invoice           *Invoice           `gorm:"foreignKey:InvoiceID"`
	SubscriptionCycle *SubscriptionCycle `gorm:"foreignKey:SubscriptionCycleId"`
}

func (r *InvoiceItem) BeforeCreate(_ *gorm.DB) (err error) {
	r.ID = uuid.New()
	return nil
}
