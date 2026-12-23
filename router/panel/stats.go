package panel

import (
	"sun-panel/api/api_v1"
	"sun-panel/api/api_v1/middleware"

	"github.com/gin-gonic/gin"
)

func InitStats(router *gin.RouterGroup) {
	stats := api_v1.ApiGroupApp.ApiPanel.Stats

	r := router.Group("", middleware.LoginInterceptor)
	{
		r.POST("/panel/stats/overview", stats.Overview)
	}
}
