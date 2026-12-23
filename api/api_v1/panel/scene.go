package panel

import (
	"errors"
	"fmt"
	"strings"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/global"
	"sun-panel/models"
	"sun-panel/models/datatype"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"gorm.io/gorm"
)

// Scene 一键场景管理：把若干站点编为一组，首页可一键批量打开
type Scene struct{}

const (
	maxSceneTitleRunes = 80
	maxSceneDescRunes  = 200
	maxSceneItems      = 60
)

type sceneEntry struct {
	ID              uint                     `json:"id"`
	Title           string                   `json:"title"`
	URL             string                   `json:"url"`
	LanUrl          string                   `json:"lanUrl"`
	Icon            datatype.ItemIconIconInfo `json:"icon"`
	OpenMethod      int                      `json:"openMethod"`
	Description     string                   `json:"description"`
	ItemIconGroupId int                      `json:"itemIconGroupId"`
}

type sceneView struct {
	ID          uint         `json:"id"`
	Title       string       `json:"title"`
	Icon        string       `json:"icon"`
	Description string       `json:"description"`
	Sort        int          `json:"sort"`
	Items       []sceneEntry `json:"items"`
}

type sceneSaveRequest struct {
	ID          uint   `json:"id"`
	Title       string `json:"title"`
	Icon        string `json:"icon"`
	Description string `json:"description"`
	ItemIds     []uint `json:"itemIds"`
}

func sceneDefaultIcon(icon string) string {
	icon = strings.TrimSpace(icon)
	if icon == "" {
		return "lucide:plug-zap"
	}
	return truncateRunes(icon, 80)
}

func (a *Scene) loadSceneViews(userID uint) ([]sceneView, error) {
	scenes := []models.Scene{}
	if err := global.Db.Where("user_id = ?", userID).Order("sort ASC, id ASC").Find(&scenes).Error; err != nil {
		return nil, err
	}
	if len(scenes) == 0 {
		return []sceneView{}, nil
	}
	sceneIDs := make([]uint, 0, len(scenes))
	for _, s := range scenes {
		sceneIDs = append(sceneIDs, s.ID)
	}
	links := []models.SceneItem{}
	if err := global.Db.Where("scene_id IN ?", sceneIDs).Order("sort ASC, id ASC").Find(&links).Error; err != nil {
		return nil, err
	}
	itemIDs := make([]uint, 0, len(links))
	seen := map[uint]bool{}
	for _, l := range links {
		if !seen[l.ItemIconId] {
			seen[l.ItemIconId] = true
			itemIDs = append(itemIDs, l.ItemIconId)
		}
	}
	itemsByID := make(map[uint]sceneEntry, len(itemIDs))
	if len(itemIDs) > 0 {
		items := []models.ItemIcon{}
		if err := global.Db.Where("user_id = ? AND id IN ?", userID, itemIDs).Find(&items).Error; err != nil {
			return nil, err
		}
		decodeItemIcons(items)
		for _, it := range items {
			itemsByID[it.ID] = sceneEntry{
				ID: it.ID, Title: it.Title, URL: it.Url, LanUrl: it.LanUrl,
				Icon: it.Icon, OpenMethod: it.OpenMethod, Description: it.Description,
				ItemIconGroupId: it.ItemIconGroupId,
			}
		}
	}
	entriesByScene := make(map[uint][]sceneEntry, len(scenes))
	for _, l := range links {
		if e, ok := itemsByID[l.ItemIconId]; ok {
			entriesByScene[l.SceneId] = append(entriesByScene[l.SceneId], e)
		}
	}
	out := make([]sceneView, 0, len(scenes))
	for _, s := range scenes {
		entries := entriesByScene[s.ID]
		if entries == nil {
			entries = []sceneEntry{}
		}
		out = append(out, sceneView{
			ID: s.ID, Title: s.Title, Icon: s.Icon, Description: s.Description, Sort: s.Sort, Items: entries,
		})
	}
	return out, nil
}

const sceneVisibleSettingKey = "panel_scene_visible"

func sceneVisibleOnHome() bool {
	if global.SystemSetting == nil {
		return true
	}
	var v bool
	if err := global.SystemSetting.GetValueByInterface(sceneVisibleSettingKey, &v); err != nil {
		return true
	}
	return v
}

type sceneVisibleRequest struct {
	Visible bool `json:"visible"`
}

// SetVisible 控制首页是否展示「一键场景」区块（仅管理员；场景数据仍保留，可随时恢复显示）
func (a *Scene) SetVisible(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	if userInfo.Role != 1 {
		apiReturn.ErrorNoAccess(c)
		return
	}
	req := sceneVisibleRequest{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	if err := global.SystemSetting.Set(sceneVisibleSettingKey, req.Visible); err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, gin.H{"visible": req.Visible})
}

