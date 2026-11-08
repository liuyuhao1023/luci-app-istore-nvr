package model

import "time"

// CameraGroup 摄像头分组模型
type CameraGroup struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name" gorm:"size:64;uniqueIndex;not null"`
	SortOrder   int       `json:"sort_order" gorm:"default:0"`
	Description string    `json:"description" gorm:"size:256"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// PlaybackConfig 视频播放与解码性能配置
type PlaybackConfig struct {
	ID                  uint      `json:"id" gorm:"primaryKey"`
	AutoPlay            bool      `json:"auto_play" gorm:"default:true"`
	DefaultMute         bool      `json:"default_mute" gorm:"default:true"`
	BufferStrategy      string    `json:"buffer_strategy" gorm:"size:32;default:'low_latency'"` // low_latency, balanced, smooth
	LowLatencyMode      bool      `json:"low_latency_mode" gorm:"default:true"`
	HardwareDecode      bool      `json:"hardware_decode" gorm:"default:true"`
	MultiGridSubStream  bool      `json:"multi_grid_sub_stream" gorm:"default:true"`
	FullscreenElevation bool      `json:"fullscreen_elevation" gorm:"default:true"`
	ConnectTimeoutSec   int       `json:"connect_timeout_sec" gorm:"default:8"`
	MaxRetryCount       int       `json:"max_retry_count" gorm:"default:3"`
	RetryIntervalSec    int       `json:"retry_interval_sec" gorm:"default:2"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// AlarmRule 告警规则配置模型
type AlarmRule struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	Name          string    `json:"name" gorm:"size:128;not null"`
	EventType     string    `json:"event_type" gorm:"size:64;not null"`        // offline, online, disk_low, record_error, service_error
	Severity      string    `json:"severity" gorm:"size:16;default:'warning'"` // info, warning, error, critical
	DurationSec   int       `json:"duration_sec" gorm:"default:0"`             // 持续时间判定 (秒)
	CooldownSec   int       `json:"cooldown_sec" gorm:"default:300"`           // 告警冷却时间 (秒)
	Enabled       bool      `json:"enabled" gorm:"default:true"`
	NotifyWechat  bool      `json:"notify_wechat" gorm:"default:true"`
	NotifyWebhook bool      `json:"notify_webhook" gorm:"default:true"`
	NotifyEmail   bool      `json:"notify_email" gorm:"default:false"`
	LockRecording bool      `json:"lock_recording" gorm:"default:false"`       // 告警联动：标记录像防清理
	UpdatedAt     time.Time `json:"updated_at"`
}

// NotificationConfig 通知渠道配置 (敏感凭证加密存储，对外脱敏)
type NotificationConfig struct {
	ID                    uint      `json:"id" gorm:"primaryKey"`
	WechatWebhookURL      string    `json:"wechat_webhook_url" gorm:"size:512"`
	WechatEnabled         bool      `json:"wechat_enabled" gorm:"default:false"`
	GenericWebhookURL     string    `json:"generic_webhook_url" gorm:"size:512"`
	GenericWebhookEnabled bool      `json:"generic_webhook_enabled" gorm:"default:false"`
	SmtpHost              string    `json:"smtp_host" gorm:"size:128"`
	SmtpPort              int       `json:"smtp_port" gorm:"default:465"`
	SmtpUser              string    `json:"smtp_user" gorm:"size:128"`
	SmtpPassEnc           string    `json:"-" gorm:"size:256"`
	SmtpFrom              string    `json:"smtp_from" gorm:"size:128"`
	SmtpTo                string    `json:"smtp_to" gorm:"size:256"`
	SmtpEnabled           bool      `json:"smtp_enabled" gorm:"default:false"`
	UpdatedAt             time.Time `json:"updated_at"`
}

// NotificationConfigDTO 外部传输对象，隐藏真实密码
type NotificationConfigDTO struct {
	NotificationConfig
	HasSmtpPassword bool `json:"has_smtp_password"`
}

// AppearanceConfig 外观与界面显示设置
type AppearanceConfig struct {
	ID             uint      `json:"id" gorm:"primaryKey"`
	Theme          string    `json:"theme" gorm:"size:16;default:'dark'"` // dark, light, auto
	GridGap        int       `json:"grid_gap" gorm:"default:3"`           // 像素间距: 2, 3, 4, 8
	GridDensity    string    `json:"grid_density" gorm:"size:16;default:'compact'"` // compact, standard, spacious
	ShowOSDTitle   bool      `json:"show_osd_title" gorm:"default:true"`
	DefaultFitMode string    `json:"default_fit_mode" gorm:"size:16;default:'contain'"` // contain, cover
	UpdatedAt      time.Time `json:"updated_at"`
}

// ConfigSnapshot 系统配置历史备份快照
type ConfigSnapshot struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	Name         string    `json:"name" gorm:"size:128;not null"`
	Version      string    `json:"version" gorm:"size:32;default:'1.0'"`
	Description  string    `json:"description" gorm:"size:256"`
	SnapshotJSON string    `json:"snapshot_json" gorm:"type:text"`
	CreatedAt    time.Time `json:"created_at"`
}
