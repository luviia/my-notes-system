package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/luviia/my-notes-backend/config"
	"github.com/luviia/my-notes-backend/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AdminUserResponse struct {
	ID        uint   `json:"id"`
	Username  string `json:"username"`
	Role      string `json:"role"`
	CreatedAt string `json:"created_at"`
}

func GetAdminUsers(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	var users []models.User
	if err := config.DB.Order("created_at desc").Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户列表失败"})
		return
	}

	items := make([]AdminUserResponse, 0, len(users))
	for _, user := range users {
		items = append(items, AdminUserResponse{
			ID:        user.ID,
			Username:  user.Username,
			Role:      user.Role,
			CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"total":            len(items),
		"current_admin_id": userID,
		"users":            items,
	})
}

func DeleteUserByAdmin(c *gin.Context) {
	adminID, ok := currentUserID(c)
	if !ok {
		return
	}

	user, err := findUserByID(c.Param("id"))
	if err != nil {
		handleAdminUserLookupError(c, err)
		return
	}

	if user.ID == adminID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能删除当前管理员账号"})
		return
	}

	if user.Role == "admin" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能删除管理员账号"})
		return
	}

	if err := config.DB.Transaction(func(tx *gorm.DB) error {
		if err := deleteAssetsByUserID(c.Request.Context(), tx, user.ID); err != nil {
			return err
		}
		if err := tx.Unscoped().Where("user_id = ?", user.ID).Delete(&models.NoteReference{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("user_id = ?", user.ID).Delete(&models.Note{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("user_id = ?", user.ID).Delete(&models.Folder{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Delete(&user).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除用户失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "用户删除成功"})
}

func ResetUserPasswordByAdmin(c *gin.Context) {
	adminID, ok := currentUserID(c)
	if !ok {
		return
	}

	user, err := findUserByID(c.Param("id"))
	if err != nil {
		handleAdminUserLookupError(c, err)
		return
	}

	if user.ID == adminID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请使用管理员账号自行修改密码"})
		return
	}

	if user.Role == "admin" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能重置管理员账号密码"})
		return
	}

	var input struct {
		NewPassword string `json:"new_password" binding:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "新密码至少 6 位"})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "密码加密失败"})
		return
	}

	user.Password = string(hashedPassword)
	if err := config.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "重置密码失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "密码重置成功"})
}

func findUserByID(userID string) (models.User, error) {
	id, err := strconv.Atoi(userID)
	if err != nil {
		return models.User{}, errors.New("invalid_user_id")
	}

	var user models.User
	if err := config.DB.First(&user, id).Error; err != nil {
		return models.User{}, err
	}

	return user, nil
}

func handleAdminUserLookupError(c *gin.Context, err error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	if err.Error() == "invalid_user_id" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户 ID 非法"})
		return
	}

	c.JSON(http.StatusInternalServerError, gin.H{"error": "查询用户失败"})
}
