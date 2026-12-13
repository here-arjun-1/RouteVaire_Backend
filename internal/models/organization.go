package models

import "gorm.io/gorm"

type Organization struct {
	gorm.Model
	Name        string `gorm:"not null"`
	Slug        string `gorm:"uniqueIndex;not null"`
	Description string
	Website     string
	OwnerID     uint `gorm:"not null;index"`
}
