package middleware

import (
	"net/http"
	"strings"

	"github.com/Zippylangking/taskhub/pkg/response"
	"github.com/Zippylangking/taskhub/pkg/utils"
	"github.com/gin-gonic/gin"
)

// 把储物柜的“钥匙名字”定义成常量，避免中间件写 "user_id"、Handler 手滑写成 "userId" 导致取不到值
const (
	ContextUserIDKey   = "user_id"
	ContextUsernameKey = "username"
)

// JWTAuth 身份鉴权中间件
// 外层套一层函数，就是为了能在这里把 secret（密钥）传进来！
// 内层返回的匿名函数会自动记住这个 secret（Go 里叫“闭包”）
func JWTAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 从 HTTP 请求头里取出 Authorization 字段
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Fail(c, http.StatusUnauthorized, 40102, "未携带认证令牌，请先登录")
			c.Abort() // 拉下闸门，禁止进入后面的业务接口
			return    // 退出当前函数
		}

		// 2. 按空格把字符串切成两段，检查格式是不是 "Bearer <token>"
		// SplitN(..., " ", 2) 的意思是最多切出 2 段：parts[0] 应该是 "Bearer"，parts[1] 应该是 Token
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" || parts[1] == "" {
			response.Fail(c, http.StatusUnauthorized, 40102, "认证令牌格式错误，应为 Bearer <token>")
			c.Abort()
			return
		}

		// 3. 调用第 3.3 步写的 ParseToken 验防伪签名 + 查是否过期
		claims, err := utils.ParseToken(parts[1], secret)
		if err != nil {
			response.Fail(c, http.StatusUnauthorized, 40103, "令牌无效或已过期，请重新登录")
			c.Abort()
			return
		}

		// 4. 验票通过！把解析出来的用户身份存进 c 的小储物柜，留给后面的 Handler 用
		c.Set(ContextUserIDKey, claims.UserID)
		c.Set(ContextUsernameKey, claims.Username)

		// 5. 闸门抬起，放行到下一个中间件或真正的业务接口！
		c.Next()
	}
}
