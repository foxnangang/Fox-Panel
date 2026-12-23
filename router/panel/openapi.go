package panel

import (
	"sun-panel/api/api_v1"
	"sun-panel/api/api_v1/middleware"

	"github.com/gin-gonic/gin"
)

// InitOpenApi 开放接口：使用个人 API Key（Bearer）访问，按 scope 控制读写
func InitOpenApi(router *gin.RouterGroup) {
	openApi := api_v1.ApiGroupApp.ApiPanel.OpenApi
	itemIcon := api_v1.ApiGroupApp.ApiPanel.ItemIcon

	r := router.Group("/open", middleware.ApiKeyInterceptor)
	{
		r.GET("/manifest", openApi.Manifest)

		read := r.Group("", middleware.RequireApiScope("read"))
		{
			read.GET("/groups", openApi.Groups)
			read.GET("/items", openApi.Items)
			read.GET("/stats", openApi.Stats)
			read.GET("/scenes", openApi.Scenes)
		}

		write := r.Group("", middleware.RequireApiScope("write"))
		{
			write.POST("/items", openApi.CreateItem)
			write.POST("/items/update", openApi.UpdateItem)
			write.POST("/items/delete", openApi.DeleteItems)
		}

		backup := r.Group("", middleware.RequireApiScope("backup"))
		{
			backup.GET("/backup/export", itemIcon.ExportBackupZip)
			backup.POST("/backup/import", itemIcon.ImportBackupZip)
		}
	}
}
