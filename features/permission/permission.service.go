package permission

import (
	"subscription-manage/config"

	"gorm.io/gorm"
)

type PermissionService struct {
	Con *gorm.DB
}

func NewPermissionService() Service {
	return &PermissionService{
		Con: config.CreateDBConnection(),
	}
}
