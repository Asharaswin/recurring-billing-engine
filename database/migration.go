package database

import (
	"fmt"
	"subscription-manage/config"
	helper "subscription-manage/helpers"
	"subscription-manage/models"
)

func MigrateDatabase() {
	fmt.Println("running migration...")
	err := config.CreateDBConnection().AutoMigrate(
		&models.Permission{},
		&models.Role{},
		&models.User{},
		&models.Plan{},
		&models.PlanPrice{},
		&models.Subscription{},
		&models.SubscriptionCycle{},
		&models.Invoice{},
		&models.InvoiceItem{},
	)
	if err != nil {
		helper.Exception(err)
		panic(err)
	}
}
