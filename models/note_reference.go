package models

import "gorm.io/gorm"

type NoteReference struct {
	gorm.Model
	UserID       uint   `gorm:"not null;index"`
	SourceNoteID uint   `gorm:"not null;index"`
	TargetNoteID *uint  `gorm:"index"`
	TargetTitle  string `gorm:"not null;size:255;index"`
}
