package panel

import (
	"sun-panel/api/api_v1"
	"sun-panel/api/api_v1/middleware"

	"github.com/gin-gonic/gin"
)

func InitProbe(router *gin.RouterGroup) {
	probe := api_v1.ApiGroupApp.ApiPanel.Probe

	r := router.Group("", middleware.LoginInterceptor)
	{
		r.POST("/panel/probe/get", probe.Get)
		r.POST("/panel/probe/set", probe.Set)
		r.POST("/panel/probe/run", probe.Run)
		r.POST("/panel/probe/offline", probe.Offline)
	}
}
