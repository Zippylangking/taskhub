package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/Zippylangking/taskhub/internal/middleware"
	"github.com/Zippylangking/taskhub/internal/service"
	"github.com/Zippylangking/taskhub/pkg/response"
	"github.com/gin-gonic/gin"
)

type TaskHandler struct {
	taskService *service.TaskService
}

func NewTaskHandler(taskService *service.TaskService) *TaskHandler {
	return &TaskHandler{taskService: taskService}
}

// CreateTaskReq 创建任务的前端 JSON 请求结构
type CreateTaskReq struct {
	Title       string `json:"title" binding:"required,max=120"`
	Description string `json:"description"`
	GroupName   string `json:"group_name" binding:"omitempty,max=50"`
	// oneof=1 2 3 表示：如果传了 priority，值只能是 1、2、3 之一，乱传 99 直接被门口拦下
	Priority int8 `json:"priority" binding:"omitempty,oneof=1 2 3"`
	// 为什么用指针 *time.Time？因为任务可以“没有截止日期”，指针能表达 nil（空），普通 time.Time 不能
	DueDate *time.Time `json:"due_date"`
	TagIDs  []uint     `json:"tag_ids"`
}

// UpdateTaskReq 修改任务的请求体（所有字段都是可选的，传哪个改哪个）
type UpdateTaskReq struct {
	Title       *string    `json:"title" binding:"omitempty,max=120"`
	Description *string    `json:"description"`
	GroupName   *string    `json:"group_name" binding:"omitempty,max=50"`
	Priority    *int8      `json:"priority" binding:"omitempty,oneof=1 2 3"`
	DueDate     *time.Time `json:"due_date"`
	TagIDs      *[]uint    `json:"tag_ids"`
}

// Create 处理 POST /api/v1/tasks
func (h *TaskHandler) Create(c *gin.Context) {
	var req CreateTaskReq

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, 40001, "请求参数不合法: "+err.Error())
		return
	}

	userID := c.GetUint(middleware.ContextUserIDKey)

	task, err := h.taskService.CreateTask(userID, service.CreateTaskInput{
		Title:       req.Title,
		Description: req.Description,
		GroupName:   req.GroupName,
		Priority:    req.Priority,
		DueDate:     req.DueDate,
		TagIDs:      req.TagIDs,
	})
	if err != nil {
		if errors.Is(err, service.ErrInvalidTags) {
			response.Fail(c, http.StatusBadRequest, 40004, err.Error())
			return
		}
		log.Printf("[CreateTask Error] %v", err)
		response.Fail(c, http.StatusInternalServerError, 50006, "创建任务失败")
		return
	}
	response.Success(c, task)
}

// GetByID 处理 GET /api/v1/tasks/:id
func (h *TaskHandler) GetByID(c *gin.Context) {
	idstr := c.Param("id")
	taskID, err := strconv.ParseUint(idstr, 10, 64)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, 40001, "任务 ID 必须是正整数")
		return
	}

	userID := c.GetUint(middleware.ContextUserIDKey)

	task, err := h.taskService.GetTask(userID, uint(taskID))
	if err != nil {
		if errors.Is(err, service.ErrTaskNotFound) {
			response.Fail(c, http.StatusNotFound, 40402, err.Error())
			return
		}
		log.Printf("[GetTask Error] %v", err)
		response.Fail(c, http.StatusInternalServerError, 50007, "获取任务详情失败")
		return
	}
	response.Success(c, task)
}

// Update 处理 PUT /api/v1/tasks/:id
func (h *TaskHandler) Update(c *gin.Context) {
	// 1. 解析 URL 路径里的任务 ID
	idstr := c.Param("id")
	taskID, err := strconv.ParseUint(idstr, 10, 64)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, 40001, "任务 ID 必须是正整数")
		return
	}

	// 2. 解析请求体里的 JSON
	var req UpdateTaskReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, 40001, "请求参数不合法: "+err.Error())
		return
	}

	// 3. 拿到当前登录人 ID，交给 Service 处理
	userID := c.GetUint(middleware.ContextUserIDKey)
	task, err := h.taskService.UpdateTask(userID, uint(taskID), service.UpdateTaskInput{
		Title:       req.Title,
		Description: req.Description,
		GroupName:   req.GroupName,
		Priority:    req.Priority,
		DueDate:     req.DueDate,
		TagIDs:      req.TagIDs,
	})
	if err != nil {
		if errors.Is(err, service.ErrTaskNotFound) {
			response.Fail(c, http.StatusNotFound, 40402, err.Error())
			return
		}
		if errors.Is(err, service.ErrInvalidTags) {
			response.Fail(c, http.StatusBadRequest, 40004, err.Error())
			return
		}
		log.Printf("[UpdateTask Error] %v", err)
		response.Fail(c, http.StatusInternalServerError, 50008, "更新任务失败")
		return
	}
	response.Success(c, task)
}

// Delete 处理 DELETE /api/v1/tasks/:id
func (h *TaskHandler) Delete(c *gin.Context) {
	idstr := c.Param("id")
	taskID, err := strconv.ParseUint(idstr, 10, 64)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, 40001, "任务 ID 必须是正整数")
		return
	}

	userID := c.GetUint(middleware.ContextUserIDKey)
	if err = h.taskService.DeleteTask(userID, uint(taskID)); err != nil {
		if errors.Is(err, service.ErrTaskNotFound) {
			response.Fail(c, http.StatusNotFound, 40402, err.Error())
			return
		}
		log.Printf("[DeleteTask Error] %v", err)
		response.Fail(c, http.StatusInternalServerError, 50009, "删除任务失败")
		return
	}
	response.Success(c, gin.H{"deleted_id": taskID})
}
