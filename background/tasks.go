package background

import "sun-panel/global"

// Start 启动后台任务（站点存活探测 + 自动备份调度）
func Start() {
	if global.Logger != nil {
		global.Logger.Infof("background tasks starting (probe + auto backup)")
	}
	go probeLoop()
	go backupLoop()
}
