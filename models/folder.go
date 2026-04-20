package models

import "gorm.io/gorm"

type Folder struct {
	gorm.Model
	Name     string `gorm:"not null"`
	UserID   uint   `gorm:"not null;index"`
	ParentID *uint  `gorm:"index"`
}
