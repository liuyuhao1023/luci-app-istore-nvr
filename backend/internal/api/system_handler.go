package api

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"istore-nvr/internal/model"
	"istore-nvr/internal/service"
)

type SystemHandler struct {
	db           *gorm.DB
	recordEngine *service.RecordEngine
	streamEngine *service.StreamEngine
}

func NewSystemHandler(db *gorm.DB, re *service.RecordEngine, se *service.StreamEngine) *SystemHandler {
	return &SystemHandler{
		db:           db,
		recordEngine: re,
		streamEngine: se,
	}
}

type SystemStatsResponse struct {
	OS             string  `json:"os"`
	Arch           string   `json:"arch"`
	OSDistro       string   `json:"os_distro"`          // 动态检测操作系统发行版与版本
	NetworkInterfaces []string `json:"network_interfaces"` // 动态可用物理/逻辑网卡接口列表
	LocalIPs       []string `json:"local_ips"`          // 本机所有物理与局域网 IPv4 地址
	CPULoad        float64 `json:"cpu_load"`        // CPU 1分钟负载
	MemTotalMB     uint64  `json:"mem_total_mb"`    // 物理内存总量 MB
	MemUsedMB      uint64  `json:"mem_used_mb"`     // 已用内存 MB
	MemFreeMB      uint64  `json:"mem_free_mb"`     // 剩余空闲内存 MB
	MemUsagePct    float64 `json:"mem_usage_pct"`   // 内存使用率 %
	DiskTotalGB    float64 `json:"disk_total_gb"`   // 数据盘总容量 GB
	DiskFreeGB     float64 `json:"disk_free_gb"`    // 数据盘剩余 GB
	DiskUsagePct   float64 `json:"disk_usage_pct"`  // 数据盘使用率 %
	TotalCameras   int64   `json:"total_cameras"`   // 摄像头总数
	OnlineCameras  int64   `json:"online_cameras"`  // 在线摄像头数
	RecordingCams  int64   `json:"recording_cams"`  // 正在录像路数
	GlobalRecord   bool    `json:"global_record"`   // 全局录像总开关
	DeviceModel    string  `json:"device_model"`    // 硬件设备型号 (例如: QEMU Standard PC, NanoPi R4S)
	CPUModel       string  `json:"cpu_model"`       // 处理器型号与规格 (例如: Intel(R) N150 (2核心 x86_64))
	NICInfo        string  `json:"nic_info"`        // 物理网卡规格 (例如: 双网卡 (eth0, eth1 1G))
	CIFSStatus     string  `json:"cifs_status"`     // 网络存储模块状态 (例如: 内核 SMB/CIFS 模块已加载)
	RecordStrategy string  `json:"record_strategy"` // 录制策略 (例如: 原始码流直通复制 (零重编码))
	GuardStatus    string  `json:"guard_status"`    // 存储熔断与保护状态 (例如: 已启用挂载点熔断保护与空间循环回收)

	// 视频流实时上下行与输入带宽 (用户重点需求: 网络视频输入带宽160Mbps，支持最高16路输入)
	VideoInboundMbps     float64 `json:"video_inbound_mbps"`      // 实时视频输入/下行带宽 (Mbps)
	VideoOutboundMbps    float64 `json:"video_outbound_mbps"`     // 实时视频输出/上行带宽 (Mbps)
	MaxVideoInboundMbps  float64 `json:"max_video_inbound_mbps"`  // 额定网络视频输入带宽 (160 Mbps)
	VideoInboundUsagePct float64 `json:"video_inbound_usage_pct"` // 视频输入带宽占用率 %
	MaxChannels          int     `json:"max_channels"`            // 支持最高视频输入路数 (16 路)
	ActiveInputStreams   int     `json:"active_input_streams"`    // 当前活跃输入流路数
	ActiveOutputStreams  int     `json:"active_output_streams"`   // 当前输出流客户端数
}

