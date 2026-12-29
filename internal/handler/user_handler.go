package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/Zippylangking/taskhub/internal/middleware"
	"github.com/Zippylangking/taskhub/internal/model"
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

// LoginReq 登录接口接收的 JSON 结构
type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResp 登录成功后返回给前端的 JSON 结构
type LoginResp struct {
	Token string      `json:"token"`
	User  *model.User `json:"user"`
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

// Login 处理 POST /api/v1/auth/login 请求
func (h *UserHandler) Login(c *gin.Context) {
	// 1. 解析并校验参数（用户名和密码都不能为空）
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, 40001, err.Error())
		return
	}

	// 2. 交给 Service 验证密码并签发 Token
	token, user, err := h.userService.Login(req.Username, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			// 401 表示身份认证失败
			response.Fail(c, http.StatusUnauthorized, 40101, err.Error())
			return
		}
		log.Printf("[Login Error] %v", err)
		response.Fail(c, http.StatusInternalServerError, 50001, err.Error())
		return
	}

	// 3. 登录成功，返回 Token 和脱敏后的用户信息（PasswordHash 依然被 json:"-" 自动隐藏）
	response.Success(c, LoginResp{
		Token: token,
		User:  user,
	})
}

// GetProfile 处理 GET /api/v1/user/me 请求（受保护接口，必须通过 JWTAuth 才能走到这里）
func (h *UserHandler) GetProfile(c *gin.Context) {
	// 直接从 c 的储物柜里，用中间件约定的常量键名取出当前登录人的 ID 和用户名
	// c.GetUint 和 c.GetString 是 Gin 帮我们封装好的快捷取值方法
	userID := c.GetUint(middleware.ContextUserIDKey)
	username := c.GetString(middleware.ContextUsernameKey)

	response.Success(c, gin.H{
		"user_id":  userID,
		"username": username,
	})
}
