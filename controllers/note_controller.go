package controllers

import (
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/luviia/my-notes-backend/config"
	"github.com/luviia/my-notes-backend/models"
	"gorm.io/gorm"
)

var wikiLinkPattern = regexp.MustCompile(`\[\[([^\[\]\r\n]+)\]\]`)

type GraphNode struct {
	ID    uint   `json:"id"`
	Title string `json:"title"`
}

type GraphEdge struct {
	Source uint   `json:"source"`
	Target *uint  `json:"target"`
	Label  string `json:"label"`
}

func GetNotes(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	var notes []models.Note
	query := config.DB.Where("user_id = ?", userID)

	if folderID := c.Query("folder_id"); folderID != "" {
		query = query.Where("folder_id = ?", folderID)
	}

	if err := query.Order("updated_at desc").Find(&notes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取笔记失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"notes": notes})
}

func SearchNotes(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	queryText := strings.TrimSpace(c.Query("q"))
	if queryText == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "搜索关键词不能为空"})
		return
	}

	likeQuery := "%" + queryText + "%"
	var notes []models.Note
	if err := config.DB.
		Where("user_id = ? AND (title LIKE ? OR content LIKE ?)", userID, likeQuery, likeQuery).
		Order("updated_at desc").
		Find(&notes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "搜索笔记失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"query": queryText,
		"notes": notes,
	})
}

func GetNote(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	note, err := findUserNote(c.Param("id"), userID)
	if err != nil {
		handleNoteLookupError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"note": note})
}

func GetBacklinks(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	note, err := findUserNote(c.Param("id"), userID)
	if err != nil {
		handleNoteLookupError(c, err)
		return
	}

	var refs []models.NoteReference
	if err := config.DB.Where("user_id = ? AND target_note_id = ?", userID, note.ID).Find(&refs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询回链失败"})
		return
	}

	if len(refs) == 0 {
		c.JSON(http.StatusOK, gin.H{"backlinks": []models.Note{}})
		return
	}

	sourceIDs := make([]uint, 0, len(refs))
	seen := make(map[uint]bool, len(refs))
	for _, ref := range refs {
		if !seen[ref.SourceNoteID] {
			seen[ref.SourceNoteID] = true
			sourceIDs = append(sourceIDs, ref.SourceNoteID)
		}
	}

	var backlinks []models.Note
	if err := config.DB.Where("user_id = ? AND id IN ?", userID, sourceIDs).Find(&backlinks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取回链笔记失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"backlinks": backlinks})
}

func GetGraph(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	var notes []models.Note
	if err := config.DB.Where("user_id = ?", userID).Find(&notes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取笔记失败"})
		return
	}

	var refs []models.NoteReference
	if err := config.DB.Where("user_id = ?", userID).Find(&refs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取图谱关系失败"})
		return
	}

	nodes := make([]GraphNode, 0, len(notes))
	for _, note := range notes {
		nodes = append(nodes, GraphNode{
			ID:    note.ID,
			Title: note.Title,
		})
	}

	edges := make([]GraphEdge, 0, len(refs))
	for _, ref := range refs {
		edges = append(edges, GraphEdge{
			Source: ref.SourceNoteID,
			Target: ref.TargetNoteID,
			Label:  ref.TargetTitle,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"nodes": nodes,
		"edges": edges,
	})
}

func CreateNote(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	var input struct {
		Title    string `json:"title" binding:"required"`
		Content  string `json:"content"`
		FolderID *uint  `json:"folder_id"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "标题不能为空"})
		return
	}

	if input.FolderID != nil {
		if err := ensureFolderOwnership(*input.FolderID, userID); err != nil {
			handleFolderLookupError(c, err)
			return
		}
	}

	if err := ensureUniqueNoteTitle(input.Title, userID, 0); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "笔记标题已存在"})
		return
	}

	note := models.Note{
		Title:    input.Title,
		Content:  input.Content,
		UserID:   userID,
		FolderID: input.FolderID,
	}

	if err := config.DB.Create(&note).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建笔记失败"})
		return
	}

	if err := rebuildUserReferences(userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新引用关系失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "笔记创建成功",
		"note":    note,
	})
}

func UpdateNote(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	note, err := findUserNote(c.Param("id"), userID)
	if err != nil {
		handleNoteLookupError(c, err)
		return
	}

	var input struct {
		Title    string `json:"title" binding:"required"`
		Content  string `json:"content"`
		FolderID *uint  `json:"folder_id"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "标题不能为空"})
		return
	}

	if input.FolderID != nil {
		if err := ensureFolderOwnership(*input.FolderID, userID); err != nil {
			handleFolderLookupError(c, err)
			return
		}
	}

	if err := ensureUniqueNoteTitle(input.Title, userID, note.ID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "笔记标题已存在"})
		return
	}

	note.Title = input.Title
	note.Content = input.Content
	note.FolderID = input.FolderID

	if err := config.DB.Save(&note).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新笔记失败"})
		return
	}

	if err := rebuildUserReferences(userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新引用关系失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "笔记更新成功",
		"note":    note,
	})
}

