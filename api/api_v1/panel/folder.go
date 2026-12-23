package panel

import (
	"errors"
	"fmt"
	"strings"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/global"
	"sun-panel/models"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"gorm.io/gorm"
)

// Folder 分组下的二级文件夹管理（一层）：新建/改名/删除（站点回退到分组根），以及批量移入/移出
type Folder struct{}

const (
	maxFolderTitleRunes = 60
	maxFoldersPerGroup  = 30
)

type folderSaveRequest struct {
	ID      uint   `json:"id"`
	GroupId uint   `json:"groupId"`
	Title   string `json:"title"`
}

// Save 新建或重命名文件夹
func (a *Folder) Save(c *gin.Context) {
	req := folderSaveRequest{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	title := truncateRunes(strings.TrimSpace(req.Title), maxFolderTitleRunes)
	if title == "" {
		apiReturn.ErrorParamFomat(c, "Title is required")
		return
	}
	userInfo, _ := base.GetCurrentUserInfo(c)

	if req.ID == 0 {
		if req.GroupId == 0 {
			apiReturn.ErrorParamFomat(c, "groupId is required")
			return
		}
		var group models.ItemIconGroup
		if err := global.Db.Where("id = ? AND user_id = ?", req.GroupId, userInfo.ID).First(&group).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				apiReturn.ErrorDataNotFound(c)
				return
			}
			apiReturn.ErrorDatabase(c, err.Error())
			return
		}
		var count int64
		global.Db.Model(&models.ItemIconFolder{}).Where("user_id = ? AND group_id = ?", userInfo.ID, group.ID).Count(&count)
		if count >= maxFoldersPerGroup {
			apiReturn.ErrorParamFomat(c, fmt.Sprintf("Too many folders (max %d)", maxFoldersPerGroup))
			return
		}
		var maxSort int
		global.Db.Model(&models.ItemIconFolder{}).
			Where("user_id = ? AND group_id = ?", userInfo.ID, group.ID).
			Select("COALESCE(MAX(sort), 0)").Scan(&maxSort)
		folder := models.ItemIconFolder{
			Title:   title,
			Sort:    maxSort + 1,
			GroupId: group.ID,
			UserId:  userInfo.ID,
		}
		if err := global.Db.Create(&folder).Error; err != nil {
			apiReturn.ErrorDatabase(c, err.Error())
			return
		}
		apiReturn.SuccessData(c, gin.H{"id": folder.ID, "title": folder.Title, "groupId": folder.GroupId})
		return
	}

	var folder models.ItemIconFolder
	if err := global.Db.Where("id = ? AND user_id = ?", req.ID, userInfo.ID).First(&folder).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			apiReturn.ErrorDataNotFound(c)
			return
		}
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	if err := global.Db.Model(&models.ItemIconFolder{}).
		Where("id = ? AND user_id = ?", folder.ID, userInfo.ID).
		Update("title", title).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, gin.H{"id": folder.ID, "title": title, "groupId": folder.GroupId})
}

type folderDeleteRequest struct {
	ID uint `json:"id"`
}

// Delete 删除文件夹：文件夹内站点回退到所属分组根级（不删除站点）
func (a *Folder) Delete(c *gin.Context) {
	req := folderDeleteRequest{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	if req.ID == 0 {
		apiReturn.ErrorParamFomat(c, "id is required")
		return
	}
	userInfo, _ := base.GetCurrentUserInfo(c)
	txErr := global.Db.Transaction(func(tx *gorm.DB) error {
		var folder models.ItemIconFolder
		if err := tx.Where("id = ? AND user_id = ?", req.ID, userInfo.ID).First(&folder).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("folder not found")
			}
			return err
		}
		if err := tx.Model(&models.ItemIcon{}).
			Where("user_id = ? AND folder_id = ?", userInfo.ID, folder.ID).
			Update("folder_id", 0).Error; err != nil {
			return err
		}
		return tx.Delete(&models.ItemIconFolder{}, "id = ? AND user_id = ?", folder.ID, userInfo.ID).Error
	})
	if txErr != nil {
		if txErr.Error() == "folder not found" {
			apiReturn.ErrorDataNotFound(c)
			return
		}
		apiReturn.ErrorDatabase(c, txErr.Error())
		return
	}
	apiReturn.SuccessData(c, nil)
}

type folderMoveItemsRequest struct {
	Ids      []uint `json:"ids"`
	FolderId uint   `json:"folderId"`
}

