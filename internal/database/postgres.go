package database

import (
	"RouteVaire/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(dsn string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.User{},
		&models.RefreshToken{},
		&models.Organization{},
		&models.Membership{},
		&models.OrgInvite{},
		&models.JoinRequest{},
		&models.Application{},
		&models.APIKey{},
		&models.WebhookEndpoint{},
		&models.Event{},
		&models.Subscription{},
		&models.Delivery{},
		&models.DeliveryAttempt{},
		&models.DeadLetter{},
	)
}
