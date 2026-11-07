package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"istore-nvr/internal/model"
)

type LayoutHandler struct {
	db *gorm.DB
}

func NewLayoutHandler(db *gorm.DB) *LayoutHandler {
	return &LayoutHandler{db: db}
}

// GetLayout 获取当前的监控布局与各模式的窗口绑定配置
func (h *LayoutHandler) GetLayout(c *gin.Context) {
	var conf model.LiveLayoutConfig
	if err := h.db.First(&conf).Error; err != nil {
		// 若记录不存在则新建默认
		conf = model.LiveLayoutConfig{
			ActiveLayout: "2x2",
			ActiveCount:  4,
			PresetsJSON:  `{"1x1":[],"2x2":[],"3x3":[],"4x4":[]}`,
			UpdatedAt:    time.Now(),
		}
		_ = h.db.Create(&conf).Error
	}

	var presets map[string][]model.LayoutSlotConfig
	if err := json.Unmarshal([]byte(conf.PresetsJSON), &presets); err != nil || presets == nil {
		presets = map[string][]model.LayoutSlotConfig{
			"1x1": {},
			"2x2": {},
			"3x3": {},
			"4x4": {},
			"5x5": {},
			"6x6": {},
			"8x8": {},
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"active_layout": conf.ActiveLayout,
			"active_count":  conf.ActiveCount,
			"presets":       presets,
			"updated_at":    conf.UpdatedAt,
		},
	})
}

// SaveLayout 保存或更新监控布局与全部预设配置 (持久化到数据库)
func (h *LayoutHandler) SaveLayout(c *gin.Context) {
	var req model.LayoutSettingsPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数格式错误: " + err.Error()})
		return
	}

	if req.ActiveLayout == "" {
		req.ActiveLayout = "2x2"
	}
	if req.ActiveCount <= 0 {
		switch req.ActiveLayout {
		case "1x1":
			req.ActiveCount = 1
		case "2x2":
			req.ActiveCount = 4
		case "3x3":
			req.ActiveCount = 9
		case "4x4":
			req.ActiveCount = 16
		case "5x5":
			req.ActiveCount = 25
		case "6x6":
			req.ActiveCount = 36
		case "8x8":
			req.ActiveCount = 64
		default:
			req.ActiveCount = 4
		}
	}

	if req.Presets == nil {
		req.Presets = make(map[string][]model.LayoutSlotConfig)
	}

	presetsBytes, err := json.Marshal(req.Presets)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "序列化预设失败"})
		return
	}

	var conf model.LiveLayoutConfig
	if err := h.db.First(&conf).Error; err != nil {
		conf = model.LiveLayoutConfig{
			ActiveLayout: req.ActiveLayout,
			ActiveCount:  req.ActiveCount,
			PresetsJSON:  string(presetsBytes),
			UpdatedAt:    time.Now(),
		}
		if err := h.db.Create(&conf).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "保存布局配置失败: " + err.Error()})
			return
		}
	} else {
		conf.ActiveLayout = req.ActiveLayout
		conf.ActiveCount = req.ActiveCount
		conf.PresetsJSON = string(presetsBytes)
		conf.UpdatedAt = time.Now()
		if err := h.db.Save(&conf).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "更新布局配置失败: " + err.Error()})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "布局配置已成功持久化保存",
		"data": gin.H{
			"active_layout": conf.ActiveLayout,
			"active_count":  conf.ActiveCount,
		},
	})
}

type BindSlotRequest struct {
	Layout     string `json:"layout"`      // 布局标识，例如 '2x2'
	SlotIndex  int    `json:"slot_index"`  // 槽位索引
	CameraID   *uint  `json:"camera_id"`   // 摄像头ID，nil 表示解绑
	StreamType string `json:"stream_type"` // 码流 'main' 或 'sub'
}

// BindSlot 快捷绑定单个窗口与摄像头 (实时预览窗口加载摄像头时调用，实现单窗口即时绑定并持久化)
func (h *LayoutHandler) BindSlot(c *gin.Context) {
	var req BindSlotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数格式错误"})
		return
	}

	var conf model.LiveLayoutConfig
	if err := h.db.First(&conf).Error; err != nil {
		conf = model.LiveLayoutConfig{
			ActiveLayout: "2x2",
			ActiveCount:  4,
			PresetsJSON:  `{"1x1":[],"2x2":[],"3x3":[],"4x4":[]}`,
			UpdatedAt:    time.Now(),
		}
		_ = h.db.Create(&conf).Error
	}

	layoutKey := req.Layout
	if layoutKey == "" {
		layoutKey = conf.ActiveLayout
	}

	var presets map[string][]model.LayoutSlotConfig
	if err := json.Unmarshal([]byte(conf.PresetsJSON), &presets); err != nil || presets == nil {
		presets = make(map[string][]model.LayoutSlotConfig)
	}

	currentSlots := presets[layoutKey]
	// 确保数组长度覆盖到 slotIndex
	for len(currentSlots) <= req.SlotIndex {
		currentSlots = append(currentSlots, model.LayoutSlotConfig{
			SlotIndex:  len(currentSlots),
			CameraID:   nil,
			StreamType: "main",
		})
	}

	if req.StreamType == "" {
		req.StreamType = "main"
	}

	currentSlots[req.SlotIndex] = model.LayoutSlotConfig{
		SlotIndex:  req.SlotIndex,
		CameraID:   req.CameraID,
		StreamType: req.StreamType,
	}
	presets[layoutKey] = currentSlots

	presetsBytes, _ := json.Marshal(presets)
	conf.PresetsJSON = string(presetsBytes)
	conf.UpdatedAt = time.Now()
	_ = h.db.Save(&conf).Error

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "窗口绑定更新成功",
	})
}

// ResetLayout 恢复系统默认布局配置
func (h *LayoutHandler) ResetLayout(c *gin.Context) {
	var conf model.LiveLayoutConfig
	if err := h.db.First(&conf).Error; err == nil {
		conf.ActiveLayout = "2x2"
		conf.ActiveCount = 4
		conf.PresetsJSON = `{"1x1":[],"2x2":[],"3x3":[],"4x4":[],"5x5":[],"6x6":[],"8x8":[]}`
		conf.UpdatedAt = time.Now()
		_ = h.db.Save(&conf).Error
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "已恢复默认布局设置",
	})
}
