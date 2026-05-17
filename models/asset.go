package models

import "gorm.io/gorm"

type Asset struct {
	gorm.Model
	UserID      uint   `gorm:"not null;index"`
	NoteID      *uint  `gorm:"index"`
	ObjectKey   string `gorm:"not null;size:512;uniqueIndex"`
	FileName    string `gorm:"not null;size:255"`
	ContentType string `gorm:"not null;size:120"`
	Size        int64  `gorm:"not null"`
	AccessToken string `gorm:"not null;size:128;uniqueIndex"`
}
