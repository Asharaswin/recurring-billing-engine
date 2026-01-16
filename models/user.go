package models

import (
	"time"

	"github.com/google/uuid"
	"gopkg.in/guregu/null.v3"
	"gorm.io/gorm"
)

type User struct {
	ID           uuid.UUID      `json:"id" gorm:"type:char(36);primaryKey"`
	UpdatedAt    time.Time      `json:"updated_at"`
	Name         string         `json:"name"`
	Email        string         `json:"email"`
	Password     string         `gorm:"type:varchar(255)" json:"-"`
	RoleID       uuid.UUID      `json:"role_id"`
	RefreshToken *string        `json:"refresh_token"`
	DeletedAt    gorm.DeletedAt `json:"deleted_at" gorm:"index"`
	VerifiedAt   null.Time      `json:"verified_at"`
	CreatedAt    time.Time      `json:"created_at"`

	Role *Role `gorm:"foreignKey:RoleID"`
}

func (r *User) BeforeCreate(_ *gorm.DB) (err error) {
	r.ID = uuid.New()
	return nil
}
