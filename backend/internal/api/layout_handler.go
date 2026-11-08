package api

import (
	"encoding/json"
	"net/http"
	"strings"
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

func getDefaultCustomLayouts() []model.CustomLayout {
	return []model.CustomLayout{
		{
			ID:        "custom_1",
			Name:      "1大5小 (主次模式)",
			GridCols:  12,
			GridRows:  12,
			IsDefault: true,
			UpdatedAt: time.Now().Format("2006-01-02 15:04:05"),
			Slots: []model.CustomLayoutSlot{
				{ID: "c1_s0", SlotIndex: 0, X: 0, Y: 0, W: 8, H: 8, StreamType: "main"},
				{ID: "c1_s1", SlotIndex: 1, X: 8, Y: 0, W: 4, H: 4, StreamType: "sub"},
				{ID: "c1_s2", SlotIndex: 2, X: 8, Y: 4, W: 4, H: 4, StreamType: "sub"},
				{ID: "c1_s3", SlotIndex: 3, X: 0, Y: 8, W: 4, H: 4, StreamType: "sub"},
				{ID: "c1_s4", SlotIndex: 4, X: 4, Y: 8, W: 4, H: 4, StreamType: "sub"},
				{ID: "c1_s5", SlotIndex: 5, X: 8, Y: 8, W: 4, H: 4, StreamType: "sub"},
			},
		},
		{
			ID:        "custom_2",
			Name:      "1大7小 (全景环绕)",
			GridCols:  12,
			GridRows:  12,
			IsDefault: true,
			UpdatedAt: time.Now().Format("2006-01-02 15:04:05"),
			Slots: []model.CustomLayoutSlot{
				{ID: "c2_s0", SlotIndex: 0, X: 0, Y: 0, W: 8, H: 8, StreamType: "main"},
				{ID: "c2_s1", SlotIndex: 1, X: 8, Y: 0, W: 4, H: 2, StreamType: "sub"},
				{ID: "c2_s2", SlotIndex: 2, X: 8, Y: 2, W: 4, H: 2, StreamType: "sub"},
				{ID: "c2_s3", SlotIndex: 3, X: 8, Y: 4, W: 4, H: 2, StreamType: "sub"},
				{ID: "c2_s4", SlotIndex: 4, X: 8, Y: 6, W: 4, H: 2, StreamType: "sub"},
				{ID: "c2_s5", SlotIndex: 5, X: 0, Y: 8, W: 4, H: 4, StreamType: "sub"},
				{ID: "c2_s6", SlotIndex: 6, X: 4, Y: 8, W: 4, H: 4, StreamType: "sub"},
				{ID: "c2_s7", SlotIndex: 7, X: 8, Y: 8, W: 4, H: 4, StreamType: "sub"},
			},
		},
		{
			ID:        "custom_3",
			Name:      "不对称双主屏 (2大2小)",
			GridCols:  12,
			GridRows:  12,
			IsDefault: true,
			UpdatedAt: time.Now().Format("2006-01-02 15:04:05"),
			Slots: []model.CustomLayoutSlot{
				{ID: "c3_s0", SlotIndex: 0, X: 0, Y: 0, W: 6, H: 8, StreamType: "main"},
				{ID: "c3_s1", SlotIndex: 1, X: 6, Y: 0, W: 6, H: 8, StreamType: "main"},
				{ID: "c3_s2", SlotIndex: 2, X: 0, Y: 8, W: 6, H: 4, StreamType: "sub"},
				{ID: "c3_s3", SlotIndex: 3, X: 6, Y: 8, W: 6, H: 4, StreamType: "sub"},
			},
		},
	}
}

// GetLayout 获取当前的监控布局与各模式的窗口绑定配置
func (h *LayoutHandler) GetLayout(c *gin.Context) {
	var conf model.LiveLayoutConfig
	if err := h.db.First(&conf).Error; err != nil {
		defaultCustoms := getDefaultCustomLayouts()
		customBytes, _ := json.Marshal(defaultCustoms)
		conf = model.LiveLayoutConfig{
			ActiveLayout:      "2x2",
			ActiveCount:       4,
			PresetsJSON:       `{"1x1":[],"2x2":[],"3x3":[],"4x4":[],"5x5":[],"6x6":[],"8x8":[]}`,
			CustomLayoutsJSON: string(customBytes),
			FitMode:           "contain",
			UpdatedAt:         time.Now(),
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

	var customLayouts []model.CustomLayout
	if conf.CustomLayoutsJSON != "" {
		_ = json.Unmarshal([]byte(conf.CustomLayoutsJSON), &customLayouts)
	}
	if len(customLayouts) == 0 {
		customLayouts = getDefaultCustomLayouts()
		customBytes, _ := json.Marshal(customLayouts)
		conf.CustomLayoutsJSON = string(customBytes)
		_ = h.db.Save(&conf).Error
	}

	fitMode := conf.FitMode
	if fitMode == "" {
		fitMode = "contain"
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"active_layout":  conf.ActiveLayout,
			"active_count":   conf.ActiveCount,
			"presets":        presets,
			"custom_layouts": customLayouts,
			"fit_mode":       fitMode,
			"updated_at":     conf.UpdatedAt,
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
			// check if activeLayout matches a custom layout
			foundCount := 4
			for _, cl := range req.CustomLayouts {
				if cl.ID == req.ActiveLayout {
					foundCount = len(cl.Slots)
					break
				}
			}
			req.ActiveCount = foundCount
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

	customBytes, err := json.Marshal(req.CustomLayouts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "序列化自定义布局失败"})
		return
	}

	fitMode := req.FitMode
	if fitMode == "" {
		fitMode = "contain"
	}

	var conf model.LiveLayoutConfig
	if err := h.db.First(&conf).Error; err != nil {
		conf = model.LiveLayoutConfig{
			ActiveLayout:      req.ActiveLayout,
			ActiveCount:       req.ActiveCount,
			PresetsJSON:       string(presetsBytes),
			CustomLayoutsJSON: string(customBytes),
			FitMode:           fitMode,
			UpdatedAt:         time.Now(),
		}
		if err := h.db.Create(&conf).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "保存布局配置失败: " + err.Error()})
			return
		}
	} else {
		conf.ActiveLayout = req.ActiveLayout
		conf.ActiveCount = req.ActiveCount
		conf.PresetsJSON = string(presetsBytes)
		conf.CustomLayoutsJSON = string(customBytes)
		conf.FitMode = fitMode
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
			"fit_mode":      conf.FitMode,
		},
	})
}

