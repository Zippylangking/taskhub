package dao

import (
	"fmt"
	"time"

	"github.com/Zippylangking/taskhub/config"
	"github.com/Zippylangking/taskhub/internal/model"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitMySQL(cfg config.MySQLConfig) error {
	//Data Source Name（数据源名称）。MySQL 不认 Go 的结构体，它只认一条规定格式的“连接口令字符串”。
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // 开发阶段打印 SQL，方便排查
	})
	if err != nil {
		return fmt.Errorf("连接 MySQL 失败: %w", err)
	}

	//GORM 其实是套在 Go 官方标准库 database/sql 外面的一层“精装外壳”。增删改查走 GORM 外壳，
	// 但连接池的三个开关长在底层的标准库 *sql.DB 身上，所以得调 db.DB() 把底层对象掏出来（存进 sqlDB），
	// 才能设置那三个参数。
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("获取底层 sql.DB 失败: %w", err)
	}

	// 配置连接池参数，避免连接耗尽或空闲连接被 MySQL 主动断开导致超时
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Minute)

	// 自动建表并同步联合索引与多对多关联表
	if err := db.AutoMigrate(
		&model.User{},
		&model.Tag{},
		&model.Task{},
		&model.TaskLog{},
		&model.Note{},
	); err != nil {
		return fmt.Errorf("自动迁移数据表失败: %w", err)
	}

	DB = db
	return nil
}
