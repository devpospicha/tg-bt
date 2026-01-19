package main

import (
	"bot-service/config"
	"bot-service/lib/models"

	"gorm.io/gorm"
)

type Services struct {
	//	Sale   *services.SaleService

}

func InitServices(db *gorm.DB, cfg config.Config) *Services {
	//	models.MigrateDB(db)
	models.MigrateBotTable(db)

	return &Services{

		//		Sale:   services.NewSaleService(repository.NewSaleRepository(db), repository.NewSaleDetailRepository(db), repository.NewTableRepository(db)),

	}
}
