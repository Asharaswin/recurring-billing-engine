package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Invoice struct {
	ID            uuid.UUID      `json:"id" gorm:"type:char(36);primaryKey"`
	InvoiceNumber string         `json:"invoice_number"`
	Status        string         `json:"status"`
	Amount        string         `json:"amount"`
	DueDate       time.Time      `json:"due_date"`
	PaidAt        *time.Time     `json:"paid_at"`
	ClientID      uuid.UUID      `json:"client_id"`
	DeletedAt     gorm.DeletedAt `json:"deleted_at" gorm:"index"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`

	Client *User `gorm:"foreignKey:ClientID"`
}

func (r *Invoice) BeforeCreate(_ *gorm.DB) (err error) {
	r.ID = uuid.New()
	return nil
}
