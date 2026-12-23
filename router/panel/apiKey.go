package panel

import (
	"sun-panel/api/api_v1"
	"sun-panel/api/api_v1/middleware"

	"github.com/gin-gonic/gin"
)

func InitApiKey(router *gin.RouterGroup) {
	apiKey := api_v1.ApiGroupApp.ApiPanel.ApiKey

	r := router.Group("", middleware.LoginInterceptor)
	{
		r.POST("/panel/apiKey/list", apiKey.List)
		r.POST("/panel/apiKey/create", apiKey.Create)
		r.POST("/panel/apiKey/delete", apiKey.Delete)
		r.POST("/panel/apiKey/toggle", apiKey.Toggle)
	}
}
