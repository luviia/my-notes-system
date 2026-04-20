package config

import (
	"log"

	"github.com/luviia/my-notes-backend/models"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	dsn := "root:LZX004826y@tcp(127.0.0.1:3306)/notes_db?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("数据库连接失败：", err)
	}

	db.AutoMigrate(&models.User{}, &models.Folder{}, &models.Note{}, &models.NoteReference{})

	DB = db
}
