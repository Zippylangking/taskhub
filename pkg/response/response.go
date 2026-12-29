package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response 定义所有接口统一的返回格式
type Response struct {
	Code    int    `json:"code"`           // 业务状态码：0 表示成功，非 0 表示各种业务错误
	Message string `json:"message"`        // 给前端或用户看的提示信息
	Data    any    `json:"data,omitempty"` // 具体返回的数据；omitempty 表示如果 Data 为空，JSON 里就不显示这个字段
}

// Success 请求成功时调用（首字母大写，其他包才能调用）
func Success(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    data,
	})
}

// Fail 请求失败时调用
// httpStatus 是 HTTP 状态码（如 400 参数错、401 未登录、500 服务器错）
// code 是我们自定义的业务错误码，msg 是错误原因
func Fail(c *gin.Context, httpStatus int, code int, msg string) {
	c.JSON(httpStatus, Response{
		Code:    code,
		Message: msg,
	})
}
