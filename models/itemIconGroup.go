package models

import (
	"gorm.io/gorm"
)

type ItemIconGroup struct {
	BaseModel
	Icon        string `json:"icon"`
	Title       string `gorm:"type:varchar(50)" json:"title"`
	Description string `gorm:"type:varchar(1000)" json:"description"`
	Sort        int    `gorm:"type:int(11)" json:"sort"`
	GroupType      string `gorm:"type:varchar(20);default:website;index" json:"groupType"` // website | webpage
	IsPrivate      bool   `gorm:"default:false;index" json:"isPrivate"`                   // false=共享（未登录可见），true=私有（仅登录可见）
	TitleColorLight string `gorm:"type:varchar(20);default:''" json:"titleColorLight"`    // 亮色主题下的分组标题颜色（空=跟随主题）
	TitleColorDark  string `gorm:"type:varchar(20);default:''" json:"titleColorDark"`     // 暗色主题下的分组标题颜色（空=跟随主题）
	UserId         uint   `gorm:"index" json:"userId"`
	User        User   `json:"user"`
}

func (m *ItemIconGroup) DeleteByUserId(db *gorm.DB, userId uint) (err error) {
	err = db.Delete(&ItemIconGroup{}, "user_id = ?", userId).Error
	return
}
