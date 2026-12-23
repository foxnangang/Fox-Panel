package panel

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/global"
	"sun-panel/lib/cmn"
	"sun-panel/models"
	"sun-panel/models/datatype"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"gorm.io/gorm"
)

// OpenApi 面向个人 API Key / AI 智能体的开放接口
type OpenApi struct{}

func openApiBaseURL(c *gin.Context) string {
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	if proto := strings.ToLower(strings.TrimSpace(c.GetHeader("X-Forwarded-Proto"))); proto == "http" || proto == "https" {
		scheme = proto
	}
	host := strings.TrimSpace(c.GetHeader("X-Forwarded-Host"))
	if host == "" {
		host = c.Request.Host
	}
	return scheme + "://" + host
}

// Manifest 返回本开放接口的能力清单与给 AI 的使用说明
func (a *OpenApi) Manifest(c *gin.Context) {
	version := cmn.GetSysVersionInfo()
	scopes := strings.Split(c.GetString("apiKeyScopes"), ",")
	baseURL := openApiBaseURL(c)

	prompt := fmt.Sprintf(`你是 Fox-Panel 导航面板的助手。可使用 Bearer API Key 调用以下接口（Base URL: %s）：
1. GET /api/open/manifest —— 查看能力清单（当前接口）
2. GET /api/open/groups?groupType=website|webpage —— 查看分组及每个分组的站点数量
3. GET /api/open/items?groupType=&groupId=&keyword= —— 查看站点（含 id、标题、链接、分组）
4. POST /api/open/items —— 新增站点，JSON: {"groupId":数字, "title":"名称", "url":"https://...", "description":"可选说明"}（也可用 "groupTitle":"分组名" 代替 groupId）
5. POST /api/open/items/update —— 修改站点，JSON: {"id":数字, 需修改的 "title"/"url"/"description"/"groupId"}
6. POST /api/open/items/delete —— 删除站点，JSON: {"ids":[数字,...]}
7. GET /api/open/stats?staleDays=90 —— 访问统计（点击排行、冷门站点）
8. GET /api/open/scenes —— 一键场景列表
9. GET /api/open/backup/export —— 下载完整备份 ZIP（需 backup 权限）
调用前先读取 groups/items 确认分组与是否已存在，避免重复添加；所有写操作需 write 权限。`, baseURL)

	apiReturn.SuccessData(c, gin.H{
		"app":        "Fox-Panel",
		"apiVersion": "1",
		"version":    strings.TrimSpace(version.Version),
		"baseUrl":    baseURL + "/api/open",
		"authHeader": "Authorization: Bearer <api-key>",
		"scopes":     scopes,
		"endpoints": []gin.H{
			{"method": "GET", "path": "/api/open/manifest", "scope": "", "desc": "能力清单与 AI 使用说明"},
			{"method": "GET", "path": "/api/open/groups", "scope": "read", "desc": "列出分组（?groupType=website|webpage）"},
			{"method": "GET", "path": "/api/open/items", "scope": "read", "desc": "列出站点（?groupType=&groupId=&keyword=）"},
			{"method": "POST", "path": "/api/open/items", "scope": "write", "desc": "新增站点 {groupId|groupTitle, groupType, title, url, description}"},
			{"method": "POST", "path": "/api/open/items/update", "scope": "write", "desc": "修改站点 {id, title?, url?, description?, groupId?}"},
			{"method": "POST", "path": "/api/open/items/delete", "scope": "write", "desc": "删除站点 {ids: []}"},
			{"method": "GET", "path": "/api/open/stats", "scope": "read", "desc": "访问统计（?staleDays=90）"},
			{"method": "GET", "path": "/api/open/scenes", "scope": "read", "desc": "一键场景列表"},
			{"method": "GET", "path": "/api/open/backup/export", "scope": "backup", "desc": "导出完整备份 ZIP"},
			{"method": "POST", "path": "/api/open/backup/import", "scope": "backup", "desc": "导入备份 ZIP（multipart: file + mode=append|overwrite）"},
		},
		"prompt": prompt,
	})
}

