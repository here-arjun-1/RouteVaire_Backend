package models

import "gorm.io/gorm"

type Application struct {
	gorm.Model
	AppID          string `gorm:"size:32;uniqueIndex;not null"`
	OrganizationID uint   `gorm:"not null;index;uniqueIndex:idx_org_app_name_env"`
	CreatedBy      uint   `gorm:"not null;index"`
	Name           string `gorm:"size:100;not null;uniqueIndex:idx_org_app_name_env"`
	Description    string `gorm:"size:500"`
	Environment    string `gorm:"size:20;not null;uniqueIndex:idx_org_app_name_env"`
	URL            string `gorm:"size:255"`
}
