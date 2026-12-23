package panel

import (
	"sun-panel/api/api_v1"
	"sun-panel/api/api_v1/middleware"

	"github.com/gin-gonic/gin"
)

func InitScene(router *gin.RouterGroup) {
	scene := api_v1.ApiGroupApp.ApiPanel.Scene

	r := router.Group("", middleware.LoginInterceptor)
	{
		r.POST("/panel/scene/list", scene.List)
		r.POST("/panel/scene/save", scene.Save)
		r.POST("/panel/scene/delete", scene.Delete)
		r.POST("/panel/scene/setVisible", scene.SetVisible)
	}
}
