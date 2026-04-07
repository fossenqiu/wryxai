package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"wryxai/config"
	"wryxai/database"
	"wryxai/models"
	"wryxai/utils"
	"wryxai/routers"
)

func main() {
	// 加载配置文件
	if err := config.LoadConfig("/etc/wryx/wryxai.yaml"); err != nil {
		utils.Error("加载配置失败: %v", err)
	}

	// 获取配置
	wrxycfg := config.GetConfig()

	// 初始化数据库
	if err := database.WryxInitMysqlDB(); err != nil {
		utils.Error("数据库初始化失败: %v", err)
		return
	}
	wryxdb := database.DB

	// 自动迁移模型
	if err := wryxdb.AutoMigrate(&models.Refund{}); err != nil {
		utils.Error("数据库迁移失败: %v", err)
		return
	}

	r := routers.SetupRouter(wryxdb)
	server_ip := wrxycfg.Server.IP
	server_port := wrxycfg.Server.Port
	addr := fmt.Sprintf("%s:%d", server_ip, server_port)

	Server := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	utils.Info("HTTPS 服务启动中...")
	go func() {
		utils.Info("启动服务端: http://%s", addr)
		if err := Server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			utils.Error("前台服务异常退出: %v", err)
		}
	}()

	// 捕获退出信号，实现优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	utils.Info("正在优雅关闭服务器...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = Server.Shutdown(ctx)

	utils.Info("服务器已安全退出...")
}
