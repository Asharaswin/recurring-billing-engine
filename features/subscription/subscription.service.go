package subscription

import (
	"subscription-manage/config"

	"gorm.io/gorm"
)

type SubscriptionService struct {
	Con *gorm.DB
}

func NewSubscriptionService() Service {
	return &SubscriptionService{
		Con: config.CreateDBConnection(),
	}
}
