package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Subscription struct {
	ID                 uuid.UUID      `json:"id" gorm:"type:char(36);primaryKey"`
	SubscriptionNumber string         `json:"subscription_number"`
	PaymentPeriod      int            `json:"payment_period"`
	ClientID           uuid.UUID      `json:"client_id"`
	UserID             uuid.UUID      `json:"user_id"`
	PlanID             uuid.UUID      `json:"plan_id"`
	PlanPriceID        uuid.UUID      `json:"plan_price_id"`
	DeletedAt          gorm.DeletedAt `json:"deleted_at" gorm:"index"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`

	Plan      *Plan      `gorm:"foreignKey:PlanID"`
	PlanPrice *PlanPrice `gorm:"foreignKey:PlanPriceID"`
	User      *User      `gorm:"foreignKey:UserID"`
	Client    *User      `gorm:"foreignKey:ClientID"`
}

func (r *Subscription) BeforeCreate(_ *gorm.DB) (err error) {
	r.ID = uuid.New()
	return nil
}
