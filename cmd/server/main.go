package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {

	r := gin.Default()

	r.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"code":    0,
			"message": "TaskHub server is running!",
		})
	})
	if err := r.Run(":8080"); err != nil {
		panic("服务器启动失败：" + err.Error())
	}
}
