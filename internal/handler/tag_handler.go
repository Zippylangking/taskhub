package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/Zippylangking/taskhub/internal/middleware"

	"github.com/Zippylangking/taskhub/internal/service"
	"github.com/Zippylangking/taskhub/pkg/response"
	"github.com/gin-gonic/gin"
)

type TagHandler struct {
	tagService *service.TagService
}

func NewTagHandler(tagService *service.TagService) *TagHandler {
	return &TagHandler{tagService: tagService}
}

// CreateTagReq 创建标签的请求体
// 注意 color 上的 omitempty：表示这个字段前端可以不传；但如果传了，长度不能超过 16
type CreateTagReq struct {
	Name  string `json:"name" binding:"required,max=32"`
	Color string `json:"color" binding:"omitempty,max=16"`
}

// Create 处理 POST /api/v1/tags
func (h *TagHandler) Create(c *gin.Context) {
	var req CreateTagReq

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, 40001, "请求参数不合法: "+err.Error())
		return
	}

	// 从 JWT 中间件存进 c 的储物柜里，拿到当前登录用户的真实 ID
	userID := c.GetUint(middleware.ContextUserIDKey)

	tag, err := h.tagService.CreateTag(userID, req.Name, req.Color)
	if err != nil {
		if errors.Is(err, service.ErrTagExists) {
			response.Fail(c, http.StatusConflict, 40003, err.Error())
			return
		}
		log.Printf("[CreateTag Error] %v", err)
		//内部的服务出错，不能把错误抛出给前端
		response.Fail(c, http.StatusInternalServerError, 50003, "创建标签失败")
		return
	}
	response.Success(c, tag)
}

// List 处理 GET /api/v1/tags
func (h *TagHandler) List(c *gin.Context) {
	userID := c.GetUint(middleware.ContextUserIDKey)

	tags, err := h.tagService.ListTags(userID)
	if err != nil {
		log.Printf("[ListTags Error] %v", err)
		response.Fail(c, http.StatusInternalServerError, 50004, "获取标签列表失败")
		return
	}

	response.Success(c, tags)
}

// Delete 处理 DELETE /api/v1/tags/:id
func (h *TagHandler) Delete(c *gin.Context) {
	// 1. 从 URL 路径里提取 :id（比如 /api/v1/tags/3 拿到的就是字符串 "3"）
	idstr := c.Param("id")

	// 2. 把字符串 "3" 转成十进制无符号整数 uint64
	// 参数说明：要转的字符串、10进制、64位长度；如果前端乱传 /tags/abc，这里就会报错
	tagID, err := strconv.ParseUint(idstr, 10, 64)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, 40001, "标签 ID 必须是正整数")
		return
	}

	// 3. 取出当前登录人 ID，交给 Service 执行带权限校验的删除
	userID := c.GetUint(middleware.ContextUserIDKey)
	if err := h.tagService.DeleteTag(userID, uint(tagID)); err != nil {
		//如果是没有查到这个tag
		if errors.Is(err, service.ErrTagNotFound) {
			response.Fail(c, http.StatusNotFound, 40401, err.Error())
			return
		}
		//内部错误
		log.Printf("[DeleteTag Error] %v", err)
		response.Fail(c, http.StatusInternalServerError, 50005, "删除标签失败")
		return
	}
	response.Success(c, gin.H{"deleted_id": tagID})

	/* c.Param("id")：当路由写成 /tags/:id 时，冒号 : 表示这是个动态占位符。
		前端访问 /api/v1/tags/5，c.Param("id") 拿到的就是字符串 "5"。

	    为什么还要调 strconv.ParseUint？ HTTP URL 里的东西天生全是字符串，
		而我们的数据库主键 ID 是 uint（无符号正整数），必须先转换并拦截掉像 /tags/abc
		或 /tags/-1 这种非法输入，最后用 uint(tagID) 转成 uint 传给 Service。 */
}