// MoveItems 批量移动站点到文件夹（folderId=0 表示移出到分组根级）
func (a *Folder) MoveItems(c *gin.Context) {
	req := folderMoveItemsRequest{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	ids := uniqueUintIds(req.Ids)
	if len(ids) == 0 || len(ids) > maxSortItemsPerRequest {
		apiReturn.ErrorParamFomat(c, fmt.Sprintf("ids must contain 1-%d unique items", maxSortItemsPerRequest))
		return
	}
	userInfo, _ := base.GetCurrentUserInfo(c)

	var targetFolder *models.ItemIconFolder
	if req.FolderId != 0 {
		var f models.ItemIconFolder
		if err := global.Db.Where("id = ? AND user_id = ?", req.FolderId, userInfo.ID).First(&f).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				apiReturn.ErrorDataNotFound(c)
				return
			}
			apiReturn.ErrorDatabase(c, err.Error())
			return
		}
		targetFolder = &f
	}

	txErr := global.Db.Transaction(func(tx *gorm.DB) error {
		var items []models.ItemIcon
		if err := tx.Where("user_id = ? AND id IN ?", userInfo.ID, ids).Find(&items).Error; err != nil {
			return err
		}
		if len(items) != len(ids) {
			return errors.New("item not found")
		}
		groupID := uint(0)
		for _, it := range items {
			if targetFolder != nil {
				if uint(it.ItemIconGroupId) != targetFolder.GroupId {
					return errors.New("cannot move across groups")
				}
			} else {
				if groupID == 0 {
					groupID = uint(it.ItemIconGroupId)
				} else if groupID != uint(it.ItemIconGroupId) {
					return errors.New("cannot move across groups")
				}
			}
		}
		if err := tx.Model(&models.ItemIcon{}).
			Where("user_id = ? AND id IN ?", userInfo.ID, ids).
			Update("folder_id", req.FolderId).Error; err != nil {
			return err
		}
		return nil
	})
	if txErr != nil {
		switch txErr.Error() {
		case "item not found":
			apiReturn.ErrorDataNotFound(c)
		case "cannot move across groups":
			apiReturn.ErrorParamFomat(c, txErr.Error())
		default:
			apiReturn.ErrorDatabase(c, txErr.Error())
		}
		return
	}
	apiReturn.SuccessData(c, gin.H{"moved": len(ids), "folderId": req.FolderId})
}

type folderSortRequest struct {
	GroupId uint   `json:"groupId"`
	Ids     []uint `json:"ids"`
}

// Sort 调整分组内文件夹顺序（按传入 ids 顺序写入 sort）
func (a *Folder) Sort(c *gin.Context) {
	req := folderSortRequest{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	ids := uniqueUintIds(req.Ids)
	if req.GroupId == 0 || len(ids) == 0 || len(ids) > maxFoldersPerGroup {
		apiReturn.ErrorParamFomat(c, "groupId and ids are required")
		return
	}
	userInfo, _ := base.GetCurrentUserInfo(c)
	txErr := global.Db.Transaction(func(tx *gorm.DB) error {
		var folders []models.ItemIconFolder
		if err := tx.Where("user_id = ? AND group_id = ? AND id IN ?", userInfo.ID, req.GroupId, ids).Find(&folders).Error; err != nil {
			return err
		}
		if len(folders) != len(ids) {
			return errors.New("folder not found")
		}
		for i, id := range ids {
			if err := tx.Model(&models.ItemIconFolder{}).
				Where("id = ? AND user_id = ?", id, userInfo.ID).
				Update("sort", i+1).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if txErr != nil {
		if txErr.Error() == "folder not found" {
			apiReturn.ErrorDataNotFound(c)
			return
		}
		apiReturn.ErrorDatabase(c, txErr.Error())
		return
	}
	apiReturn.SuccessData(c, gin.H{"sorted": len(ids)})
}

type groupSortEntry struct {
	Type string `json:"type"`
	Id   uint   `json:"id"`
}

type groupSortGroup struct {
	GroupId uint             `json:"groupId"`
	Entries []groupSortEntry `json:"entries"`
}

type groupSortEntriesRequest struct {
	Groups []groupSortGroup `json:"groups"`
}

// SortGroupEntries 统一保存分组网格顺序（文件夹与站点混排，可同时跨组移动站点）：entries 顺序写入 sort 1..N
func (a *Folder) SortGroupEntries(c *gin.Context) {
	req := groupSortEntriesRequest{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	if len(req.Groups) == 0 || len(req.Groups) > 4 {
		apiReturn.ErrorParamFomat(c, "groups is required")
		return
	}
	userInfo, _ := base.GetCurrentUserInfo(c)
	txErr := global.Db.Transaction(func(tx *gorm.DB) error {
		for _, gr := range req.Groups {
			if gr.GroupId == 0 {
				return errors.New("invalid group")
			}
			if len(gr.Entries) > 3000 {
				return errors.New("too many entries")
			}
			var group models.ItemIconGroup
			if err := tx.Where("id = ? AND user_id = ?", gr.GroupId, userInfo.ID).First(&group).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return errors.New("group no access")
				}
				return err
			}
			seen := make(map[string]bool, len(gr.Entries))
			for i, ent := range gr.Entries {
				if ent.Id == 0 {
					continue
				}
				key := ent.Type + ":" + fmt.Sprint(ent.Id)
				if seen[key] {
					return errors.New("duplicate entry")
				}
				seen[key] = true
				switch ent.Type {
				case "folder":
					res := tx.Model(&models.ItemIconFolder{}).
						Where("id = ? AND user_id = ? AND group_id = ?", ent.Id, userInfo.ID, gr.GroupId).
						Update("sort", i+1)
					if res.Error != nil {
						return res.Error
					}
					if res.RowsAffected == 0 {
						return errors.New("folder not found")
					}
				case "item":
					res := tx.Model(&models.ItemIcon{}).
						Where("id = ? AND user_id = ?", ent.Id, userInfo.ID).
						Updates(map[string]interface{}{
							"item_icon_group_id": gr.GroupId,
							"folder_id":          0,
							"sort":               i + 1,
						})
					if res.Error != nil {
						return res.Error
					}
					if res.RowsAffected == 0 {
						return errors.New("item not found")
					}
				}
			}
		}
		return nil
	})
	if txErr != nil {
		switch txErr.Error() {
		case "group no access", "folder not found", "item not found":
			apiReturn.ErrorDataNotFound(c)
		case "duplicate entry", "invalid group", "too many entries":
			apiReturn.ErrorParamFomat(c, txErr.Error())
		default:
			apiReturn.ErrorDatabase(c, txErr.Error())
		}
		return
	}
	apiReturn.SuccessData(c, gin.H{"groups": len(req.Groups)})
}
