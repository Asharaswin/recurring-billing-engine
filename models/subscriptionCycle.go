package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SubscriptionCycle struct {
	ID              uuid.UUID      `json:"id" gorm:"type:char(36);primaryKey"`
	Status          string         `json:"status"`
	Price           string         `json:"price"`
	PlanName        string         `json:"plan_name"`
	PlanID          uuid.UUID      `json:"plan_id"`
	BillingInterval string         `json:"billing_interval"`
	PeriodStart     time.Time      `json:"period_start"`
	PeriodEnd       time.Time      `json:"period_end"`
	DeletedAt       gorm.DeletedAt `json:"deleted_at" gorm:"index"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	SubscriptionID  uuid.UUID      `json:"subscription_id"`

	Subscription *Subscription `gorm:"foreignKey:SubscriptionID"`
}

func (r *SubscriptionCycle) BeforeCreate(_ *gorm.DB) (err error) {
	r.ID = uuid.New()
	return nil
}
