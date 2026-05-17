package config

import (
	"log"
	"os"

	"github.com/luviia/my-notes-backend/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		dsn = "root:LZX004826y@tcp(127.0.0.1:3306)/notes_db?charset=utf8mb4&parseTime=True&loc=Local"
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("数据库连接失败：", err)
	}

	if err := db.AutoMigrate(&models.User{}, &models.Folder{}, &models.Note{}, &models.NoteReference{}, &models.Asset{}); err != nil {
		log.Fatal("数据库迁移失败：", err)
	}

	DB = db
	ensureDefaultAdmin()
}

func ensureDefaultAdmin() {
	adminUsername := os.Getenv("ADMIN_USERNAME")
	if adminUsername == "" {
		adminUsername = "admin"
	}

	adminPassword := os.Getenv("ADMIN_PASSWORD")
	if adminPassword == "" {
		adminPassword = "admin123"
	}

	var user models.User
	err := DB.Where("username = ?", adminUsername).First(&user).Error
	if err == nil {
		if user.Role != "admin" {
			user.Role = "admin"
			if saveErr := DB.Save(&user).Error; saveErr != nil {
				log.Println("更新默认管理员角色失败：", saveErr)
			}
		}
		return
	}

	if err != gorm.ErrRecordNotFound {
		log.Println("查询默认管理员失败：", err)
		return
	}

	hashedPassword, hashErr := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
	if hashErr != nil {
		log.Println("默认管理员密码加密失败：", hashErr)
		return
	}

	admin := models.User{
		Username: adminUsername,
		Password: string(hashedPassword),
		Role:     "admin",
	}

	if createErr := DB.Create(&admin).Error; createErr != nil {
		log.Println("创建默认管理员失败：", createErr)
		return
	}

	log.Printf("默认管理员已创建，账号: %s\n", adminUsername)
}
