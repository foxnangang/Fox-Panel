package panel

import (
	"sun-panel/api/api_v1"
	"sun-panel/api/api_v1/middleware"

	"github.com/gin-gonic/gin"
)

func InitMusic(router *gin.RouterGroup) {
	music := api_v1.ApiGroupApp.ApiPanel.Music

	r := router.Group("", middleware.LoginInterceptor)
	{
		r.POST("/panel/music/list", music.List)
		r.POST("/panel/music/upload", music.Upload)
		r.POST("/panel/music/delete", music.Delete)
	}

	// 播放地址使用 HMAC 签名校验，不走请求头（<audio> 无法携带 token）
	router.GET("/music/:name", music.Stream)
	router.HEAD("/music/:name", music.Stream)
}
