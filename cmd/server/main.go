package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Zippylangking/taskhub/config"
	"github.com/Zippylangking/taskhub/internal/dao"
	"github.com/gin-gonic/gin"
)

func main() {
	//加载配置文件
	if err := config.InitConfig("config/config.yaml"); err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}

	//初始化数据库并迁移数据
	if err := dao.InitMySQL(config.GlobalConfig.MySQL); err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	log.Println("MySQL 连接与表结构迁移成功！")

	//设置 Gin 运行模式并启动服务
	gin.SetMode(config.GlobalConfig.Server.Mode)

	r := gin.Default()

	r.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"code":    0,
			"message": "TaskHub server is running!",
		})
	})

	addr := fmt.Sprintf(":%d", config.GlobalConfig.Server.Port)
	if err := r.Run(addr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
