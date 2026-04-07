package models

import "gorm.io/gorm"

type Refund struct {
    gorm.Model
    OrderID   string `gorm:"type:varchar(64);not null" json:"order_id"`
    Reason    string  `gorm:"size:255;not null json:"reason";comment:退款原因"`
    Amount    float64 `gorm:"type:decimal(10,2);not null json:"amount";comment:退款金额"`
    Decision  string  `gorm:"size:50;json:"decision";comment:处理决定"`
    AiReason  string  `gorm:"size:255;json:"ai_reason";comment:AI分析原因"`
    RiskLevel string  `gorm:"size:20;json:"risk_level";comment:风险等级"`
	 // GORM会自动为CreatedAt字段创建索引
}

