package handlers

import (
	"wryxai/models"
	"wryxai/service"
	"wryxai/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type RefundHandler struct {
	DB *gorm.DB
}

func NewRefundHandler(db *gorm.DB) *RefundHandler {
	return &RefundHandler{DB: db}
}

// 创建退款
func (h *RefundHandler) CreateRefund(c *gin.Context) {
	var req models.Refund
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	aiResult, err := service.AnalyzeRefund(req.Reason)
	utils.Info("退款原因: %s", req.Reason)
	utils.Info("AI doubao fanhui: %s", aiResult)
	if err == nil {
		req.Decision = aiResult.Decision
		req.AiReason = aiResult.Reason
		req.RiskLevel = aiResult.RiskLevel
	}

	h.DB.Create(&req)

	c.JSON(200, req)
}

// 获取列表
func (h *RefundHandler) ListRefunds(c *gin.Context) {
	var list []models.Refund
	h.DB.Order("id desc").Find(&list)
	c.JSON(200, list)
}