func DeleteNote(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	note, err := findUserNote(c.Param("id"), userID)
	if err != nil {
		handleNoteLookupError(c, err)
		return
	}

	if err := config.DB.Transaction(func(tx *gorm.DB) error {
		if err := deleteAssetsByNoteID(c.Request.Context(), tx, userID, note.ID); err != nil {
			return err
		}
		if err := tx.Delete(&note).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除笔记失败"})
		return
	}

	if err := rebuildUserReferences(userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新引用关系失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "笔记删除成功"})
}

func currentUserID(c *gin.Context) (uint, bool) {
	userIDValue, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未找到当前用户"})
		return 0, false
	}

	userID, ok := userIDValue.(uint)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "用户信息格式错误"})
		return 0, false
	}

	return userID, true
}

func findUserNote(noteID string, userID uint) (models.Note, error) {
	id, err := strconv.Atoi(noteID)
	if err != nil {
		return models.Note{}, errors.New("invalid_note_id")
	}

	var note models.Note
	if err := config.DB.Where("id = ? AND user_id = ?", id, userID).First(&note).Error; err != nil {
		return models.Note{}, err
	}

	return note, nil
}

func handleNoteLookupError(c *gin.Context, err error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "笔记不存在"})
		return
	}

	if err.Error() == "invalid_note_id" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "笔记 ID 非法"})
		return
	}

	c.JSON(http.StatusInternalServerError, gin.H{"error": "查询笔记失败"})
}

func rebuildUserReferences(userID uint) error {
	return config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", userID).Delete(&models.NoteReference{}).Error; err != nil {
			return err
		}

		var notes []models.Note
		if err := tx.Where("user_id = ?", userID).Find(&notes).Error; err != nil {
			return err
		}

		titleMap := make(map[string]uint, len(notes))
		for _, note := range notes {
			if _, exists := titleMap[note.Title]; !exists {
				titleMap[note.Title] = note.ID
			}
		}

		refs := make([]models.NoteReference, 0)
		for _, note := range notes {
			titles := extractWikiLinks(note.Content)
			for _, title := range titles {
				ref := models.NoteReference{
					UserID:       userID,
					SourceNoteID: note.ID,
					TargetTitle:  title,
				}
				if targetID, exists := titleMap[title]; exists {
					target := targetID
					ref.TargetNoteID = &target
				}
				refs = append(refs, ref)
			}
		}

		if len(refs) == 0 {
			return nil
		}
		return tx.Create(&refs).Error
	})
}

func extractWikiLinks(content string) []string {
	matches := wikiLinkPattern.FindAllStringSubmatch(content, -1)
	if len(matches) == 0 {
		return nil
	}

	links := make([]string, 0, len(matches))
	seen := make(map[string]bool, len(matches))
	for _, match := range matches {
		if len(match) < 2 {
			continue
		}
		title := strings.TrimSpace(match[1])
		if title == "" || seen[title] {
			continue
		}
		seen[title] = true
		links = append(links, title)
	}
	return links
}

func ensureUniqueNoteTitle(title string, userID uint, excludeNoteID uint) error {
	query := config.DB.Where("user_id = ? AND title = ?", userID, title)
	if excludeNoteID != 0 {
		query = query.Where("id <> ?", excludeNoteID)
	}

	var count int64
	if err := query.Model(&models.Note{}).Count(&count).Error; err != nil {
		return err
	}

	if count > 0 {
		return errors.New("duplicate_note_title")
	}

	return nil
}
