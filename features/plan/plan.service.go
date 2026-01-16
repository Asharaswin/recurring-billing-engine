package plan

import (
	"subscription-manage/config"

	"gorm.io/gorm"
)

type PlanService struct {
	Con *gorm.DB
}

func NewPlanService() Service {
	return &PlanService{
		Con: config.CreateDBConnection(),
	}
}
