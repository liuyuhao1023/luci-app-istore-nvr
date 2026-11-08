package model

import "time"

// LiveLayoutConfig 监控画面布局与窗口绑定配置模型
type LiveLayoutConfig struct {
	ID                uint      `json:"id" gorm:"primaryKey"`
	ActiveLayout      string    `json:"active_layout" gorm:"size:64;default:'2x2'"` // '1x1', '2x2', '3x3', '4x4', 'custom_xxx'
	ActiveCount       int       `json:"active_count" gorm:"default:4"`              // 1, 4, 9, 16, etc.
	PresetsJSON       string    `json:"presets_json" gorm:"type:text"`              // 标准布局独立记忆 map[string][]LayoutSlotConfig
	CustomLayoutsJSON string    `json:"custom_layouts_json" gorm:"type:text"`       // 自定义布局列表 []CustomLayout
	FitMode           string    `json:"fit_mode" gorm:"size:16;default:'contain'"`  // 'contain' (等比留黑边) 或 'cover' (裁剪填满无黑边)
	UpdatedAt         time.Time `json:"updated_at"`
}

// LayoutSlotConfig 单个标准监控窗口与摄像头的绑定配置
type LayoutSlotConfig struct {
	SlotIndex  int    `json:"slot_index"`            // 窗口序号 (0 起始)
	CameraID   *uint  `json:"camera_id"`             // 绑定的摄像头ID，nil 表示空闲窗口
	StreamType string `json:"stream_type,omitempty"` // 码流类型: 'main' 或 'sub'，默认 'main'
}

// CustomLayoutSlot 自定义布局中的单个窗口几何与设备绑定配置
type CustomLayoutSlot struct {
	ID         string `json:"id"`                    // 窗口唯一 ID
	SlotIndex  int    `json:"slot_index"`            // 编号 (0 起始)
	X          int    `json:"x"`                     // 0-11 列起点 (12列网格系统)
	Y          int    `json:"y"`                     // 0-11 行起点 (12行网格系统)
	W          int    `json:"w"`                     // 1-12 跨度列宽
	H          int    `json:"h"`                     // 1-12 跨度行高
	CameraID   *uint  `json:"camera_id"`             // 绑定的摄像头ID，nil 表示空闲窗口
	StreamType string `json:"stream_type,omitempty"` // 'main' | 'sub'
}

// CustomLayout 自定义监控画面布局配置项
type CustomLayout struct {
	ID        string             `json:"id"`         // 布局唯一标识，如 "custom_1"
	Name      string             `json:"name"`       // 布局名称，如 "1大5小 (主次模式)"
	GridCols  int                `json:"grid_cols"`  // 默认 12
	GridRows  int                `json:"grid_rows"`  // 默认 12
	Slots     []CustomLayoutSlot `json:"slots"`      // 窗口槽位
	IsDefault bool               `json:"is_default"` // 是否系统预设或默认
	UpdatedAt string             `json:"updated_at"`
}

// LayoutSettingsPayload 布局设置保存与交互结构体
type LayoutSettingsPayload struct {
	ActiveLayout  string                        `json:"active_layout"`
	ActiveCount   int                           `json:"active_count"`
	Presets       map[string][]LayoutSlotConfig `json:"presets"`
	CustomLayouts []CustomLayout                `json:"custom_layouts"`
	FitMode       string                        `json:"fit_mode"`
}
