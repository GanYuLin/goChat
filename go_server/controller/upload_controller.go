package controller

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"go_server/service"

	"github.com/gin-gonic/gin"
)

type UploadController struct {
	chatService *service.ChatService
}

func NewUploadController(chatService *service.ChatService) *UploadController {
	return &UploadController{
		chatService: chatService,
	}
}

// UploadMedia 上传图片/视频
// @Summary 上传图片/视频
// @Description 上传图片或视频文件
// @Tags 上传
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param file formData file true "文件"
// @Param type formData string true "文件类型: image, video"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /upload/media [post]
func (c *UploadController) UploadMedia(ctx *gin.Context) {
	// 获取文件
	file, err := ctx.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 10001, "message": "文件上传失败"})
		return
	}

	// 根据文件的MIME类型自动判断文件类型
	contentType := file.Header.Get("Content-Type")
	var fileType string

	if strings.HasPrefix(contentType, "image/") {
		fileType = "image"
	} else if strings.HasPrefix(contentType, "video/") {
		fileType = "video"
	} else {
		// 如果MIME类型判断失败，尝试从文件扩展名判断
		fileExt := strings.ToLower(filepath.Ext(file.Filename))
		switch fileExt {
		case ".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp":
			fileType = "image"
		case ".mp4", ".avi", ".mov", ".wmv", ".flv", ".webm":
			fileType = "video"
		default:
			ctx.JSON(http.StatusBadRequest, gin.H{"code": 10001, "message": "不支持的文件类型，仅支持图片和视频"})
			return
		}
	}

	// 验证文件大小
	if file.Size > 50*1024*1024 { // 50MB限制
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 10001, "message": "文件大小不能超过50MB"})
		return
	}

	// 生成唯一文件名
	fileExt := strings.ToLower(filepath.Ext(file.Filename))
	newFilename := fmt.Sprintf("%d%s", time.Now().UnixNano(), fileExt)

	// 确定保存目录
	var saveDir string
	if fileType == "image" {
		saveDir = "./static/images/"
	} else {
		saveDir = "./static/videos/"
	}

	// 确保目录存在
	if err := os.MkdirAll(saveDir, 0755); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 10001, "message": "创建目录失败"})
		return
	}

	// 保存文件
	savePath := filepath.Join(saveDir, newFilename)
	if err := ctx.SaveUploadedFile(file, savePath); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 10001, "message": "文件保存失败"})
		return
	}

	// 构建响应
	response := gin.H{
		"url":  fmt.Sprintf("http://localhost:8092/static/%s/%s", fileType+"s", newFilename),
		"type": fileType,
		"size": file.Size,
	}

	// 如果是图片，获取图片尺寸
	if fileType == "image" {
		if width, height, err := getImageDimensions(savePath); err == nil {
			response["width"] = width
			response["height"] = height
			response["duration"] = nil
		}
	} else {
		// 如果是视频，可以获取视频时长等信息
		// 这里简化处理，实际项目中应该使用ffmpeg等工具获取视频信息
		response["width"] = nil
		response["height"] = nil
		response["duration"] = nil
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "ok",
		"data":    response,
	})
}

// UploadAndSendMessage 上传文件并发送消息
// @Summary 上传文件并发送消息
// @Description 上传图片或视频文件并自动发送到指定会话
// @Tags 上传
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param file formData file true "文件"
// @Param conversation_id formData string true "会话ID"
// @Param client_msg_id formData string false "客户端消息ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /upload/media/send [post]
func (c *UploadController) UploadAndSendMessage(ctx *gin.Context) {
	// 获取当前用户ID
	userID, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"code": 10001, "message": "用户未登录"})
		return
	}

	// 获取文件
	file, err := ctx.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 10001, "message": "文件上传失败"})
		return
	}

	// 获取会话ID
	conversationIDStr := ctx.PostForm("conversation_id")
	if conversationIDStr == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 10001, "message": "会话ID不能为空"})
		return
	}

	conversationID, err := strconv.ParseUint(conversationIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 10001, "message": "会话ID格式错误"})
		return
	}

	// 获取客户端消息ID（可选）
	clientMsgID := ctx.PostForm("client_msg_id")

	// 根据文件的MIME类型自动判断文件类型
	contentType := file.Header.Get("Content-Type")
	var fileType string

	if strings.HasPrefix(contentType, "image/") {
		fileType = "image"
	} else if strings.HasPrefix(contentType, "video/") {
		fileType = "video"
	} else {
		// 如果MIME类型判断失败，尝试从文件扩展名判断
		fileExt := strings.ToLower(filepath.Ext(file.Filename))
		switch fileExt {
		case ".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp":
			fileType = "image"
		case ".mp4", ".avi", ".mov", ".wmv", ".flv", ".webm":
			fileType = "video"
		default:
			ctx.JSON(http.StatusBadRequest, gin.H{"code": 10001, "message": "不支持的文件类型，仅支持图片和视频"})
			return
		}
	}

	// 验证文件大小
	if file.Size > 50*1024*1024 { // 50MB限制
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 10001, "message": "文件大小不能超过50MB"})
		return
	}

	// 生成唯一文件名
	fileExt := strings.ToLower(filepath.Ext(file.Filename))
	newFilename := fmt.Sprintf("%d%s", time.Now().UnixNano(), fileExt)

	// 确定保存目录
	var saveDir string
	if fileType == "image" {
		saveDir = "./static/images/"
	} else {
		saveDir = "./static/videos/"
	}

	// 确保目录存在
	if err := os.MkdirAll(saveDir, 0755); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 10001, "message": "创建目录失败"})
		return
	}

	// 保存文件
	savePath := filepath.Join(saveDir, newFilename)
	if err := ctx.SaveUploadedFile(file, savePath); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 10001, "message": "文件保存失败"})
		return
	}

	// 构建文件URL
	fileURL := fmt.Sprintf("http://localhost:8092/static/%s/%s", fileType+"s", newFilename)

	// 发送消息到聊天服务
	message, err := c.chatService.SendMessage(
		conversationID,
		userID.(uint64),
		fileType, // 消息类型为 image 或 video
		fileURL,  // 消息内容为文件URL
		clientMsgID,
	)
	if err != nil {
		// 如果消息发送失败，删除已上传的文件
		os.Remove(savePath)
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 10001, "message": "发送消息失败: " + err.Error()})
		return
	}

	// 构建响应
	response := gin.H{
		"url":        fileURL,
		"type":       fileType,
		"size":       file.Size,
		"message_id": message.ID,
		"filename":   file.Filename,
	}

	// 如果是图片，获取图片尺寸
	if fileType == "image" {
		if width, height, err := getImageDimensions(savePath); err == nil {
			response["width"] = width
			response["height"] = height
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "文件上传并发送成功",
		"data":    response,
	})
}

// getImageDimensions 获取图片尺寸
func getImageDimensions(filePath string) (int, int, error) {
	// 这里简化处理，实际项目中应该使用图像处理库来获取准确的尺寸
	// 例如可以使用 github.com/disintegration/imaging
	return 0, 0, nil
}
