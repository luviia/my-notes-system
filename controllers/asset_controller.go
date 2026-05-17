package controllers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/luviia/my-notes-backend/config"
	"github.com/luviia/my-notes-backend/models"
	"github.com/luviia/my-notes-backend/services"
	"gorm.io/gorm"
)

const defaultMaxAssetSize = 50 << 20

type AssetResponse struct {
	ID          uint   `json:"id"`
	NoteID      *uint  `json:"note_id"`
	FileName    string `json:"file_name"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
	URL         string `json:"url"`
	Markdown    string `json:"markdown"`
	CreatedAt   string `json:"created_at"`
}

func UploadAsset(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择要上传的文件"})
		return
	}

	maxSize := maxAssetSize()
	if fileHeader.Size <= 0 || fileHeader.Size > maxSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("文件大小需在 1B 到 %dMB 之间", maxSize>>20)})
		return
	}

	contentType := detectAssetContentType(fileHeader.Header.Get("Content-Type"), fileHeader.Filename)
	if !isAllowedAssetType(contentType, fileHeader.Filename) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "仅支持图片、音频、视频、PDF、文本和常见附件"})
		return
	}

	noteID, err := parseOptionalUint(c.PostForm("note_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "笔记 ID 非法"})
		return
	}
	if noteID != nil {
		if _, err := findUserNote(strconv.FormatUint(uint64(*noteID), 10), userID); err != nil {
			handleNoteLookupError(c, err)
			return
		}
	}

	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取上传文件失败"})
		return
	}
	defer file.Close()

	fileName := sanitizeFileName(fileHeader.Filename)
	objectKey, err := buildObjectKey(userID, fileName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成文件路径失败"})
		return
	}

	accessToken, err := randomHex(24)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成访问令牌失败"})
		return
	}

	if err := services.PutObject(c.Request.Context(), objectKey, file, fileHeader.Size, contentType); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "上传到对象存储失败"})
		return
	}

	asset := models.Asset{
		UserID:      userID,
		NoteID:      noteID,
		ObjectKey:   objectKey,
		FileName:    fileName,
		ContentType: contentType,
		Size:        fileHeader.Size,
		AccessToken: accessToken,
	}

	if err := config.DB.Create(&asset).Error; err != nil {
		_ = services.DeleteObject(c.Request.Context(), objectKey)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存文件元数据失败"})
		return
	}

	response := buildAssetResponse(asset)
	c.JSON(http.StatusOK, gin.H{
		"message": "文件上传成功",
		"asset":   response,
	})
}

func GetAsset(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件 ID 非法"})
		return
	}

	var asset models.Asset
	if err := config.DB.Where("id = ? AND access_token = ?", id, c.Param("token")).First(&asset).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "文件不存在或访问令牌无效"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询文件失败"})
		return
	}

	object, err := services.GetObject(c.Request.Context(), asset.ObjectKey)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取对象存储文件失败"})
		return
	}
	defer object.Close()

	disposition := mime.FormatMediaType("inline", map[string]string{"filename": asset.FileName})
	c.DataFromReader(http.StatusOK, asset.Size, asset.ContentType, object, map[string]string{
		"Cache-Control":       "private, max-age=86400",
		"Content-Disposition": disposition,
	})
}

func DeleteAsset(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件 ID 非法"})
		return
	}

	var asset models.Asset
	if err := config.DB.Where("id = ? AND user_id = ?", id, userID).First(&asset).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "文件不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询文件失败"})
		return
	}

	if err := services.DeleteObject(c.Request.Context(), asset.ObjectKey); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除对象存储文件失败"})
		return
	}

	if err := config.DB.Delete(&asset).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除文件元数据失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "文件删除成功"})
}

func buildAssetResponse(asset models.Asset) AssetResponse {
	url := fmt.Sprintf("/api/assets/%d/%s", asset.ID, asset.AccessToken)
	return AssetResponse{
		ID:          asset.ID,
		NoteID:      asset.NoteID,
		FileName:    asset.FileName,
		ContentType: asset.ContentType,
		Size:        asset.Size,
		URL:         url,
		Markdown:    buildAssetMarkdown(asset, url),
		CreatedAt:   asset.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}

func buildAssetMarkdown(asset models.Asset, url string) string {
	contentType := strings.ToLower(asset.ContentType)
	fileName := escapeMarkdownLabel(asset.FileName)
	assetURL := escapeMarkdownURL(url)

	switch {
	case strings.HasPrefix(contentType, "image/"):
		return fmt.Sprintf("![%s](%s)", fileName, assetURL)
	case strings.HasPrefix(contentType, "audio/"):
		return fmt.Sprintf(`<audio controls src="%s"></audio>`, escapeHTMLAttr(url))
	case strings.HasPrefix(contentType, "video/"):
		return fmt.Sprintf(`<video controls src="%s"></video>`, escapeHTMLAttr(url))
	default:
		return fmt.Sprintf("[\u6587\u4ef6:%s](%s)", fileName, assetURL)
	}
}

func escapeMarkdownLabel(value string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `[`, `\[`, `]`, `\]`)
	return replacer.Replace(value)
}

func escapeMarkdownURL(value string) string {
	return strings.ReplaceAll(strings.ReplaceAll(value, " ", "%20"), ")", "%29")
}

func escapeHTMLAttr(value string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		`"`, "&quot;",
		"<", "&lt;",
		">", "&gt;",
	)
	return replacer.Replace(value)
}

