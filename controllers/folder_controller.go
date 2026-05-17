package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/luviia/my-notes-backend/config"
	"github.com/luviia/my-notes-backend/models"
	"gorm.io/gorm"
)

type FolderTreeNode struct {
	ID       uint             `json:"id"`
	Name     string           `json:"name"`
	ParentID *uint            `json:"parent_id"`
	Children []FolderTreeNode `json:"children"`
}

func GetFolders(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	var folders []models.Folder
	if err := config.DB.Where("user_id = ?", userID).Order("id asc").Find(&folders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取文件夹失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"folders": buildFolderTree(folders)})
}

func CreateFolder(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	var input struct {
		Name     string `json:"name" binding:"required"`
		ParentID *uint  `json:"parent_id"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件夹名称不能为空"})
		return
	}

	if input.ParentID != nil {
		if err := ensureFolderOwnership(*input.ParentID, userID); err != nil {
			handleFolderLookupError(c, err)
			return
		}
	}

	if err := ensureUniqueFolderName(input.Name, userID, input.ParentID, 0); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "同一目录下文件夹名称已存在"})
		return
	}

	folder := models.Folder{
		Name:     input.Name,
		UserID:   userID,
		ParentID: input.ParentID,
	}

	if err := config.DB.Create(&folder).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建文件夹失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "文件夹创建成功",
		"folder":  folder,
	})
}

func UpdateFolder(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	folder, err := findUserFolder(c.Param("id"), userID)
	if err != nil {
		handleFolderLookupError(c, err)
		return
	}

	var input struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件夹名称不能为空"})
		return
	}

	if err := ensureUniqueFolderName(input.Name, userID, folder.ParentID, folder.ID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "同一目录下文件夹名称已存在"})
		return
	}

	folder.Name = input.Name
	if err := config.DB.Save(&folder).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新文件夹失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "文件夹更新成功",
		"folder":  folder,
	})
}

func MoveFolder(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	folder, err := findUserFolder(c.Param("id"), userID)
	if err != nil {
		handleFolderLookupError(c, err)
		return
	}

	var input struct {
		ParentID *uint `json:"parent_id"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "移动参数错误"})
		return
	}

	if input.ParentID != nil {
		if *input.ParentID == folder.ID {
			c.JSON(http.StatusBadRequest, gin.H{"error": "不能移动到自身"})
			return
		}

		parentFolder, err := findFolderByID(*input.ParentID, userID)
		if err != nil {
			handleFolderLookupError(c, err)
			return
		}

		isDescendant, err := isDescendantFolder(parentFolder.ID, folder.ID, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "校验文件夹层级失败"})
			return
		}
		if isDescendant {
			c.JSON(http.StatusBadRequest, gin.H{"error": "不能移动到自己的子文件夹下"})
			return
		}
	}

	if err := ensureUniqueFolderName(folder.Name, userID, input.ParentID, folder.ID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "目标目录下已有同名文件夹"})
		return
	}

	folder.ParentID = input.ParentID
	if err := config.DB.Save(&folder).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "移动文件夹失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "文件夹移动成功",
		"folder":  folder,
	})
}

func DeleteFolder(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	folder, err := findUserFolder(c.Param("id"), userID)
	if err != nil {
		handleFolderLookupError(c, err)
		return
	}

	var childCount int64
	if err := config.DB.Model(&models.Folder{}).
		Where("parent_id = ? AND user_id = ?", folder.ID, userID).
		Count(&childCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询子文件夹失败"})
		return
	}
	if childCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请先删除或移动子文件夹"})
		return
	}

	if err := config.DB.Transaction(func(tx *gorm.DB) error {
		var notes []models.Note
		if err := tx.
			Where("folder_id = ? AND user_id = ?", folder.ID, userID).
			Find(&notes).Error; err != nil {
			return err
		}

		for _, note := range notes {
			if err := deleteAssetsByNoteID(c.Request.Context(), tx, userID, note.ID); err != nil {
				return err
			}
		}

		if err := tx.
			Where("folder_id = ? AND user_id = ?", folder.ID, userID).
			Delete(&models.Note{}).Error; err != nil {
			return err
		}

		if err := tx.Delete(&folder).Error; err != nil {
			return err
		}

		return nil
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除文件夹及其内容失败"})
		return
	}

	if err := rebuildUserReferences(userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新引用关系失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "文件夹删除成功"})
}

func ensureFolderOwnership(folderID uint, userID uint) error {
	_, err := findFolderByID(folderID, userID)
	return err
}

func findUserFolder(folderID string, userID uint) (models.Folder, error) {
	id, err := strconv.Atoi(folderID)
	if err != nil {
		return models.Folder{}, errors.New("invalid_folder_id")
	}

	return findFolderByID(uint(id), userID)
}

func findFolderByID(folderID uint, userID uint) (models.Folder, error) {
	var folder models.Folder
	if err := config.DB.Where("id = ? AND user_id = ?", folderID, userID).First(&folder).Error; err != nil {
		return models.Folder{}, err
	}
	return folder, nil
}

func handleFolderLookupError(c *gin.Context, err error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "文件夹不存在"})
		return
	}

	if err.Error() == "invalid_folder_id" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件夹 ID 非法"})
		return
	}

	c.JSON(http.StatusInternalServerError, gin.H{"error": "查询文件夹失败"})
}

func buildFolderTree(folders []models.Folder) []FolderTreeNode {
	childrenMap := make(map[uint][]models.Folder)
	roots := make([]models.Folder, 0)

	for _, folder := range folders {
		if folder.ParentID == nil {
			roots = append(roots, folder)
			continue
		}
		childrenMap[*folder.ParentID] = append(childrenMap[*folder.ParentID], folder)
	}

	tree := make([]FolderTreeNode, 0, len(roots))
	for _, root := range roots {
		tree = append(tree, buildFolderNode(root, childrenMap))
	}

	return tree
}

func buildFolderNode(folder models.Folder, childrenMap map[uint][]models.Folder) FolderTreeNode {
	node := FolderTreeNode{
		ID:       folder.ID,
		Name:     folder.Name,
		ParentID: folder.ParentID,
		Children: []FolderTreeNode{},
	}

	children := childrenMap[folder.ID]
	for _, child := range children {
		node.Children = append(node.Children, buildFolderNode(child, childrenMap))
	}

	return node
}

func isDescendantFolder(targetID uint, ancestorID uint, userID uint) (bool, error) {
	currentID := &targetID
	for currentID != nil {
		folder, err := findFolderByID(*currentID, userID)
		if err != nil {
			return false, err
		}
		if folder.ID == ancestorID {
			return true, nil
		}
		currentID = folder.ParentID
	}
	return false, nil
}

func ensureUniqueFolderName(name string, userID uint, parentID *uint, excludeFolderID uint) error {
	query := config.DB.Where("user_id = ? AND name = ?", userID, name)
	if parentID == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", *parentID)
	}
	if excludeFolderID != 0 {
		query = query.Where("id <> ?", excludeFolderID)
	}

	var count int64
	if err := query.Model(&models.Folder{}).Count(&count).Error; err != nil {
		return err
	}

	if count > 0 {
		return errors.New("duplicate_folder_name")
	}

	return nil
}
