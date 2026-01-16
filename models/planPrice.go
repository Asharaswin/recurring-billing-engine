package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PlanPrice struct {
	ID          uuid.UUID      `json:"id" gorm:"type:char(36);primaryKey"`
	PlanID      uuid.UUID      `json:"plan_id"`
	Interval    string         `json:"interval"`
	Price       string         `json:"price"`
	Description string         `json:"description"`
	DeletedAt   gorm.DeletedAt `json:"deleted_at" gorm:"index"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`

	Plan *Plan `gorm:"foreignKey:PlanID"`
}

func (r *PlanPrice) BeforeCreate(_ *gorm.DB) (err error) {
	r.ID = uuid.New()
	return nil
}
