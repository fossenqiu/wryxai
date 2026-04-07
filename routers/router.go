package routers

import (
	"wryxai/handlers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB) *gin.Engine {
	r := gin.Default()
	r.Static("/web", "./web")
	r.GET("/", func(c *gin.Context) {
		c.File("./web/index.html") // 或者 c.Redirect(...)/c.FileFromFS(...)
	})

	// 初始化控制器
	refundCtl := handlers.NewRefundHandler(db)

	// 注册路由组
	api := r.Group("/api")
	{
		auth := api.Group("/wryx")
		{
			auth.POST("/refund", refundCtl.CreateRefund)
			auth.GET("/refund", refundCtl.ListRefunds)
		}
  }
	return r
}
