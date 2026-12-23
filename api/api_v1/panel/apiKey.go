package panel

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/global"
	"sun-panel/models"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"gorm.io/gorm"
)

// ApiKey 个人 API Key 管理
type ApiKey struct{}

var apiKeyAllowedScopes = map[string]bool{"read": true, "write": true, "backup": true}

func normalizeApiKeyScopes(raw []string) []string {
	out := make([]string, 0, len(raw))
	seen := map[string]bool{}
	for _, s := range raw {
		s = strings.ToLower(strings.TrimSpace(s))
		if !apiKeyAllowedScopes[s] || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

func hashApiKey(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// List 列出当前用户的 API Key（不返回哈希与明文）
func (a *ApiKey) List(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	keys := []models.ApiKey{}
	if err := global.Db.Where("user_id = ?", userInfo.ID).Order("id DESC").Find(&keys).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	apiReturn.SuccessListData(c, keys, int64(len(keys)))
}

type apiKeyCreateRequest struct {
	Name   string   `json:"name"`
	Scopes []string `json:"scopes"`
}

// Create 新建 API Key（明文只返回这一次）
func (a *ApiKey) Create(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	req := apiKeyCreateRequest{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	name := truncateRunes(strings.TrimSpace(req.Name), 80)
	if name == "" {
		apiReturn.ErrorParamFomat(c, "名称不能为空")
		return
	}
	scopes := normalizeApiKeyScopes(req.Scopes)
	if len(scopes) == 0 {
		apiReturn.ErrorParamFomat(c, "至少选择一个权限")
		return
	}
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		apiReturn.Error(c, "生成密钥失败")
		return
	}
	plain := "fpk_" + hex.EncodeToString(buf)
	prefix := plain[:12]
	key := models.ApiKey{
		UserId:    userInfo.ID,
		Name:      name,
		KeyHash:   hashApiKey(plain),
		KeyPrefix: prefix,
		Scopes:    strings.Join(scopes, ","),
		Enabled:   true,
	}
	if err := global.Db.Create(&key).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, gin.H{
		"id":        key.ID,
		"name":      key.Name,
		"key":       plain,
		"keyPrefix": key.KeyPrefix,
		"scopes":    scopes,
	})
}

type apiKeyIdRequest struct {
	ID uint `json:"id"`
}

// Delete 删除 API Key
func (a *ApiKey) Delete(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	req := apiKeyIdRequest{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil || req.ID == 0 {
		apiReturn.ErrorParamFomat(c, "id is required")
		return
	}
	res := global.Db.Where("id = ? AND user_id = ?", req.ID, userInfo.ID).Delete(&models.ApiKey{})
	if res.Error != nil {
		apiReturn.ErrorDatabase(c, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		apiReturn.ErrorDataNotFound(c)
		return
	}
	apiReturn.Success(c)
}

type apiKeyToggleRequest struct {
	ID      uint `json:"id"`
	Enabled bool `json:"enabled"`
}

// Toggle 启用/停用 API Key
func (a *ApiKey) Toggle(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	req := apiKeyToggleRequest{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil || req.ID == 0 {
		apiReturn.ErrorParamFomat(c, "id is required")
		return
	}
	var key models.ApiKey
	if err := global.Db.Where("id = ? AND user_id = ?", req.ID, userInfo.ID).First(&key).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			apiReturn.ErrorDataNotFound(c)
			return
		}
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	if err := global.Db.Model(&models.ApiKey{}).Where("id = ? AND user_id = ?", req.ID, userInfo.ID).Update("enabled", req.Enabled).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	apiReturn.Success(c)
}
