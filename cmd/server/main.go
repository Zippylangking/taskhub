package main

import (
	"fmt"
	"log"

	"github.com/Zippylangking/taskhub/config"
	"github.com/Zippylangking/taskhub/internal/dao"
	"github.com/Zippylangking/taskhub/internal/router"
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
	//gin.SetMode(config.GlobalConfig.Server.Mode)

	r := router.InitRouter(config.GlobalConfig.Server.Mode)

	addr := fmt.Sprintf(":%d", config.GlobalConfig.Server.Port)
	if err := r.Run(addr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
