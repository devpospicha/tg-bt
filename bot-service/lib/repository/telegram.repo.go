package repository

import (
	"gorm.io/gorm"
)

type TgbotRepository struct {
	db *gorm.DB
}

func NewUserRequestRepository(db *gorm.DB) *TgbotRepository {
	return &TgbotRepository{db: db}
}
