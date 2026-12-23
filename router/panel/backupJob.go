package panel

import (
	"sun-panel/api/api_v1"
	"sun-panel/api/api_v1/middleware"

	"github.com/gin-gonic/gin"
)

func InitBackupJob(router *gin.RouterGroup) {
	job := api_v1.ApiGroupApp.ApiPanel.BackupJob

	r := router.Group("", middleware.LoginInterceptor)
	{
		r.POST("/panel/backupJob/get", job.Get)
		r.POST("/panel/backupJob/setConfig", job.SetConfig)
		r.POST("/panel/backupJob/run", job.Run)
		r.POST("/panel/backupJob/download", job.Download)
		r.POST("/panel/backupJob/delete", job.Delete)
	}
}
