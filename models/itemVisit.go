package models

// ItemVisit 站点访问流水（供首页「我常用」与访问统计按天聚合）
type ItemVisit struct {
	BaseModel
	ItemIconId uint  `gorm:"index" json:"itemIconId"`
	UserId     uint  `gorm:"index" json:"userId"`
	VisitedAt  int64 `gorm:"index" json:"visitedAt"`
}
