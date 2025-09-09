package controller

import (
	"go_server/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type SearchController struct {
	searchService *service.SearchService
}

func NewSearchController(searchService *service.SearchService) *SearchController {
	return &SearchController{searchService: searchService}
}

// GlobalSearch 全局搜索
// @Summary 全局搜索
// @Description 全局搜索接口，支持搜索用户、动态、话题、聊天会话和消息
// @Tags 搜索
// @Accept json
// @Produce json
// @Param q query string true "搜索关键词"
// @Param type query string false "搜索类型: all, users, posts, topics, chats, messages" default("all")
// @Param limit query int false "返回数量" default(10)
// @Success 200 {object} map[string]interface{}
// @Router /search [get]
func (c *SearchController) GlobalSearch(ctx *gin.Context) {
	query := ctx.Query("q")
	if query == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 10001, "message": "搜索关键词不能为空"})
		return
	}

	searchType := ctx.DefaultQuery("type", "all")
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	if limit > 50 {
		limit = 50
	}

	var currentUserID uint64
	if userID, exists := ctx.Get("user_id"); exists {
		currentUserID = userID.(uint64)
	}

	results, err := c.searchService.GlobalSearch(query, searchType, limit, currentUserID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 10001, "message": "搜索失败"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"success": true,
		"data":    results,
	})
}

// SearchChats 搜索聊天会话
// @Summary 搜索聊天会话
// @Description 搜索用户参与的聊天会话
// @Tags 搜索
// @Accept json
// @Produce json
// @Param q query string true "搜索关键词"
// @Param limit query int false "返回数量" default(10)
// @Success 200 {object} map[string]interface{}
// @Router /search/chats [get]
func (c *SearchController) SearchChats(ctx *gin.Context) {
	query := ctx.Query("q")
	if query == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 10001, "message": "搜索关键词不能为空"})
		return
	}

	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	if limit > 50 {
		limit = 50
	}

	var currentUserID uint64
	if userID, exists := ctx.Get("user_id"); exists {
		currentUserID = userID.(uint64)
	} else {
		ctx.JSON(http.StatusUnauthorized, gin.H{"code": 10001, "message": "未授权的操作"})
		return
	}

	results, err := c.searchService.GlobalSearch(query, "chats", limit, currentUserID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 10001, "message": "搜索失败"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "ok",
		"data":    results.Chats,
	})
}

// SearchMessages 搜索消息
// @Summary 搜索消息
// @Description 搜索用户会话中的消息
// @Tags 搜索
// @Accept json
// @Produce json
// @Param q query string true "搜索关键词"
// @Param limit query int false "返回数量" default(10)
// @Success 200 {object} map[string]interface{}
// @Router /search/messages [get]
func (c *SearchController) SearchMessages(ctx *gin.Context) {
	query := ctx.Query("q")
	if query == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 10001, "message": "搜索关键词不能为空"})
		return
	}

	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	if limit > 50 {
		limit = 50
	}

	var currentUserID uint64
	if userID, exists := ctx.Get("user_id"); exists {
		currentUserID = userID.(uint64)
	} else {
		ctx.JSON(http.StatusUnauthorized, gin.H{"code": 10001, "message": "未授权的操作"})
		return
	}

	results, err := c.searchService.GlobalSearch(query, "messages", limit, currentUserID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 10001, "message": "搜索失败"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "ok",
		"data":    results.Messages,
	})
}