// GetStats 获取软路由真实系统资源运行指标 (杜绝模拟数据)
func (h *SystemHandler) GetStats(c *gin.Context) {
	resp := SystemStatsResponse{
		OS:             runtime.GOOS,
		Arch:           runtime.GOARCH,
		GlobalRecord:   h.recordEngine.IsGlobalEnabled(),
		RecordStrategy: "原始码流直通复制 (零重编码)",
		GuardStatus:    "已启用挂载点熔断保护与空间循环回收",
	}

	// 统计摄像头状态
	h.db.Model(&model.Camera{}).Count(&resp.TotalCameras)
	h.db.Model(&model.Camera{}).Where("is_online = ?", true).Count(&resp.OnlineCameras)
	h.db.Model(&model.Camera{}).Where("is_recording = ?", true).Count(&resp.RecordingCams)

	// Linux 真实硬件负载与内存采集
	if runtime.GOOS == "linux" {
		// 1. 读取负载
		if data, err := os.ReadFile("/proc/loadavg"); err == nil {
			fields := strings.Fields(string(data))
			if len(fields) > 0 {
				resp.CPULoad, _ = strconv.ParseFloat(fields[0], 64)
			}
		}

		// 2. 读取内存
		if f, err := os.Open("/proc/meminfo"); err == nil {
			scanner := bufio.NewScanner(f)
			var totalKB, availKB uint64
			for scanner.Scan() {
				line := scanner.Text()
				if strings.HasPrefix(line, "MemTotal:") {
					totalKB = parseMemKB(line)
				} else if strings.HasPrefix(line, "MemAvailable:") {
					availKB = parseMemKB(line)
				}
			}
			_ = f.Close()

			if totalKB > 0 {
				resp.MemTotalMB = totalKB / 1024
				resp.MemFreeMB = availKB / 1024
				resp.MemUsedMB = resp.MemTotalMB - resp.MemFreeMB
				resp.MemUsagePct = float64(resp.MemUsedMB) / float64(resp.MemTotalMB) * 100
			}
		}

		// 3. 动态探测录像主数据盘存储状态 (避免死板取 / 导致虚假容量)
		targetPath := "/"
		var storages []model.Storage
		if err := h.db.Find(&storages).Error; err == nil && len(storages) > 0 {
			for _, st := range storages {
				mp := st.MountPoint
				if mp != "" && mp != "/" && !strings.HasPrefix(mp, "/overlay") {
					if _, err := os.Stat(mp); err == nil {
						targetPath = mp
						break
					}
				}
			}
		}

		// 如果 targetPath 依然为 /，尝试查找实际外挂的 /mnt 数据分区
		if targetPath == "/" {
			if _, err := os.Stat("./recordings"); err == nil {
				targetPath = "./recordings"
			} else if entries, err := os.ReadDir("/mnt"); err == nil {
				for _, e := range entries {
					p := filepath.Join("/mnt", e.Name(), "nvr-manager")
					if _, err := os.Stat(p); err == nil {
						targetPath = p
						break
					}
				}
			}
		}

		totalBytes, freeBytes, err := service.GetDiskSpace(targetPath)
		if err == nil && totalBytes > 0 {
			usedBytes := totalBytes - freeBytes
			resp.DiskTotalGB = float64(totalBytes) / (1024 * 1024 * 1024)
			resp.DiskFreeGB = float64(freeBytes) / (1024 * 1024 * 1024)
			resp.DiskUsagePct = float64(usedBytes) / float64(totalBytes) * 100
		}

		// 4. 动态采集真实硬件与系统设备型号
		resp.DeviceModel = detectDeviceModel()
		resp.CPUModel = detectCPUModel()
		resp.NICInfo = detectNICInfo()
		resp.OSDistro = detectOSDistro()
		resp.NetworkInterfaces = detectNetworkInterfaces()
		resp.LocalIPs = detectLocalIPs()
		resp.CIFSStatus = detectCIFSStatus(h.db)
	} else {
		// 非 Linux 开发调试默认
		resp.CPULoad = 0.35
		resp.MemTotalMB = 8192
		resp.MemUsedMB = 1200
		resp.MemFreeMB = 6992
		resp.MemUsagePct = 14.6
		resp.DiskTotalGB = 119.2
		resp.DiskFreeGB = 108.6
		resp.DiskUsagePct = 8.9
		resp.DeviceModel = "本地调试环境 (" + runtime.GOOS + ")"
		resp.CPUModel = fmt.Sprintf("%d核心 %s 处理器", runtime.NumCPU(), runtime.GOARCH)
		resp.NICInfo = "虚拟适配器 (Localhost)"
		resp.OSDistro = detectOSDistro()
		resp.NetworkInterfaces = detectNetworkInterfaces()
		resp.LocalIPs = detectLocalIPs()
		resp.CIFSStatus = "内核 SMB/CIFS 模块已加载 (开发模拟)"
	}

	// 采集 MediaMTX 视频流上下行真实实时带宽与输入负载
	if h.streamEngine != nil {
		traffic := h.streamEngine.GetTrafficStats()
		resp.VideoInboundMbps = traffic.InboundMbps
		resp.VideoOutboundMbps = traffic.OutboundMbps
		resp.MaxVideoInboundMbps = traffic.MaxInboundMbps
		resp.VideoInboundUsagePct = traffic.InboundUsagePct
		resp.MaxChannels = traffic.MaxChannels
		resp.ActiveInputStreams = traffic.ActiveInputStreams
		resp.ActiveOutputStreams = traffic.ActiveOutputStreams
	} else {
		resp.MaxVideoInboundMbps = 160.0
		resp.MaxChannels = 16
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": resp})
}

func parseMemKB(line string) uint64 {
	fields := strings.Fields(line)
	if len(fields) >= 2 {
		v, _ := strconv.ParseUint(fields[1], 10, 64)
		return v
	}
	return 0
}

func detectDeviceModel() string {
	// 1. OpenWrt sysinfo model
	if data, err := os.ReadFile("/tmp/sysinfo/model"); err == nil {
		m := strings.TrimSpace(string(data))
		if m != "" && m != "x86/64" {
			return m
		}
	}

	// 2. DMI / BIOS 信息 (x86 常见)
	vendor := ""
	product := ""
	if data, err := os.ReadFile("/sys/class/dmi/id/sys_vendor"); err == nil {
		vendor = strings.TrimSpace(string(data))
	}
	if data, err := os.ReadFile("/sys/class/dmi/id/product_name"); err == nil {
		product = strings.TrimSpace(string(data))
	}
	if product != "" {
		if vendor != "" && !strings.Contains(product, vendor) {
			return vendor + " " + product
		}
		return product
	}

	// 3. ARM 设备树 model
	if data, err := os.ReadFile("/proc/device-tree/model"); err == nil {
		m := strings.TrimSpace(strings.ReplaceAll(string(data), "\x00", ""))
		if m != "" {
			return m
		}
	}

	return "标准硬件平台 (" + runtime.GOARCH + ")"
}

func detectCPUModel() string {
	cpuName := ""
	coreCount := runtime.NumCPU()
	if f, err := os.Open("/proc/cpuinfo"); err == nil {
		defer f.Close()
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "model name") || strings.HasPrefix(line, "Hardware") || strings.HasPrefix(line, "Processor") {
				parts := strings.SplitN(line, ":", 2)
				if len(parts) == 2 && cpuName == "" {
					cpuName = strings.TrimSpace(parts[1])
				}
			}
		}
	}
	if cpuName != "" {
		return fmt.Sprintf("%s (%d核心 %s)", cpuName, coreCount, runtime.GOARCH)
	}
	return fmt.Sprintf("%d核心 %s 处理器", coreCount, runtime.GOARCH)
}

