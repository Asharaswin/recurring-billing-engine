package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Plan struct {
	ID        uuid.UUID      `json:"id" gorm:"type:char(36);primaryKey"`
	Status    string         `json:"status"`
	Name      string         `json:"name"`
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

func (r *Plan) BeforeCreate(_ *gorm.DB) (err error) {
	r.ID = uuid.New()
	return nil
}
