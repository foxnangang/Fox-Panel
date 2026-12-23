package panel

import "github.com/gin-gonic/gin"

func Init(routerGroup *gin.RouterGroup) {
	InitItemIcon(routerGroup)
	InitUserConfig(routerGroup)
	InitUsersRouter(routerGroup)
	InitItemIconGroup(routerGroup)
	InitMusic(routerGroup)
	InitScene(routerGroup)
	InitStats(routerGroup)
	InitProbe(routerGroup)
	InitApiKey(routerGroup)
	InitBackupJob(routerGroup)
	InitOpenApi(routerGroup)
	InitFolder(routerGroup)
}
