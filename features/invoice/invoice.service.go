package invoice

import (
	"subscription-manage/config"

	"gorm.io/gorm"
)

type InvoiceService struct {
	Con *gorm.DB
}

func NewInvoiceService() Service {
	return &InvoiceService{
		Con: config.CreateDBConnection(),
	}
}
