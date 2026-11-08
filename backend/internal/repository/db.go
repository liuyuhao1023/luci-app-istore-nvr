package repository

import (
	"log"
	"os"
	"path/filepath"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"istore-nvr/internal/model"
	"istore-nvr/internal/utils"
)

var DB *gorm.DB

// InitDB 初始化 SQLite 数据库与数据表
func InitDB(dbPath string) (*gorm.DB, error) {
	if dbPath == "" {
		// 默认优先使用挂载数据盘，若本地开发则使用当前目录 data/nvr.db
		dbPath = "data/nvr.db"
	}

	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	db, err := gorm.Open(sqlite.Open(dbPath+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, err
	}

	// 自动迁移所有数据模型
	if err := db.AutoMigrate(
		&model.Camera{},
		&model.Storage{},
		&model.RecordingIndex{},
		&model.RecordingTag{},
		&model.RecordingSchedule{},
		&model.RecordingBackupTask{},
		&model.SystemConfig{},
		&model.AlertEvent{},
		&model.User{},
		&model.LiveLayoutConfig{},
		&model.CameraGroup{},
		&model.PlaybackConfig{},
		&model.AlarmRule{},
		&model.NotificationConfig{},
		&model.AppearanceConfig{},
		&model.ConfigSnapshot{},
	); err != nil {
		return nil, err
	}

	DB = db
	seedDefaultData(db)

	return db, nil
}

// seedDefaultData 初始化系统默认配置和默认存储
func seedDefaultData(db *gorm.DB) {
	// 1. 初始化系统全局配置
	var confCount int64
	db.Model(&model.SystemConfig{}).Count(&confCount)
	if confCount == 0 {
		defaultConf := model.SystemConfig{
			GlobalRecordEnabled: true,
			ServerPort:          8080,
			RTSPListenPort:      8554,
			WebRTCPort:          8889,
			AutoCleanCron:       "0 3 * * *",
		}
		db.Create(&defaultConf)
		log.Println("[DB] 初始化默认系统全局配置完成")
	}

	// 2. 初始化默认存储
	var storageCount int64
	db.Model(&model.Storage{}).Count(&storageCount)
	if storageCount == 0 {
		mountPoint := "./recordings"

		defaultStorage := model.Storage{
			Name:                  "本地主存储",
			Type:                  model.StorageTypeLocal,
			MountPoint:            mountPoint,
			Status:                model.StorageStatusMounted,
			AlertThresholdPercent: 90,
			AutoCleanEnabled:      true,
			MinRetentionDays:      3,
		}
		db.Create(&defaultStorage)
		log.Println("[DB] 初始化默认本地存储位置完成:", mountPoint)
	}

	// 3. 初始化默认管理员账号 admin / admin123
	var userCount int64
	db.Model(&model.User{}).Count(&userCount)
	if userCount == 0 {
		hashedPass, _ := utils.EncryptPassword("admin123")
		adminUser := model.User{
			Username: "admin",
			Password: hashedPass,
			Role:     model.RoleAdmin,
		}
		db.Create(&adminUser)
		log.Println("[DB] 初始化默认管理员账号完成: admin")
	}

	// 4. 初始化默认监控布局配置 (默认 2×2 四分屏，空闲窗口待绑定)
	var layoutCount int64
	db.Model(&model.LiveLayoutConfig{}).Count(&layoutCount)
	if layoutCount == 0 {
		defaultLayout := model.LiveLayoutConfig{
			ActiveLayout: "2x2",
			ActiveCount:  4,
			PresetsJSON:  `{"1x1":[],"2x2":[],"3x3":[],"4x4":[],"5x5":[],"6x6":[],"8x8":[]}`,
			FitMode:      "contain",
		}
		db.Create(&defaultLayout)
		log.Println("[DB] 初始化默认监控布局配置完成: 2×2")
	}

	// 5. 初始化默认摄像头分组
	var groupCount int64
	db.Model(&model.CameraGroup{}).Count(&groupCount)
	if groupCount == 0 {
		defaultGroups := []model.CameraGroup{
			{Name: "默认分组", SortOrder: 0, Description: "系统初始摄像头默认分组"},
			{Name: "出入口监控", SortOrder: 1, Description: "大门及主要进出通道"},
			{Name: "室内办公区", SortOrder: 2, Description: "大厅与各办公工位区域"},
			{Name: "机房核心区", SortOrder: 3, Description: "核心服务器与网络设备间"},
		}
		for _, g := range defaultGroups {
			db.Create(&g)
		}
		log.Println("[DB] 初始化默认摄像头分组完成")
	}

	// 6. 初始化默认播放性能配置
	var playConfCount int64
	db.Model(&model.PlaybackConfig{}).Count(&playConfCount)
	if playConfCount == 0 {
		defaultPlay := model.PlaybackConfig{
			AutoPlay:            true,
			DefaultMute:         true,
			BufferStrategy:      "low_latency",
			LowLatencyMode:      true,
			HardwareDecode:      true,
			MultiGridSubStream:  true,
			FullscreenElevation: true,
			ConnectTimeoutSec:   8,
			MaxRetryCount:       3,
			RetryIntervalSec:    2,
		}
		db.Create(&defaultPlay)
		log.Println("[DB] 初始化默认播放性能配置完成")
	}

	// 7. 初始化基础告警规则
	var alarmRuleCount int64
	db.Model(&model.AlarmRule{}).Count(&alarmRuleCount)
	if alarmRuleCount == 0 {
		defaultRules := []model.AlarmRule{
			{
				Name:          "摄像头离线报警",
				EventType:     "offline",
				Severity:      "error",
				DurationSec:   15,
				CooldownSec:   300,
				Enabled:       true,
				NotifyWechat:  true,
				NotifyWebhook: true,
			},
			{
				Name:          "摄像头连接恢复通知",
				EventType:     "online",
				Severity:      "info",
				DurationSec:   0,
				CooldownSec:   60,
				Enabled:       true,
				NotifyWechat:  false,
				NotifyWebhook: true,
			},
			{
				Name:          "存储磁盘容量告警 (>=90%)",
				EventType:     "disk_low",
				Severity:      "warning",
				DurationSec:   60,
				CooldownSec:   1800,
				Enabled:       true,
				NotifyWechat:  true,
				NotifyWebhook: true,
			},
			{
				Name:          "录像服务写入异常",
				EventType:     "record_error",
				Severity:      "critical",
				DurationSec:   30,
				CooldownSec:   600,
				Enabled:       true,
				NotifyWechat:  true,
				NotifyWebhook: true,
				LockRecording: true,
			},
		}
		for _, r := range defaultRules {
			db.Create(&r)
		}
		log.Println("[DB] 初始化基础告警规则完成")
	}

	// 8. 初始化默认外观设置
	var appCount int64
	db.Model(&model.AppearanceConfig{}).Count(&appCount)
	if appCount == 0 {
		defaultApp := model.AppearanceConfig{
			Theme:          "dark",
			GridGap:        3,
			GridDensity:    "compact",
			ShowOSDTitle:   true,
			DefaultFitMode: "contain",
		}
		db.Create(&defaultApp)
		log.Println("[DB] 初始化默认外观设置完成")
	}

	// 9. 初始化默认通知设置
	var notifyCount int64
	db.Model(&model.NotificationConfig{}).Count(&notifyCount)
	if notifyCount == 0 {
		defaultNotify := model.NotificationConfig{
			SmtpPort: 465,
		}
		db.Create(&defaultNotify)
		log.Println("[DB] 初始化通知渠道配置表完成")
	}
}