type BindSlotRequest struct {
	Layout     string `json:"layout"`      // 布局标识，例如 '2x2' 或 'custom_1'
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
		defaultCustoms := getDefaultCustomLayouts()
		customBytes, _ := json.Marshal(defaultCustoms)
		conf = model.LiveLayoutConfig{
			ActiveLayout:      "2x2",
			ActiveCount:       4,
			PresetsJSON:       `{"1x1":[],"2x2":[],"3x3":[],"4x4":[]}`,
			CustomLayoutsJSON: string(customBytes),
			FitMode:           "contain",
			UpdatedAt:         time.Now(),
		}
		_ = h.db.Create(&conf).Error
	}

	layoutKey := req.Layout
	if layoutKey == "" {
		layoutKey = conf.ActiveLayout
	}

	if req.StreamType == "" {
		req.StreamType = "main"
	}

	// 判断是否为自定义布局
	if strings.HasPrefix(layoutKey, "custom_") {
		var customLayouts []model.CustomLayout
		if conf.CustomLayoutsJSON != "" {
			_ = json.Unmarshal([]byte(conf.CustomLayoutsJSON), &customLayouts)
		}
		found := false
		for i, cl := range customLayouts {
			if cl.ID == layoutKey {
				found = true
				if req.SlotIndex >= 0 && req.SlotIndex < len(cl.Slots) {
					customLayouts[i].Slots[req.SlotIndex].CameraID = req.CameraID
					customLayouts[i].Slots[req.SlotIndex].StreamType = req.StreamType
				}
				customLayouts[i].UpdatedAt = time.Now().Format("2006-01-02 15:04:05")
				break
			}
		}
		if found {
			customBytes, _ := json.Marshal(customLayouts)
			conf.CustomLayoutsJSON = string(customBytes)
			conf.UpdatedAt = time.Now()
			_ = h.db.Save(&conf).Error
		}
	} else {
		// 标准网格布局
		var presets map[string][]model.LayoutSlotConfig
		if err := json.Unmarshal([]byte(conf.PresetsJSON), &presets); err != nil || presets == nil {
			presets = make(map[string][]model.LayoutSlotConfig)
		}

		currentSlots := presets[layoutKey]
		for len(currentSlots) <= req.SlotIndex {
			currentSlots = append(currentSlots, model.LayoutSlotConfig{
				SlotIndex:  len(currentSlots),
				CameraID:   nil,
				StreamType: "main",
			})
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
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "窗口绑定更新成功",
	})
}

type SetFitModeRequest struct {
	FitMode string `json:"fit_mode"` // 'contain' | 'cover'
}

// SetFitMode 快速切换画面显示比例模式 (等比留黑边 vs 裁剪填满)
func (h *LayoutHandler) SetFitMode(c *gin.Context) {
	var req SetFitModeRequest
	if err := c.ShouldBindJSON(&req); err != nil || (req.FitMode != "contain" && req.FitMode != "cover") {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误，fit_mode 必须为 contain 或 cover"})
		return
	}

	var conf model.LiveLayoutConfig
	if err := h.db.First(&conf).Error; err == nil {
		conf.FitMode = req.FitMode
		conf.UpdatedAt = time.Now()
		_ = h.db.Save(&conf).Error
	}

	c.JSON(http.StatusOK, gin.H{
		"code":     0,
		"message":  "画面填充模式已更新",
		"fit_mode": req.FitMode,
	})
}

// ResetLayout 恢复系统默认布局配置
func (h *LayoutHandler) ResetLayout(c *gin.Context) {
	defaultCustoms := getDefaultCustomLayouts()
	customBytes, _ := json.Marshal(defaultCustoms)

	var conf model.LiveLayoutConfig
	if err := h.db.First(&conf).Error; err == nil {
		conf.ActiveLayout = "2x2"
		conf.ActiveCount = 4
		conf.PresetsJSON = `{"1x1":[],"2x2":[],"3x3":[],"4x4":[],"5x5":[],"6x6":[],"8x8":[]}`
		conf.CustomLayoutsJSON = string(customBytes)
		conf.FitMode = "contain"
		conf.UpdatedAt = time.Now()
		_ = h.db.Save(&conf).Error
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "已恢复默认布局与预设设置",
	})
}