func parseOptionalUint(value string) (*uint, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}

	parsed, err := strconv.ParseUint(value, 10, 64)
	if err != nil || parsed == 0 {
		return nil, fmt.Errorf("invalid uint")
	}

	result := uint(parsed)
	return &result, nil
}

func buildObjectKey(userID uint, fileName string) (string, error) {
	randomID, err := randomHex(12)
	if err != nil {
		return "", err
	}

	ext := strings.ToLower(filepath.Ext(fileName))
	return fmt.Sprintf("users/%d/%s/%s%s", userID, time.Now().Format("2006/01"), randomID, ext), nil
}

func sanitizeFileName(fileName string) string {
	cleaned := strings.TrimSpace(filepath.Base(fileName))
	cleaned = strings.ReplaceAll(cleaned, "\x00", "")
	if cleaned == "" || cleaned == "." || cleaned == string(os.PathSeparator) {
		return "asset"
	}
	return cleaned
}

func randomHex(byteLength int) (string, error) {
	buffer := make([]byte, byteLength)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return hex.EncodeToString(buffer), nil
}

func maxAssetSize() int64 {
	value := strings.TrimSpace(os.Getenv("ASSET_MAX_SIZE_MB"))
	if value == "" {
		return defaultMaxAssetSize
	}

	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil || parsed <= 0 {
		return defaultMaxAssetSize
	}
	return parsed << 20
}

func detectAssetContentType(headerContentType string, fileName string) string {
	contentType := strings.ToLower(strings.TrimSpace(headerContentType))
	if contentType != "" && contentType != "application/octet-stream" {
		return normalizeMediaType(contentType)
	}

	ext := strings.ToLower(filepath.Ext(fileName))
	if fallback, ok := extensionContentTypes[ext]; ok {
		return fallback
	}

	if extensionType := mime.TypeByExtension(ext); extensionType != "" {
		return normalizeMediaType(extensionType)
	}

	if contentType != "" {
		return contentType
	}
	return "application/octet-stream"
}

func normalizeMediaType(value string) string {
	mediaType, _, err := mime.ParseMediaType(value)
	if err != nil || mediaType == "" {
		return strings.ToLower(strings.TrimSpace(value))
	}
	return strings.ToLower(mediaType)
}

var extensionContentTypes = map[string]string{
	".aac":  "audio/aac",
	".avi":  "video/x-msvideo",
	".flac": "audio/flac",
	".m4a":  "audio/mp4",
	".mkv":  "video/x-matroska",
	".mov":  "video/quicktime",
	".mp3":  "audio/mpeg",
	".mp4":  "video/mp4",
	".ogg":  "audio/ogg",
	".ogv":  "video/ogg",
	".wav":  "audio/wav",
	".webm": "video/webm",
}

func isAllowedAssetType(contentType string, fileName string) bool {
	contentType = strings.ToLower(strings.TrimSpace(contentType))
	allowedPrefixes := []string{
		"image/",
		"audio/",
		"video/",
		"text/",
	}
	for _, prefix := range allowedPrefixes {
		if strings.HasPrefix(contentType, prefix) {
			return true
		}
	}

	allowedTypes := map[string]bool{
		"application/pdf":              true,
		"application/zip":              true,
		"application/x-zip-compressed": true,
		"application/gzip":             true,
		"application/json":             true,
		"application/rtf":              true,
		"application/vnd.rar":          true,
		"application/x-7z-compressed":  true,
		"application/msword":           true,
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
		"application/vnd.ms-excel": true,
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":         true,
		"application/vnd.ms-powerpoint":                                             true,
		"application/vnd.openxmlformats-officedocument.presentationml.presentation": true,
	}
	if allowedTypes[contentType] {
		return true
	}

	allowedExtensions := map[string]bool{
		".7z":   true,
		".aac":  true,
		".avi":  true,
		".csv":  true,
		".doc":  true,
		".docx": true,
		".flac": true,
		".gz":   true,
		".json": true,
		".m4a":  true,
		".mkv":  true,
		".mov":  true,
		".md":   true,
		".mp3":  true,
		".mp4":  true,
		".ogg":  true,
		".ogv":  true,
		".pdf":  true,
		".ppt":  true,
		".pptx": true,
		".rar":  true,
		".rtf":  true,
		".txt":  true,
		".wav":  true,
		".webm": true,
		".xls":  true,
		".xlsx": true,
		".zip":  true,
	}
	return allowedExtensions[strings.ToLower(filepath.Ext(fileName))]
}

func deleteAssetsByNoteID(ctx context.Context, tx *gorm.DB, userID uint, noteID uint) error {
	var assets []models.Asset
	if err := tx.Where("user_id = ? AND note_id = ?", userID, noteID).Find(&assets).Error; err != nil {
		return err
	}

	for _, asset := range assets {
		if err := services.DeleteObject(ctx, asset.ObjectKey); err != nil {
			return err
		}
	}

	if len(assets) == 0 {
		return nil
	}
	return tx.Unscoped().Where("user_id = ? AND note_id = ?", userID, noteID).Delete(&models.Asset{}).Error
}

func deleteAssetsByUserID(ctx context.Context, tx *gorm.DB, userID uint) error {
	var assets []models.Asset
	if err := tx.Where("user_id = ?", userID).Find(&assets).Error; err != nil {
		return err
	}

	for _, asset := range assets {
		if err := services.DeleteObject(ctx, asset.ObjectKey); err != nil {
			return err
		}
	}

	if len(assets) == 0 {
		return nil
	}
	return tx.Unscoped().Where("user_id = ?", userID).Delete(&models.Asset{}).Error
}
