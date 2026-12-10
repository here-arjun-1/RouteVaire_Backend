package database

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(dstn string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(dstn), &gorm.Config{})
}
