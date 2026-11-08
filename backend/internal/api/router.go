package api

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"istore-nvr/internal/service"
)

// SetupRouter 初始化 Gin HTTP 路由
func SetupRouter(
	db *gorm.DB,
	cs *service.CameraService,
	ss *service.StorageService,
	re *service.RecordEngine,
	se *service.StreamEngine,
) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	// 跨域支持，支持前后端分离开发调试
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	corsConfig.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	r.Use(cors.New(corsConfig))

	apiGroup := r.Group("/api")
	{
		// 1. 摄像头管理路由
		camHandler := NewCameraHandler(cs, re)
		apiGroup.GET("/cameras", camHandler.ListCameras)
		apiGroup.POST("/cameras", camHandler.AddCamera)
		apiGroup.GET("/cameras/:id", camHandler.GetCamera)
		apiGroup.PUT("/cameras/:id", camHandler.UpdateCamera)
		apiGroup.POST("/cameras/:id/refresh", camHandler.RefreshCamera)
		apiGroup.DELETE("/cameras/:id", camHandler.DeleteCamera)
		apiGroup.POST("/cameras/test", camHandler.TestConnection)
		apiGroup.GET("/cameras/subnets", camHandler.GetSubnets)
		apiGroup.POST("/cameras/scan", camHandler.ScanDevices)
		apiGroup.PUT("/cameras/:id/record", camHandler.ToggleCameraRecord)
		apiGroup.POST("/cameras/batch/record", camHandler.BatchRecord)
		apiGroup.POST("/cameras/batch/storage", camHandler.BatchStorage)
		apiGroup.POST("/cameras/batch/password", camHandler.BatchPassword)
		apiGroup.POST("/cameras/batch/ports", camHandler.BatchPorts)

		// 2. 存储管理路由 (含 SMB/CIFS 网络存储)
		storageHandler := NewStorageHandler(ss)
		apiGroup.GET("/storages", storageHandler.ListStorages)
		apiGroup.POST("/storages", storageHandler.AddStorage)
		apiGroup.PUT("/storages/:id", storageHandler.UpdateStorage)
		apiGroup.DELETE("/storages/:id", storageHandler.DeleteStorage)
		apiGroup.POST("/storages/:id/mount", storageHandler.MountSMB)

		// 3. 录像管理体系 (7大录像模式、6大回放模式、3大备份模式)
		recHandler := NewRecordHandler(db, re)
		apiGroup.GET("/record/global", recHandler.GetGlobalRecordSwitch)
		apiGroup.POST("/record/global", recHandler.SetGlobalRecordSwitch)
		apiGroup.GET("/record/query", recHandler.QueryRecordings)
		apiGroup.GET("/record/download/:id", recHandler.DownloadRecording)
		apiGroup.POST("/record/tag", recHandler.AddOrUpdateTag)
		apiGroup.GET("/record/tags", recHandler.GetTags)
		apiGroup.DELETE("/record/tag/:id", recHandler.DeleteTag)
		apiGroup.POST("/record/clip", recHandler.CreateClip)
		apiGroup.POST("/record/backup", recHandler.CreateBackup)
		apiGroup.GET("/record/backup/list", recHandler.GetBackupList)
		apiGroup.GET("/record/plans", recHandler.GetRecordPlans)
		apiGroup.POST("/record/plan", recHandler.SaveRecordPlan)
		apiGroup.POST("/record/manual/toggle", recHandler.ToggleManualRecord)
		apiGroup.GET("/record/logs", recHandler.GetRecordLogs)
		apiGroup.GET("/record/external/scan", recHandler.ScanExternalFiles)

		// 4. 实时流代理请求
		streamHandler := NewStreamHandler(se)
		apiGroup.GET("/stream/:id/request", streamHandler.RequestStream)
		apiGroup.POST("/stream/:id/release", streamHandler.ReleaseStream)

		// 5. 系统状态与真实监控指标
		sysHandler := NewSystemHandler(db, re, se)
		apiGroup.GET("/system/stats", sysHandler.GetStats)

		// 6. 监控布局与窗口绑定独立持久化配置 (独立于监控预览)
		layoutHandler := NewLayoutHandler(db)
		apiGroup.GET("/system/layout", layoutHandler.GetLayout)
		apiGroup.POST("/system/layout", layoutHandler.SaveLayout)
		apiGroup.POST("/system/layout/slot", layoutHandler.BindSlot)
		apiGroup.POST("/system/layout/fit-mode", layoutHandler.SetFitMode)
		apiGroup.POST("/system/layout/reset", layoutHandler.ResetLayout)

		// 7. 专业 VMS 系统设置全模块接口
		settingsHandler := NewSettingsHandler(db, re, se)
		apiGroup.GET("/settings/all", settingsHandler.GetAllSettings)
		apiGroup.POST("/settings/playback", settingsHandler.SavePlayback)
		apiGroup.POST("/settings/appearance", settingsHandler.SaveAppearance)
		apiGroup.GET("/settings/groups", settingsHandler.GetGroups)
		apiGroup.POST("/settings/groups", settingsHandler.SaveGroup)
		apiGroup.DELETE("/settings/groups/:id", settingsHandler.DeleteGroup)
		apiGroup.GET("/settings/alarms/rules", settingsHandler.GetAlarmRules)
		apiGroup.POST("/settings/alarms/rules", settingsHandler.SaveAlarmRule)
		apiGroup.DELETE("/settings/alarms/rules/:id", settingsHandler.DeleteAlarmRule)
		apiGroup.GET("/settings/alarms/history", settingsHandler.GetAlarmHistory)
		apiGroup.POST("/settings/alarms/clear", settingsHandler.ClearAlarmHistory)
		apiGroup.GET("/settings/notifications", settingsHandler.GetNotifications)
		apiGroup.POST("/settings/notifications", settingsHandler.SaveNotifications)
		apiGroup.POST("/settings/notifications/test", settingsHandler.TestNotification)
		apiGroup.GET("/settings/nodes", settingsHandler.GetNodes)
		apiGroup.GET("/settings/diagnostics/run", settingsHandler.RunDiagnostics)
		apiGroup.GET("/settings/logs", settingsHandler.GetLogs)
		apiGroup.GET("/settings/config/export", settingsHandler.ExportConfig)
		apiGroup.POST("/settings/config/import", settingsHandler.ImportConfig)
		apiGroup.POST("/settings/config/backup", settingsHandler.CreateBackupSnapshot)
		apiGroup.GET("/settings/config/backups", settingsHandler.ListBackupSnapshots)
		apiGroup.POST("/settings/config/restore/:id", settingsHandler.RestoreBackupSnapshot)
		apiGroup.POST("/settings/service/restart", settingsHandler.RestartService)
	}

	// 托管前端静态资源 (依次检查当前工作目录、可执行文件同级目录、/usr/share/nvr-manager/dist)
	distPath := "./dist"
	if _, err := os.Stat(distPath); os.IsNotExist(err) {
		candidates := []string{}
		if exe, err := os.Executable(); err == nil {
			candidates = append(candidates, filepath.Join(filepath.Dir(exe), "dist"))
		}
		candidates = append(candidates, "/usr/share/nvr-manager/dist")
		for _, cand := range candidates {
			if _, err := os.Stat(cand); err == nil {
				distPath = cand
				break
			}
		}
	}

	if _, err := os.Stat(distPath); err == nil {
		r.Static("/assets", filepath.Join(distPath, "assets"))
		r.StaticFile("/favicon.ico", filepath.Join(distPath, "favicon.ico"))
		r.NoRoute(func(c *gin.Context) {
			c.File(filepath.Join(distPath, "index.html"))
		})
	} else {
		r.GET("/", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"service": "OpenWrt NVR Backend API",
				"status":  "running",
				"version": "1.0.0",
			})
		})
	}

	return r
}
