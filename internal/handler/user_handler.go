package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/Zippylangking/taskhub/internal/service"
	"github.com/Zippylangking/taskhub/pkg/response"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// RegisterReq 定义注册接口期望前端传过来的 JSON 结构与校验规则
// binding:"required,min=6,max=32" 的作用：Gin 内置了参数校验器。
// 调用 c.ShouldBindJSON(&req) 时，如果前端漏传了 email、邮箱格式不对、
// 或者密码少于 6 位，根本不会去查数据库，在门口就被直接打回 400 Bad Request，极大减轻数据库压力。
type RegisterReq struct {
	Username string `json:"username" binding:"required,min=3,max=32"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6,max=32"`
}

// Register 处理 POST /api/v1/auth/register 请求
// 注意它的函数签名就是 func(c *gin.Context)，可以直接注册给 Gin 路由
func (h *UserHandler) Register(c *gin.Context) {
	// 1. 解析并校验前端传来的 JSON 参数
	var reg RegisterReq

	// ShouldBindJSON 会读取请求体里的 JSON，填进 &req，并自动按 binding 标签做校验
	if err := c.ShouldBindJSON(&reg); err != nil {
		response.Fail(c, http.StatusBadRequest, 40001, "请求参数不合法: "+err.Error())
		return // 记得 return，否则代码会继续往下执行！
	}

	// 2. 把校验干净的数据交给 Service 层处理真正的业务逻辑
	user, err := h.userService.Register(reg.Username, reg.Email, reg.Password)
	if err != nil {
		// 根据不同错误原因，返回不同的 HTTP 状态码
		if errors.Is(err, service.ErrUsernameExists) || errors.Is(err, service.ErrEmailExists) {
			// 409 Conflict 表示资源冲突（用户名或邮箱已存在）
			response.Fail(c, http.StatusConflict, 40002, err.Error())
			return
		}
		// 走到这里说明是数据库异常或加密失败：真实错误记在后端日志里，给前端只返回模糊提示（防泄密）
		log.Printf("[Register Error] %v", err)
		response.Fail(c, http.StatusInternalServerError, 50001, "注册失败，请稍后重试")
		return
	}

	// 3. 注册成功！直接把 user 返回给前端
	// 在 model/user.go 里给 PasswordHash 写的 `json:"-"`
	// 因为有它，这里转 JSON 时会自动隐藏密码哈希，绝对不会泄露给前端！
	response.Success(c, user)
}
