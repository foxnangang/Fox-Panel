package panel

import (
	"sort"
	"strings"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/global"
	"sun-panel/models"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

// Stats 访问统计：基于 item_icon.click_count / last_click_at 与 item_visit 访问流水
type Stats struct{}

type statsRequest struct {
	StaleDays int `json:"staleDays"`
	TopLimit  int `json:"topLimit"`
}

type statsTopItem struct {
	ID          uint   `json:"id"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	GroupTitle  string `json:"groupTitle"`
	ClickCount  int    `json:"clickCount"`
	LastClickAt int64  `json:"lastClickAt"`
}

type statsGroupItem struct {
	ID         uint   `json:"id"`
	Title      string `json:"title"`
	GroupType  string `json:"groupType"`
	ItemCount  int    `json:"itemCount"`
	VisitItems int    `json:"visitItems"`
	Clicks     int    `json:"clicks"`
}

type statsStaleItem struct {
	ID          uint   `json:"id"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	GroupTitle  string `json:"groupTitle"`
	ClickCount  int    `json:"clickCount"`
	LastClickAt int64  `json:"lastClickAt"`
	CreatedAt   string `json:"createdAt"`
}

type statsDaily struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

// BuildStats 生成指定用户的访问统计数据（同时供首页统计页与开放接口复用）
func BuildStats(userID uint, staleDays, topLimit int) (gin.H, error) {
	if staleDays <= 0 || staleDays > 3650 {
		staleDays = 90
	}
	if topLimit <= 0 || topLimit > 100 {
		topLimit = 20
	}

	groups := []models.ItemIconGroup{}
	if err := global.Db.Where("user_id = ?", userID).Order("sort ASC, id ASC").Find(&groups).Error; err != nil {
		return nil, err
	}
	groupTitle := make(map[uint]string, len(groups))
	for _, g := range groups {
		groupTitle[g.ID] = g.Title
	}

	items := []models.ItemIcon{}
	if err := global.Db.Where("user_id = ?", userID).Find(&items).Error; err != nil {
		return nil, err
	}

	now := time.Now()
	staleBefore := now.Add(-time.Duration(staleDays) * 24 * time.Hour).UnixMilli()

	summary := gin.H{
		"totalItems":   len(items),
		"visitedItems": 0,
		"totalClicks":  0,
		"groups":       len(groups),
		"staleCount":   0,
	}
	top := make([]statsTopItem, 0, len(items))
	stale := make([]statsStaleItem, 0)
	groupMap := make(map[uint]*statsGroupItem, len(groups))
	for _, g := range groups {
		groupMap[g.ID] = &statsGroupItem{ID: g.ID, Title: g.Title, GroupType: normalizeGroupType(g.GroupType)}
	}

	visitedCount := 0
	totalClicks := 0
	for _, it := range items {
		clicks := it.ClickCount
		if clicks > 0 {
			visitedCount++
			totalClicks += clicks
		}
		gt := groupTitle[uint(it.ItemIconGroupId)]
		top = append(top, statsTopItem{
			ID: it.ID, Title: it.Title, URL: it.Url, GroupTitle: gt,
			ClickCount: it.ClickCount, LastClickAt: it.LastClickAt,
		})
		if gs, ok := groupMap[uint(it.ItemIconGroupId)]; ok {
			gs.ItemCount++
			gs.Clicks += clicks
			if clicks > 0 {
				gs.VisitItems++
			}
		}
		isStale := it.ClickCount == 0 || (it.LastClickAt > 0 && it.LastClickAt < staleBefore)
		if isStale {
			stale = append(stale, statsStaleItem{
				ID: it.ID, Title: it.Title, URL: it.Url, GroupTitle: gt,
				ClickCount: it.ClickCount, LastClickAt: it.LastClickAt,
				CreatedAt: it.CreatedAt.Format("2006-01-02"),
			})
		}
	}
	summary["visitedItems"] = visitedCount
	summary["totalClicks"] = totalClicks
	summary["staleCount"] = len(stale)

	sort.Slice(top, func(i, j int) bool {
		if top[i].ClickCount != top[j].ClickCount {
			return top[i].ClickCount > top[j].ClickCount
		}
		if top[i].LastClickAt != top[j].LastClickAt {
			return top[i].LastClickAt > top[j].LastClickAt
		}
		return top[i].ID < top[j].ID
	})
	if len(top) > topLimit {
		top = top[:topLimit]
	}

	// 冷门站点：从未点击优先，其次按最后访问时间升序（越久越靠前）
	sort.Slice(stale, func(i, j int) bool {
		zi := stale[i].ClickCount == 0
		zj := stale[j].ClickCount == 0
		if zi != zj {
			return zi
		}
		if stale[i].LastClickAt != stale[j].LastClickAt {
			return stale[i].LastClickAt < stale[j].LastClickAt
		}
		return stale[i].ID < stale[j].ID
	})
	if len(stale) > 300 {
		stale = stale[:300]
	}

	groupStats := make([]statsGroupItem, 0, len(groups))
	for _, g := range groups {
		groupStats = append(groupStats, *groupMap[g.ID])
	}

	// 近 14 天访问趋势（按本地日期聚合）
	daily := make([]statsDaily, 14)
	dayIndex := make(map[string]int, 14)
	for i := range daily {
		d := now.AddDate(0, 0, -(13 - i)).Format("2006-01-02")
		daily[i] = statsDaily{Date: d}
		dayIndex[d] = i
	}
	startMs := now.AddDate(0, 0, -13).Truncate(24*time.Hour).UnixMilli() - 24*3600*1000
	visits := []models.ItemVisit{}
	if err := global.Db.Select("visited_at").Where("user_id = ? AND visited_at >= ?", userID, startMs).Find(&visits).Error; err == nil {
		for _, v := range visits {
			key := time.UnixMilli(v.VisitedAt).In(time.Local).Format("2006-01-02")
			if idx, ok := dayIndex[key]; ok {
				daily[idx].Count++
			}
		}
	}

	return gin.H{
		"summary":    summary,
		"daily":      daily,
		"topItems":   top,
		"groupStats": groupStats,
		"staleItems": stale,
		"staleDays":  staleDays,
	}, nil
}

// Overview 获取访问统计概览
func (a *Stats) Overview(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	req := statsRequest{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil && !strings.Contains(err.Error(), "EOF") {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	data, err := BuildStats(userInfo.ID, req.StaleDays, req.TopLimit)
	if err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, data)
}
