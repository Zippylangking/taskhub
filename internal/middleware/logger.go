package middleware

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger 请求日志中间件
// 注意返回值类型：它返回一个 gin.HandlerFunc（也就是 func(c *gin.Context)）
func Logger() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// 1. 请求刚进来：记录开始时间，从 c.Request 里读请求方法和路径
		start := time.Now
		method := ctx.Request.Method
		path := ctx.Request.URL.Path

		// 2. 放行！去执行后面的中间件和真正的业务接口（如 /ping）
		ctx.Next()

		// 3. 业务接口跑完了，程序回到这里继续往下走
		cost := time.Since(start())   // 计算从 start 到现在一共花了多久
		status := ctx.Writer.Status() // 读出业务接口刚才往管道里写的 HTTP 状态码（如 200、500)
		clientIP := ctx.ClientIP()    // 读出访问者的 IP

		log.Printf("[HTTP] 状态码=%d | 耗时=%v | IP=%s | %s %s",
			status, cost, clientIP, method, path,
		)

	}
}
