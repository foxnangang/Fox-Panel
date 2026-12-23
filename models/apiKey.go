package models

// ApiKey 个人 API Key（仅保存 SHA-256 哈希，明文只在创建时返回一次）
type ApiKey struct {
	BaseModel
	UserId     uint   `gorm:"index" json:"userId"`
	Name       string `gorm:"type:varchar(80)" json:"name"`
	KeyHash    string `gorm:"uniqueIndex;type:varchar(64)" json:"-"`
	KeyPrefix  string `gorm:"type:varchar(24)" json:"keyPrefix"`
	Scopes     string `gorm:"type:varchar(200)" json:"scopes"`
	Enabled    bool   `gorm:"default:true" json:"enabled"`
	LastUsedAt int64  `gorm:"type:bigint;default:0" json:"lastUsedAt"`
}
