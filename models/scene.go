package models

// Scene 一键场景：把若干站点编成一组，首页可一键批量打开
type Scene struct {
	BaseModel
	Title       string      `gorm:"type:varchar(80)" json:"title"`
	Icon        string      `gorm:"type:varchar(80)" json:"icon"`
	Description string      `gorm:"type:varchar(200)" json:"description"`
	Sort        int         `gorm:"type:int(11);default:0" json:"sort"`
	UserId      uint        `gorm:"index" json:"userId"`
	Items       []SceneItem `gorm:"-" json:"items"`
}

// SceneItem 场景与站点的关联
type SceneItem struct {
	BaseModel
	SceneId    uint `gorm:"index" json:"sceneId"`
	ItemIconId uint `gorm:"index" json:"itemIconId"`
	Sort       int  `gorm:"type:int(11);default:0" json:"sort"`
}
