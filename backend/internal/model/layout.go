package model

import "time"

// LiveLayoutConfig 监控画面布局与窗口绑定配置模型
type LiveLayoutConfig struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	ActiveLayout string    `json:"active_layout" gorm:"size:16;default:'2x2'"` // '1x1', '2x2', '3x3', '4x4'
	ActiveCount  int       `json:"active_count" gorm:"default:4"`            // 1, 4, 9, 16
	PresetsJSON  string    `json:"presets_json" gorm:"type:text"`            // 各布局独立记忆的窗口绑定 JSON (格式: map[string][]SlotConfig)
	UpdatedAt    time.Time `json:"updated_at"`
}

// LayoutSlotConfig 单个监控窗口与摄像头的绑定配置
type LayoutSlotConfig struct {
	SlotIndex  int    `json:"slot_index"`            // 窗口序号 (0 起始)
	CameraID   *uint  `json:"camera_id"`             // 绑定的摄像头ID，nil 表示空闲窗口
	StreamType string `json:"stream_type,omitempty"` // 码流类型: 'main' 或 'sub'，默认 'main'
}

// LayoutSettingsPayload 布局设置保存与交互结构体
type LayoutSettingsPayload struct {
	ActiveLayout string                        `json:"active_layout"` // 当前激活的布局 '1x1' | '2x2' | '3x3' | '4x4'
	ActiveCount  int                           `json:"active_count"`  // 当前激活的窗口数量
	Presets      map[string][]LayoutSlotConfig `json:"presets"`       // 各布局预设窗口绑定
}
