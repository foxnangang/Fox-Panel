package panel

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/background"
	"sun-panel/global"
	"sun-panel/lib/cmn/systemSetting"
	"sun-panel/models"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

// BackupJob 自动备份与远端同步配置/管理
type BackupJob struct{}

// BuildUserBackupZipBytes 复用备份导出逻辑生成指定用户的完整备份 ZIP 字节（供自动备份调度调用）
func BuildUserBackupZipBytes(userID uint, appVersion string) ([]byte, error) {
	var user models.User
	if err := global.Db.First(&user, "id = ?", userID).Error; err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/panel/backup/export?appVersion="+url.QueryEscape(appVersion), nil)
	c.Set("userInfo", user)
	(&ItemIcon{}).ExportBackupZip(c)

	ct := strings.ToLower(rec.Header().Get("Content-Type"))
	if rec.Code != http.StatusOK || !strings.Contains(ct, "application/zip") || rec.Body.Len() == 0 {
		msg := strings.TrimSpace(rec.Body.String())
		if len(msg) > 200 {
			msg = msg[:200]
		}
		return nil, fmt.Errorf("backup export failed: %s", msg)
	}
	return rec.Body.Bytes(), nil
}

// Get 返回自动备份配置、状态与本地备份文件列表
func (a *BackupJob) Get(c *gin.Context) {
	cfg := systemSetting.GetBackupConfig(global.SystemSetting)
	files, _ := background.ListBackupFiles()
	dir := background.BackupDir()
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	respCfg := cfg
	respCfg.RemoteToken = ""
	hasRemoteToken := cfg.RemoteToken != ""
	apiReturn.SuccessData(c, gin.H{
		"config":        respCfg,
		"hasRemoteToken": hasRemoteToken,
		"status":        background.GetBackupStatus(),
		"files":         files,
		"dir":           dir,
	})
}

type backupJobConfigRequest struct {
	Enabled      bool   `json:"enabled"`
	ScheduleHour int    `json:"scheduleHour"`
	Keep         int    `json:"keep"`
	RemoteUrl    string `json:"remoteUrl"`
	RemoteToken  string `json:"remoteToken"`
	ClearToken   bool   `json:"clearToken"`
}

// SetConfig 保存自动备份配置（仅管理员）
func (a *BackupJob) SetConfig(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	if userInfo.Role != 1 {
		apiReturn.ErrorNoAccess(c)
		return
	}
	req := backupJobConfigRequest{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	old := systemSetting.GetBackupConfig(global.SystemSetting)
	cfg := systemSetting.BackupConfig{
		Enabled:      req.Enabled,
		ScheduleHour: req.ScheduleHour,
		Keep:         req.Keep,
		RemoteUrl:    req.RemoteUrl,
		RemoteToken:  strings.TrimSpace(req.RemoteToken),
	}
	if cfg.RemoteToken == "" && !req.ClearToken && old.RemoteToken != "" && strings.TrimRight(strings.TrimSpace(req.RemoteUrl), "/") == old.RemoteUrl {
		// 前端未修改 Key 时保留原值
		cfg.RemoteToken = old.RemoteToken
	}
	if req.ClearToken || strings.TrimSpace(req.RemoteUrl) == "" {
		cfg.RemoteToken = ""
	}
	cfg = systemSetting.NormalizeBackupConfig(cfg)
	if err := global.SystemSetting.Set(systemSetting.PANEL_BACKUP_CONFIG, cfg); err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	// 返回脱敏后的配置
	respCfg := cfg
	if respCfg.RemoteToken != "" {
		respCfg.RemoteToken = maskSecret(respCfg.RemoteToken)
	}
	apiReturn.SuccessData(c, gin.H{"config": respCfg})
}

func maskSecret(s string) string {
	s = strings.TrimSpace(s)
	if len(s) <= 8 {
		return "••••••••"
	}
	return s[:4] + "••••••••" + s[len(s)-4:]
}

// Run 立即执行一次自动备份（本地 + 可选远端同步）
func (a *BackupJob) Run(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	if userInfo.Role != 1 {
		apiReturn.ErrorNoAccess(c)
		return
	}
	result, err := background.RunBackupOnce()
	if err != nil {
		apiReturn.Error(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, result)
}

type backupFileRequest struct {
	Name string `json:"name"`
}

// Download 下载本地自动备份文件
func (a *BackupJob) Download(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	if userInfo.Role != 1 {
		apiReturn.ErrorNoAccess(c)
		return
	}
	req := backupFileRequest{}
	_ = c.ShouldBindBodyWith(&req, binding.JSON)
	if !background.IsValidBackupName(req.Name) {
		apiReturn.ErrorParamFomat(c, "invalid backup file name")
		return
	}
	full := filepath.Join(background.BackupDir(), req.Name)
	st, err := os.Stat(full)
	if err != nil || st.IsDir() {
		apiReturn.ErrorDataNotFound(c)
		return
	}
	c.FileAttachment(full, req.Name)
}

// Delete 删除本地自动备份文件
func (a *BackupJob) Delete(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	if userInfo.Role != 1 {
		apiReturn.ErrorNoAccess(c)
		return
	}
	req := backupFileRequest{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil || !background.IsValidBackupName(req.Name) {
		apiReturn.ErrorParamFomat(c, "invalid backup file name")
		return
	}
	full := filepath.Join(background.BackupDir(), req.Name)
	if err := os.Remove(full); err != nil {
		if os.IsNotExist(err) {
			apiReturn.ErrorDataNotFound(c)
			return
		}
		apiReturn.Error(c, err.Error())
		return
	}
	apiReturn.Success(c)
}
