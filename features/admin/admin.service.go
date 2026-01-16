package admin

import (
	"subscription-manage/config"

	"gorm.io/gorm"
)

type AdminService struct {
	Con *gorm.DB
}

func NewAdminService() Service {
	return &AdminService{
		Con: config.CreateDBConnection(),
	}
}
