package panel

import (
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/background"
	"sun-panel/global"
	"sun-panel/lib/cmn/systemSetting"
	"sun-panel/models"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"gorm.io/gorm"
)

// Probe 站点存活探测配置与手动触发
type Probe struct{}

type probeConfigRequest struct {
	Enabled         bool `json:"enabled"`
	IntervalMinutes int  `json:"intervalMinutes"`
	TimeoutMs       int  `json:"timeoutMs"`
}

// Get 读取探测配置、当前状态与在线/离线数量
func (a *Probe) Get(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	cfg := systemSetting.GetProbeConfig(global.SystemSetting)
	status := background.GetProbeStatus()

	groupIDs := make([]uint, 0)
	filterByGroup := false
	if v := c.Query("groupType"); v == "website" || v == "webpage" {
		filterByGroup = true
		var groups []models.ItemIconGroup
		if err := global.Db.Select("id").Where("user_id = ? AND group_type = ?", userInfo.ID, v).Find(&groups).Error; err == nil {
			for _, g := range groups {
				groupIDs = append(groupIDs, g.ID)
			}
		}
	}
	counts := struct {
		Online  int64 `json:"online"`
		Offline int64 `json:"offline"`
		Unknown int64 `json:"unknown"`
	}{}
	countProbe := func(status int) int64 {
		q := global.Db.Model(&models.ItemIcon{}).Where("user_id = ? AND url LIKE ? AND probe_status = ?", userInfo.ID, "http%", status)
		if filterByGroup {
			if len(groupIDs) == 0 {
				return 0
			}
			q = q.Where("item_icon_group_id IN ?", groupIDs)
		}
		var n int64
		_ = q.Count(&n).Error
		return n
	}
	counts.Online = countProbe(1)
	counts.Offline = countProbe(2)
	counts.Unknown = countProbe(0)

	apiReturn.SuccessData(c, gin.H{
		"config": cfg,
		"status": status,
		"counts": counts,
	})
}

// Set 保存探测配置（仅管理员）
func (a *Probe) Set(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	if userInfo.Role != 1 {
		apiReturn.ErrorNoAccess(c)
		return
	}
	req := probeConfigRequest{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	cfg := systemSetting.NormalizeProbeConfig(systemSetting.ProbeConfig{
		Enabled:         req.Enabled,
		IntervalMinutes: req.IntervalMinutes,
		TimeoutMs:       req.TimeoutMs,
	})
	if err := global.SystemSetting.Set(systemSetting.PANEL_PROBE_CONFIG, cfg); err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	if cfg.Enabled {
		background.TriggerProbe()
	}
	apiReturn.SuccessData(c, gin.H{"config": cfg})
}

// Run 立即触发一次探测（异步执行，可通过 Get 查询状态）
func (a *Probe) Run(c *gin.Context) {
	started := background.TriggerProbe()
	apiReturn.SuccessData(c, gin.H{"started": started, "status": background.GetProbeStatus()})
}

type probeOfflineRequest struct {
	Limit int `json:"limit"`
}

// Offline 返回当前离线站点列表（含分组名），便于排查
func (a *Probe) Offline(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	req := probeOfflineRequest{}
	_ = c.ShouldBindBodyWith(&req, binding.JSON)
	if req.Limit <= 0 || req.Limit > 300 {
		req.Limit = 100
	}
	type row struct {
		ID              uint   `json:"id"`
		Title           string `json:"title"`
		URL             string `json:"url"`
		GroupTitle      string `json:"groupTitle"`
		ProbeLatencyMs  int    `json:"probeLatencyMs"`
		ProbeCheckedAt  int64  `json:"probeCheckedAt"`
	}
	rows := []row{}
	err := global.Db.Table("item_icon AS i").
		Select("i.id, i.title, i.url, i.probe_latency_ms, i.probe_checked_at, COALESCE(g.title, '') AS group_title").
		Joins("LEFT JOIN item_icon_group g ON g.id = i.item_icon_group_id").
		Where("i.user_id = ? AND i.deleted_at IS NULL AND i.probe_status = ?", userInfo.ID, 2).
		Order("i.probe_checked_at DESC, i.id ASC").
		Limit(req.Limit).
		Scan(&rows).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	apiReturn.SuccessListData(c, rows, int64(len(rows)))
}
