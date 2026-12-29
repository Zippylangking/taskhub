package router

import (
	"github.com/Zippylangking/taskhub/config"
	"github.com/Zippylangking/taskhub/internal/dao"
	"github.com/Zippylangking/taskhub/internal/handler"
	"github.com/Zippylangking/taskhub/internal/middleware"
	"github.com/Zippylangking/taskhub/internal/service"
	"github.com/Zippylangking/taskhub/pkg/response"
	"github.com/gin-gonic/gin"
)

func InitRouter(mode string) *gin.Engine {
	gin.SetMode(mode)

	r := gin.New()

	// 2. 用 r.Use() 按顺序挂载我们自己的全局中间件
	// 顺序很重要：Logger 在外层，Recovery 在内层
	// 这样业务崩溃时，Recovery 先兜住并写入 500，退回到 Logger 时就能准确打印出 500 状态码
	r.Use(middleware.Logger(), middleware.Recovery())
	r.GET("/ping", func(ctx *gin.Context) {
		response.Success(ctx, gin.H{
			"status": "TaskHub server is running!",
		})
	})

	// === 依赖组装（自底向上，像搭积木一样拼起来） ===
	userDAO := dao.NewUserDAO(dao.DB)
	userService := service.NewUserService(userDAO, config.GlobalConfig.JWT)
	userHandler := handler.NewUserHandler(userService)

	// === API v1 路由分组 ===
	// 用 r.Group 给所有业务接口统一加上 /api/v1 前缀，方便未来升级 v2 而不破坏旧客户端
	v1 := r.Group("/api/v1")
	{
		// 1.公开的认证接口分组（不需要登录就能访问）
		auth := v1.Group("/auth")
		{
			// 注意：userHandler.Register 后面没有括号 ()，和之前匿名函数一样，
			// 我们只是把这个方法交给 Gin 存着，等收到 POST 请求时由 Gin 传入 c 并调用它
			auth.POST("/register", userHandler.Register)
			auth.POST("/login", userHandler.Login)
		}

		// 2. 受保护分组：挂上 JWTAuth 门禁，下面注册的所有接口都必须先验票！
		protect := v1.Group("")
		protect.Use(middleware.JWTAuth(config.GlobalConfig.JWT.Secret))
		{
			protect.GET("/user/me", userHandler.GetProfile)
			// 以后第 4 步写的任务 /tasks、笔记 /notes、标签 /tags 全都写在这个大括号里，
			// 自动免费获得 JWT 保护
		}
	}

	return r

	/* 临时测试接口：故意触发一次崩溃，验证 Recovery 能不能兜住（测完就删掉）
	r.GET("/panic-test", func(c *gin.Context) {
		panic("故意触发的测试崩溃")
	}) */
}
