package database

import (
	"context"
	"fmt"
	"wryxai/config"
	"wryxai/utils"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

// InitDB 初始化数据库连接，返回 *gorm.DB 和 error
func WryxInitMysqlDB() error {
	wryxcfg := config.GetConfig()
	wryxdbCfg := wryxcfg.Database

	// 构建 DSN
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		wryxdbCfg.User, wryxdbCfg.Password, wryxdbCfg.Host, wryxdbCfg.Port, wryxdbCfg.DBName)

	fmt.Printf("连接数据库：%s", dsn)
	fmt.Printf("正在连接数据库: %s %s %d %s", wryxdbCfg.User, wryxdbCfg.Host, wryxdbCfg.Port, wryxdbCfg.DBName)
	// utils.Debug("正在连接数据库: %s %s %d %s", dbCfg.User, dbCfg.Host, dbCfg.Port, dbCfg.DBName)

	// 打开数据库连接
	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		utils.Error("数据库连接失败: %v", err)
		return fmt.Errorf("failed to connect database: %w", err)
	}

	// 获取底层 *sql.DB 以配置连接池
	sqlDB, err := DB.DB()
	if err != nil {
		utils.Error("获取底层数据库连接失败: %v", err)
		return fmt.Errorf("failed to get *sql.DB: %w", err)
	}

	// 设置连接池参数
	sqlDB.SetMaxIdleConns(10)                  // 最大空闲连接数
	sqlDB.SetMaxOpenConns(100)                 // 最大打开连接数
	sqlDB.SetConnMaxLifetime(30 * time.Minute) // 连接最长可复用时间
	sqlDB.SetConnMaxIdleTime(10 * time.Minute) // 空闲连接超时时间

	// 健康检查：Ping 数据库
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := DB.WithContext(ctx).Exec("SELECT 1").Error; err != nil {
		utils.Error("数据库健康检查失败 (Ping): %v", err)
		return fmt.Errorf("database ping failed: %w", err)
	}

	utils.Info("数据库连接成功，连接池已配置")
	return nil
}