// Groups 列出当前用户分组
func (a *OpenApi) Groups(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	groupType := normalizeGroupType(c.Query("groupType"))
	q := global.Db.Where("user_id = ?", userInfo.ID)
	if c.Query("groupType") != "" {
		if groupType == "website" {
			q = q.Where("(group_type = ? OR group_type = '' OR group_type IS NULL)", "website")
		} else {
			q = q.Where("group_type = ?", groupType)
		}
	}
	groups := []models.ItemIconGroup{}
	if err := q.Order("sort ASC, id ASC").Find(&groups).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	type countRow struct {
		ItemIconGroupId int
		Count           int
	}
	counts := []countRow{}
	_ = global.Db.Model(&models.ItemIcon{}).
		Select("item_icon_group_id, COUNT(*) AS count").
		Where("user_id = ?", userInfo.ID).
		Group("item_icon_group_id").Scan(&counts).Error
	countMap := map[int]int{}
	for _, r := range counts {
		countMap[r.ItemIconGroupId] = r.Count
	}
	list := make([]gin.H, 0, len(groups))
	for _, g := range groups {
		list = append(list, gin.H{
			"id":          g.ID,
			"title":       g.Title,
			"description": g.Description,
			"groupType":   normalizeGroupType(g.GroupType),
			"isPrivate":   g.IsPrivate,
			"sort":        g.Sort,
			"itemCount":   countMap[int(g.ID)],
		})
	}
	apiReturn.SuccessListData(c, list, int64(len(list)))
}

// Items 列出当前用户站点（支持 groupType / groupId / keyword 过滤）
func (a *OpenApi) Items(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	q := global.Db.Where("user_id = ?", userInfo.ID)
	if gid := strings.TrimSpace(c.Query("groupId")); gid != "" {
		q = q.Where("item_icon_group_id = ?", gid)
	}
	if kw := strings.TrimSpace(c.Query("keyword")); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("title LIKE ? OR url LIKE ? OR description LIKE ?", like, like, like)
	}
	if gt := strings.TrimSpace(c.Query("groupType")); gt != "" {
		var groups []models.ItemIconGroup
		gq := global.Db.Select("id").Where("user_id = ?", userInfo.ID)
		if normalizeGroupType(gt) == "website" {
			gq = gq.Where("(group_type = ? OR group_type = '' OR group_type IS NULL)", "website")
		} else {
			gq = gq.Where("group_type = ?", normalizeGroupType(gt))
		}
		if err := gq.Find(&groups).Error; err == nil {
			ids := make([]uint, 0, len(groups))
			for _, g := range groups {
				ids = append(ids, g.ID)
			}
			if len(ids) == 0 {
				apiReturn.SuccessListData(c, []gin.H{}, 0)
				return
			}
			q = q.Where("item_icon_group_id IN ?", ids)
		}
	}
	items := []models.ItemIcon{}
	if err := q.Order("pinned DESC, sort ASC, id ASC").Limit(1000).Find(&items).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	decodeItemIcons(items)

	var groups []models.ItemIconGroup
	_ = global.Db.Select("id", "title").Where("user_id = ?", userInfo.ID).Find(&groups).Error
	groupTitle := map[int]string{}
	for _, g := range groups {
		groupTitle[int(g.ID)] = g.Title
	}
	list := make([]gin.H, 0, len(items))
	for _, it := range items {
		list = append(list, gin.H{
			"id":              it.ID,
			"groupId":         it.ItemIconGroupId,
			"groupTitle":      groupTitle[it.ItemIconGroupId],
			"title":           it.Title,
			"url":             it.Url,
			"lanUrl":          it.LanUrl,
			"description":     it.Description,
			"note":            it.Note,
			"icon":            it.Icon,
			"openMethod":      it.OpenMethod,
			"sort":            it.Sort,
			"pinned":          it.Pinned,
			"clickCount":      it.ClickCount,
			"lastClickAt":     it.LastClickAt,
			"probeStatus":     it.ProbeStatus,
			"probeLatencyMs":  it.ProbeLatencyMs,
			"probeCheckedAt":  it.ProbeCheckedAt,
		})
	}
	apiReturn.SuccessListData(c, list, int64(len(list)))
}

func firstRuneText(s string) string {
	for _, r := range strings.TrimSpace(s) {
		return strings.ToUpper(string(r))
	}
	return "SC"
}

type openItemCreateRequest struct {
	GroupId     uint                       `json:"groupId"`
	GroupTitle  string                     `json:"groupTitle"`
	GroupType   string                     `json:"groupType"`
	Title       string                     `json:"title"`
	Url         string                     `json:"url"`
	Description string                     `json:"description"`
	OpenMethod  int                        `json:"openMethod"`
	Icon        *datatype.ItemIconIconInfo `json:"icon"`
}

