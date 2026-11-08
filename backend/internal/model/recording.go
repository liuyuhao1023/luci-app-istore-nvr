package model

import "time"

// RecordingIndex 录像片段索引模型
type RecordingIndex struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	CameraID    uint      `json:"camera_id" gorm:"index;not null"`             // 对应摄像头ID
	StorageID   uint      `json:"storage_id" gorm:"index;not null"`            // 对应存储设备ID
	FilePath    string    `json:"file_path" gorm:"size:512;not null;uniqueIndex"` // 文件相对存储根目录的路径，例如: recordings/1/2026/09/24/rec_1_20260924_180000.mp4
	Format      string    `json:"format" gorm:"size:16;default:'mp4'"`         // mp4 / ts
	VideoCodec  string    `json:"video_codec" gorm:"size:32"`                  // H.264 / H.265
	StartTime   time.Time `json:"start_time" gorm:"index;not null"`            // 片段开始时间
	EndTime     time.Time `json:"end_time" gorm:"index;not null"`              // 片段结束时间
	DurationSec int       `json:"duration_sec"`                                // 实际录像时长 (秒)
	SizeBytes   int64     `json:"size_bytes"`                                  // 文件字节大小
	IsProtected bool      `json:"is_protected" gorm:"default:false"`           // 是否防清理锁定

	// 录像模式与回放检索支持 (涵盖手动、定时、事件、动测、报警等模式)
	RecordMode  string    `json:"record_mode" gorm:"size:32;default:'continuous'"` // manual, scheduled, event, motion, alarm, motion_or_alarm, motion_and_alarm, continuous
	EventType   string    `json:"event_type" gorm:"size:32;default:'normal'"`      // normal, motion, alarm, human, custom, clip
	Tags        string    `json:"tags" gorm:"size:256"`                           // 录像片段标签 (逗号分隔，如 "重点,排查")
	Notes       string    `json:"notes" gorm:"size:512"`                          // 备注
	IsClip      bool      `json:"is_clip" gorm:"default:false"`                   // 是否为用户剪辑备份片段

	CreatedAt   time.Time `json:"created_at"`
}

// RecordingTag 录像标签模型 (支持标签回放模式)
type RecordingTag struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	RecordID  uint      `json:"record_id" gorm:"index;not null"`
	TagName   string    `json:"tag_name" gorm:"size:64;not null"`
	Color     string    `json:"color" gorm:"size:16;default:'#3b82f6'"`
	Notes     string    `json:"notes" gorm:"size:256"`
	CreatedAt time.Time `json:"created_at"`
}

// RecordingSchedule 通道录像计划与模式模板 (支持定时录像 7x24h 排期)
type RecordingSchedule struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	CameraID  uint      `json:"camera_id" gorm:"uniqueIndex;not null"`
	Mode      string    `json:"mode" gorm:"size:32;default:'continuous'"` // 7种模式之一
	PreSec    int       `json:"pre_sec" gorm:"default:5"`                // 预录时间(秒)
	PostSec   int       `json:"post_sec" gorm:"default:15"`              // 延录时间(秒)
	PlanJSON  string    `json:"plan_json" gorm:"type:text"`              // 7天定时时段配置
	UpdatedAt time.Time `json:"updated_at"`
}

// RecordingBackupTask 录像备份任务模型 (支持常规备份、事件备份、录像剪辑备份)
type RecordingBackupTask struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	Type       string    `json:"type" gorm:"size:32"` // regular (常规备份), event (事件备份), clip (录像剪辑备份)
	CameraID   uint      `json:"camera_id"`
	CameraName string    `json:"camera_name" gorm:"size:128"`
	StartTime  time.Time `json:"start_time"`
	EndTime    time.Time `json:"end_time"`
	EventType  string    `json:"event_type" gorm:"size:32"`
	FileName   string    `json:"file_name" gorm:"size:256"`
	FilePath   string    `json:"file_path" gorm:"size:512"`
	SizeBytes  int64     `json:"size_bytes"`
	Status     string    `json:"status" gorm:"size:32"` // completed, processing, failed
	Notes      string    `json:"notes" gorm:"size:512"`
	CreatedAt  time.Time `json:"created_at"`
}

// SystemConfig 系统全局配置
type SystemConfig struct {
	ID                  uint   `json:"id" gorm:"primaryKey"`
	GlobalRecordEnabled bool   `json:"global_record_enabled" gorm:"default:true"` // 全局录像功能总开关
	ServerPort          int    `json:"server_port" gorm:"default:8080"`           // Web管理后台HTTP端口
	RTSPListenPort      int    `json:"rtsp_listen_port" gorm:"default:8554"`      // 流代理RTSP端口
	WebRTCPort          int    `json:"webrtc_port" gorm:"default:8889"`           // WebRTC播放端口
	AutoCleanCron       string `json:"auto_clean_cron" gorm:"default:'0 3 * * *'"` // 存储清理执行周期
}

// AlertEvent 系统告警与历史事件
type AlertEvent struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Level     string    `json:"level" gorm:"size:16"`    // info, warning, error, critical
	Source    string    `json:"source" gorm:"size:64"`   // camera, storage, system, record
	SourceID  uint      `json:"source_id"`               // 关联源对象ID
	Message   string    `json:"message" gorm:"size:512"` // 告警消息
	CreatedAt time.Time `json:"created_at" gorm:"index"`
}
