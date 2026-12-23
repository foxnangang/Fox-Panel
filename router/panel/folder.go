package panel

import (
	"sun-panel/api/api_v1"
	"sun-panel/api/api_v1/middleware"

	"github.com/gin-gonic/gin"
)

func InitFolder(router *gin.RouterGroup) {
	folder := api_v1.ApiGroupApp.ApiPanel.Folder

	r := router.Group("", middleware.LoginInterceptor)
	{
		r.POST("/panel/folder/save", folder.Save)
		r.POST("/panel/folder/delete", folder.Delete)
		r.POST("/panel/folder/moveItems", folder.MoveItems)
		r.POST("/panel/folder/sort", folder.Sort)
		r.POST("/panel/group/sortEntries", folder.SortGroupEntries)
	}
}