// CreateItem 开放接口：新增站点
func (a *OpenApi) CreateItem(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	req := openItemCreateRequest{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	title := truncateRunes(strings.TrimSpace(req.Title), 200)
	if title == "" {
		apiReturn.ErrorParamFomat(c, "title is required")
		return
	}
	rawURL := strings.TrimSpace(req.Url)
	cleanURL, ok := sanitizeNavigationURL(rawURL)
	if !ok || cleanURL == "" || !strings.HasPrefix(strings.ToLower(cleanURL), "http") {
		apiReturn.ErrorParamFomat(c, "url must start with http:// or https://")
		return
	}

	var group models.ItemIconGroup
	if req.GroupId != 0 {
		if err := global.Db.Where("id = ? AND user_id = ?", req.GroupId, userInfo.ID).First(&group).Error; err != nil {
			apiReturn.ErrorParamFomat(c, "group not found")
			return
		}
	} else if strings.TrimSpace(req.GroupTitle) != "" {
		gt := normalizeGroupType(req.GroupType)
		if req.GroupType == "" {
			gt = "website"
		}
		if err := global.Db.Where("user_id = ? AND title = ? AND group_type = ?", userInfo.ID, strings.TrimSpace(req.GroupTitle), gt).First(&group).Error; err != nil {
			apiReturn.ErrorParamFomat(c, fmt.Sprintf("group not found: %s", req.GroupTitle))
			return
		}
	} else {
		apiReturn.ErrorParamFomat(c, "groupId or groupTitle is required")
		return
	}

	// 同导航类型重复链接校验
	dupTitle := ""
	dupErr := errors.New("duplicate")
	txErr := global.Db.Transaction(func(tx *gorm.DB) error {
		var sameTypeGroups []models.ItemIconGroup
		if err := tx.Select("id").Where("user_id = ? AND group_type = ?", userInfo.ID, group.GroupType).Find(&sameTypeGroups).Error; err != nil {
			return err
		}
		gids := make([]uint, 0, len(sameTypeGroups))
		for _, g := range sameTypeGroups {
			gids = append(gids, g.ID)
		}
		if len(gids) > 0 {
			var existing []models.ItemIcon
			if err := tx.Select("id", "title", "url").Where("user_id = ? AND item_icon_group_id IN ?", userInfo.ID, gids).Find(&existing).Error; err != nil {
				return err
			}
			for _, ex := range existing {
				if normalizeURLKey(ex.Url) == normalizeURLKey(cleanURL) {
					dupTitle = ex.Title
					return dupErr
				}
			}
		}

		icon := datatype.ItemIconIconInfo{ItemType: 1, Text: firstRuneText(title), BackgroundColor: "#2a2a2a6b"}
		if req.Icon != nil {
			icon = *req.Icon
			icon.NormalizeForSave()
			if icon.ItemType != 1 && icon.ItemType != 2 && icon.ItemType != 3 {
				icon.ItemType = 1
			}
			if icon.ItemType == 1 && strings.TrimSpace(icon.Text) == "" {
				icon.Text = firstRuneText(title)
			}
			if icon.ItemType != 1 && !isSafeIconSrc(icon.Src) {
				return errors.New("invalid icon src")
			}
		}
		iconBytes, err := json.Marshal(icon)
		if err != nil || len(iconBytes) > maxIconConfigJSONBytes {
			return errors.New("invalid icon configuration")
		}
		var maxSort int
		_ = tx.Model(&models.ItemIcon{}).Where("user_id = ? AND item_icon_group_id = ?", userInfo.ID, group.ID).
			Select("COALESCE(MAX(sort), 0)").Scan(&maxSort).Error
		openMethod := req.OpenMethod
		if openMethod != 1 && openMethod != 2 && openMethod != 3 {
			openMethod = 2
		}
		item := models.ItemIcon{
			IconJson:        string(iconBytes),
			Title:           title,
			Url:             cleanURL,
			Description:     truncateRunes(strings.TrimSpace(req.Description), 1000),
			OpenMethod:      openMethod,
			Sort:            maxSort + 1,
			ItemIconGroupId: int(group.ID),
			UserId:          userInfo.ID,
		}
		return tx.Create(&item).Error
	})
	if txErr != nil {
		if errors.Is(txErr, dupErr) {
			apiReturn.ApiReturn(c, 1, fmt.Sprintf("已有重复链接：%s", dupTitle), nil)
			return
		}
		if txErr.Error() == "invalid icon src" || txErr.Error() == "invalid icon configuration" {
			apiReturn.ErrorParamFomat(c, txErr.Error())
			return
		}
		apiReturn.ErrorDatabase(c, txErr.Error())
		return
	}
	apiReturn.SuccessData(c, gin.H{"ok": true, "groupId": group.ID, "groupTitle": group.Title, "title": title, "url": cleanURL})
}

type openItemUpdateRequest struct {
	ID          uint    `json:"id"`
	Title       *string `json:"title"`
	Url         *string `json:"url"`
	Description *string `json:"description"`
	GroupId     *uint   `json:"groupId"`
}

// UpdateItem 开放接口：修改站点
func (a *OpenApi) UpdateItem(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	req := openItemUpdateRequest{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil || req.ID == 0 {
		apiReturn.ErrorParamFomat(c, "id is required")
		return
	}
	var item models.ItemIcon
	if err := global.Db.Where("id = ? AND user_id = ?", req.ID, userInfo.ID).First(&item).Error; err != nil {
		apiReturn.ErrorDataNotFound(c)
		return
	}
	updates := map[string]interface{}{}
	if req.Title != nil {
		t := truncateRunes(strings.TrimSpace(*req.Title), 200)
		if t == "" {
			apiReturn.ErrorParamFomat(c, "title cannot be empty")
			return
		}
		updates["title"] = t
	}
	if req.Url != nil {
		clean, ok := sanitizeNavigationURL(strings.TrimSpace(*req.Url))
		if !ok || !strings.HasPrefix(strings.ToLower(clean), "http") {
			apiReturn.ErrorParamFomat(c, "url must start with http:// or https://")
			return
		}
		updates["url"] = clean
	}
	if req.Description != nil {
		updates["description"] = truncateRunes(strings.TrimSpace(*req.Description), 1000)
	}
	if req.GroupId != nil {
		var g models.ItemIconGroup
		if err := global.Db.Where("id = ? AND user_id = ? AND group_type = ?", *req.GroupId, userInfo.ID, itemGroupType(item.ItemIconGroupId)).First(&g).Error; err != nil {
			apiReturn.ErrorParamFomat(c, "target group not found")
			return
		}
		updates["item_icon_group_id"] = g.ID
	}
	if len(updates) == 0 {
		apiReturn.Success(c)
		return
	}
	if err := global.Db.Model(&models.ItemIcon{}).Where("id = ? AND user_id = ?", item.ID, userInfo.ID).Updates(updates).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, gin.H{"ok": true, "id": item.ID})
}

func itemGroupType(groupID int) string {
	var g models.ItemIconGroup
	if err := global.Db.Select("group_type").First(&g, "id = ?", groupID).Error; err != nil {
		return "website"
	}
	return g.GroupType
}

type openIdsRequest struct {
	Ids []uint `json:"ids"`
}

// DeleteItems 开放接口：批量删除站点
func (a *OpenApi) DeleteItems(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	req := openIdsRequest{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	ids := uniqueUintIds(req.Ids)
	if len(ids) == 0 {
		apiReturn.ErrorParamFomat(c, "ids is required")
		return
	}
	res := global.Db.Where("user_id = ? AND id IN ?", userInfo.ID, ids).Delete(&models.ItemIcon{})
	if res.Error != nil {
		apiReturn.ErrorDatabase(c, res.Error.Error())
		return
	}
	apiReturn.SuccessData(c, gin.H{"deleted": res.RowsAffected})
}

// Stats 开放接口：访问统计
func (a *OpenApi) Stats(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	staleDays := 90
	if v := strings.TrimSpace(c.Query("staleDays")); v != "" {
		_, _ = fmt.Sscanf(v, "%d", &staleDays)
	}
	data, err := BuildStats(userInfo.ID, staleDays, 20)
	if err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, data)
}

// Scenes 开放接口：一键场景列表
func (a *OpenApi) Scenes(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	views, err := (&Scene{}).loadSceneViews(userInfo.ID)
	if err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	apiReturn.SuccessListData(c, views, int64(len(views)))
}
