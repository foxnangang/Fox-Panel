package models

// ItemIconFolder 分组下的二级文件夹（仅支持一层），站点通过 item_icon.folder_id 归属到文件夹
type ItemIconFolder struct {
	BaseModel
	Title   string `gorm:"type:varchar(100)" json:"title"`
	Sort    int    `gorm:"type:int(11)" json:"sort"`
	GroupId uint   `gorm:"index" json:"groupId"`
	UserId  uint   `gorm:"index" json:"userId"`
}
