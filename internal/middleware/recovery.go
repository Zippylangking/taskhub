package middleware

import (
	"log"
	"net/http"
	"runtime/debug"

	"github.com/Zippylangking/taskhub/pkg/response"
	"github.com/gin-gonic/gin"
)

// Recovery 全局 Panic 恢复中间件
func Recovery() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		defer func() {
			// 如果后面没崩溃，recover() 返回 nil，if 不成立，什么都不做
			if err := recover(); err != nil {
				// 打印错误原因 + 报错代码行号堆栈，方便开发者排查 Bug
				log.Printf("[PANIC 捕获] 路径=%s | 错误=%v\n%s",
					ctx.Request.URL.Path, err, string(debug.Stack()),
				)
				// 往浏览器写统一的 JSON 报错，状态码 500
				response.Fail(ctx, http.StatusInternalServerError, 50000, "服务器内部错误，请稍后重试")
				// 强制中断后续还没执行的流程，防止继续报错
				ctx.Abort()
			}
		}() // <--- 注意看末尾这一对括号！
		// 2. 安全网铺好了，放心把请求交给后面的业务接口
		ctx.Next()
	}
}
