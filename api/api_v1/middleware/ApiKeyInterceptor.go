package middleware

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/global"
	"sun-panel/models"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	ginKeyApiKeyScopes = "apiKeyScopes"
	ginKeyApiKeyID     = "apiKeyId"
)

// ApiKeyInterceptor 开放接口鉴权：校验 Authorization: Bearer <key> 或 X-API-Key
func ApiKeyInterceptor(c *gin.Context) {
	raw := ""
	auth := strings.TrimSpace(c.GetHeader("Authorization"))
	if len(auth) > 7 && strings.EqualFold(auth[:7], "bearer ") {
		raw = strings.TrimSpace(auth[7:])
	}
	if raw == "" {
		raw = strings.TrimSpace(c.GetHeader("X-API-Key"))
	}
	if raw == "" {
		apiReturn.Error(c, "missing api key")
		c.Abort()
		return
	}
	sum := sha256.Sum256([]byte(raw))
	hash := hex.EncodeToString(sum[:])

	var key models.ApiKey
	if err := global.Db.Where("key_hash = ? AND enabled = ?", hash, true).First(&key).Error; err != nil {
		apiReturn.Error(c, "invalid api key")
		c.Abort()
		return
	}
	var user models.User
	if err := global.Db.First(&user, "id = ? AND status = 1", key.UserId).Error; err != nil {
		apiReturn.Error(c, "api key owner unavailable")
		c.Abort()
		return
	}
	user.Password = ""
	user.Token = ""
	c.Set("userInfo", user)
	c.Set(ginKeyApiKeyScopes, key.Scopes)
	c.Set(ginKeyApiKeyID, key.ID)
	_ = global.Db.Model(&models.ApiKey{}).Where("id = ?", key.ID).UpdateColumn("last_used_at", time.Now().UnixMilli()).Error
	c.Next()
}

// RequireApiScope 校验 API Key 是否具备指定权限（read / write / backup）
func RequireApiScope(scope string) gin.HandlerFunc {
	return func(c *gin.Context) {
		scopes := strings.Split(c.GetString(ginKeyApiKeyScopes), ",")
		for _, s := range scopes {
			s = strings.TrimSpace(strings.ToLower(s))
			if s == scope || s == "*" {
				c.Next()
				return
			}
		}
		apiReturn.Error(c, "api key missing scope: "+scope)
		c.Abort()
	}
}
