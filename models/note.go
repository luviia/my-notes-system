package models

import "gorm.io/gorm"

type Note struct {
	gorm.Model
	Title    string `gorm:"not null"`
	Content  string `gorm:"type:text"`
	UserID   uint   `gorm:"not null;index"`
	FolderID *uint  `gorm:"index"`
}
