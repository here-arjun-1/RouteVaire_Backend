package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Name            string
	Email           string `gorm:"uniqueIndex;not null"`
	PasswordHash    string `gorm:"not null" json:"-"`
	PasswordVersion uint   `gorm:"default:1;not null" json:"-"`
	IsVerified      bool   `gorm:"default:false"`
}