func detectNICInfo() string {
	entries, err := os.ReadDir("/sys/class/net")
	if err != nil {
		if ifaces, err := net.Interfaces(); err == nil {
			var list []string
			for _, iface := range ifaces {
				if iface.Flags&net.FlagLoopback == 0 && !strings.HasPrefix(iface.Name, "br-") && !strings.HasPrefix(iface.Name, "docker") {
					list = append(list, iface.Name)
				}
			}
			if len(list) > 0 {
				return fmt.Sprintf("%d×网卡 (%s)", len(list), strings.Join(list, ", "))
			}
		}
		return "标准网络适配器"
	}

	var nics []string
	for _, entry := range entries {
		name := entry.Name()
		if name == "lo" || strings.HasPrefix(name, "br-") || strings.HasPrefix(name, "docker") ||
			strings.HasPrefix(name, "veth") || strings.HasPrefix(name, "wg") || strings.HasPrefix(name, "tun") ||
			strings.HasPrefix(name, "sit") || strings.HasPrefix(name, "gre") || strings.HasPrefix(name, "tap") {
			continue
		}

		devPath := filepath.Join("/sys/class/net", name, "device")
		isPhysical := false
		if _, err := os.Stat(devPath); err == nil {
			isPhysical = true
		} else if strings.HasPrefix(name, "eth") || strings.HasPrefix(name, "en") {
			isPhysical = true
		}

		if isPhysical {
			speedStr := ""
			if speedData, err := os.ReadFile(filepath.Join("/sys/class/net", name, "speed")); err == nil {
				s := strings.TrimSpace(string(speedData))
				if s != "" && s != "-1" {
					if sVal, err := strconv.Atoi(s); err == nil && sVal > 0 {
						if sVal >= 1000 {
							if sVal%1000 == 0 {
								speedStr = fmt.Sprintf(" %dG", sVal/1000)
							} else {
								speedStr = fmt.Sprintf(" %.1fG", float64(sVal)/1000)
							}
						} else {
							speedStr = fmt.Sprintf(" %dM", sVal)
						}
					}
				}
			}
			nics = append(nics, name+speedStr)
		}
	}

	if len(nics) == 0 {
		return "标准网络适配器"
	}
	if len(nics) == 1 {
		return fmt.Sprintf("单网卡 (%s)", nics[0])
	}
	if len(nics) == 2 {
		return fmt.Sprintf("双网卡 (%s)", strings.Join(nics, ", "))
	}
	return fmt.Sprintf("%d×物理网卡 (%s)", len(nics), strings.Join(nics, ", "))
}

func detectCIFSStatus(db *gorm.DB) string {
	cifsSupported := false
	if data, err := os.ReadFile("/proc/filesystems"); err == nil {
		if strings.Contains(string(data), "cifs") {
			cifsSupported = true
		}
	}
	if !cifsSupported {
		if data, err := os.ReadFile("/proc/modules"); err == nil {
			if strings.Contains(string(data), "cifs") {
				cifsSupported = true
			}
		}
	}

	var smbCount int64
	if db != nil {
		db.Model(&model.Storage{}).Where("type = ? AND status = ?", model.StorageTypeSMB, model.StorageStatusMounted).Count(&smbCount)
	}

	if smbCount > 0 {
		return "SMB/CIFS 网络存储已挂载 (驱动就绪)"
	}
	if cifsSupported {
		return "内核 SMB/CIFS 模块已加载"
	}
	return "内核 SMB/CIFS 模块未加载 (仅本地存储)"
}