// List 场景列表（含条目明细，按场景排序；visible 表示首页是否展示场景区块）
func (a *Scene) List(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	views, err := a.loadSceneViews(userInfo.ID)
	if err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, gin.H{
		"list":    views,
		"count":   len(views),
		"visible": sceneVisibleOnHome(),
	})
}

// Save 新建或更新场景
func (a *Scene) Save(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	req := sceneSaveRequest{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	title := truncateRunes(strings.TrimSpace(req.Title), maxSceneTitleRunes)
	if title == "" {
		apiReturn.ErrorParamFomat(c, "场景名称不能为空")
		return
	}
	desc := truncateRunes(strings.TrimSpace(req.Description), maxSceneDescRunes)

	// 去重并校验站点归属
	itemIDs := make([]uint, 0, len(req.ItemIds))
	seen := map[uint]bool{}
	for _, id := range req.ItemIds {
		if id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		itemIDs = append(itemIDs, id)
		if len(itemIDs) > maxSceneItems {
			apiReturn.ErrorParamFomat(c, fmt.Sprintf("单个场景最多 %d 个站点", maxSceneItems))
			return
		}
	}
	var validCount int64
	if len(itemIDs) > 0 {
		if err := global.Db.Model(&models.ItemIcon{}).Where("user_id = ? AND id IN ?", userInfo.ID, itemIDs).Count(&validCount).Error; err != nil {
			apiReturn.ErrorDatabase(c, err.Error())
			return
		}
		if int(validCount) != len(itemIDs) {
			apiReturn.ErrorParamFomat(c, "存在无效的站点，请刷新后重试")
			return
		}
	}

	notFound := errors.New("scene not found")
	txErr := global.Db.Transaction(func(tx *gorm.DB) error {
		scene := models.Scene{
			Title: title, Icon: sceneDefaultIcon(req.Icon), Description: desc, UserId: userInfo.ID,
		}
		if req.ID == 0 {
			var maxSort int
			_ = tx.Model(&models.Scene{}).Where("user_id = ?", userInfo.ID).Select("COALESCE(MAX(sort), 0)").Scan(&maxSort).Error
			scene.Sort = maxSort + 1
			if err := tx.Create(&scene).Error; err != nil {
				return err
			}
		} else {
			var existing models.Scene
			if err := tx.Where("id = ? AND user_id = ?", req.ID, userInfo.ID).First(&existing).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return notFound
				}
				return err
			}
			if err := tx.Model(&models.Scene{}).Where("id = ? AND user_id = ?", req.ID, userInfo.ID).Updates(map[string]interface{}{
				"title": title, "icon": scene.Icon, "description": desc,
			}).Error; err != nil {
				return err
			}
			scene.ID = existing.ID
			scene.Sort = existing.Sort
			if err := tx.Where("scene_id = ?", existing.ID).Delete(&models.SceneItem{}).Error; err != nil {
				return err
			}
		}
		if len(itemIDs) > 0 {
			rows := make([]models.SceneItem, 0, len(itemIDs))
			for i, id := range itemIDs {
				rows = append(rows, models.SceneItem{SceneId: scene.ID, ItemIconId: id, Sort: i + 1})
			}
			if err := tx.Create(&rows).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if txErr != nil {
		if errors.Is(txErr, notFound) {
			apiReturn.ErrorDataNotFound(c)
			return
		}
		apiReturn.ErrorDatabase(c, txErr.Error())
		return
	}
	apiReturn.Success(c)
}

type sceneDeleteRequest struct {
	ID uint `json:"id"`
}

// Delete 删除场景及其关联
func (a *Scene) Delete(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	req := sceneDeleteRequest{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil || req.ID == 0 {
		apiReturn.ErrorParamFomat(c, "id is required")
		return
	}
	notFound := errors.New("scene not found")
	txErr := global.Db.Transaction(func(tx *gorm.DB) error {
		res := tx.Where("id = ? AND user_id = ?", req.ID, userInfo.ID).Delete(&models.Scene{})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return notFound
		}
		return tx.Where("scene_id = ?", req.ID).Delete(&models.SceneItem{}).Error
	})
	if txErr != nil {
		if errors.Is(txErr, notFound) {
			apiReturn.ErrorDataNotFound(c)
			return
		}
		apiReturn.ErrorDatabase(c, txErr.Error())
		return
	}
	apiReturn.Success(c)
}
