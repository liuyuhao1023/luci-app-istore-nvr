package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"

	"istore-nvr/internal/adapter"
	"istore-nvr/internal/model"
	"istore-nvr/internal/utils"
)

// StreamTrafficStats 视频流上下行实时带宽数据模型 (额定输入带宽 160Mbps，支持最高16路输入)
type StreamTrafficStats struct {
	InboundMbps         float64 `json:"inbound_mbps"`          // 视频流输入实时带宽 (Mbps)
	OutboundMbps        float64 `json:"outbound_mbps"`         // 视频流输出实时带宽 (Mbps)
	MaxInboundMbps      float64 `json:"max_inbound_mbps"`      // 视频输入带宽额定上限 (160.0 Mbps)
	InboundUsagePct     float64 `json:"inbound_usage_pct"`     // 输入带宽利用率 (%)
	MaxChannels         int     `json:"max_channels"`          // 额定支持最高视频输入路数 (16 路)
	ActiveInputStreams  int     `json:"active_input_streams"`  // 当前活跃输入流数
	ActiveOutputStreams int     `json:"active_output_streams"` // 当前活跃输出流数 (读者客户端)
}

// StreamEngine 流媒体网关服务 (深度集成 MediaMTX 实现超低延迟 WebRTC/HLS 播放与流复用)
type StreamEngine struct {
	db          *gorm.DB
	mediaMTXCmd *exec.Cmd
	mu          sync.Mutex
	registered  map[string]bool
	httpClient  *http.Client

	// 视频流实时上下行流量监控
	trafficMu         sync.RWMutex
	trafficStats      StreamTrafficStats
	lastRxBytes       int64
	lastTxBytes       int64
	lastTrafficSample time.Time
}

func NewStreamEngine(db *gorm.DB) *StreamEngine {
	engine := &StreamEngine{
		db:         db,
		registered: make(map[string]bool),
		httpClient: &http.Client{Timeout: 5 * time.Second},
		trafficStats: StreamTrafficStats{
			MaxInboundMbps: 160.0,
			MaxChannels:    16,
		},
	}

	// 启动并守护 MediaMTX 进程
	go engine.ensureMediaMTX()
	// 启动视频流上下行实时带宽采集
	go engine.trafficMonitorLoop()

	return engine
}

// Close 停止并清理流媒体子进程
func (e *StreamEngine) Close() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.mediaMTXCmd != nil && e.mediaMTXCmd.Process != nil {
		_ = e.mediaMTXCmd.Process.Kill()
	}
	_ = os.Remove("/var/run/mediamtx.pid")
}

// ensureMediaMTX 确保 MediaMTX 正在后台运行
func (e *StreamEngine) ensureMediaMTX() {
	if runtime.GOOS != "linux" {
		log.Println("[StreamEngine] 非 Linux 平台，跳过本地 MediaMTX 启动")
		return
	}

	// 动态查找 mediamtx 可执行文件：依次搜索 PATH、当前程序目录、/usr/bin
	binPath := ""
	if p, err := exec.LookPath("mediamtx"); err == nil {
		binPath = p
	} else if exe, err := os.Executable(); err == nil {
		candidate := filepath.Join(filepath.Dir(exe), "mediamtx")
		if _, err := os.Stat(candidate); err == nil {
			binPath = candidate
		}
	}
	if binPath == "" {
		if _, err := os.Stat("/usr/bin/mediamtx"); err == nil {
			binPath = "/usr/bin/mediamtx"
		}
	}

	if binPath == "" {
		log.Println("[StreamEngine] 警告: 未找到 mediamtx 可执行文件，流媒体服务无法启动")
		return
	}

	confPath := "/tmp/mediamtx.yml"

	// 动态枚举全网卡及 OpenWrt 局域网所有非回环 IPv4
	var additionalHosts []string
	if out, err := exec.Command("uci", "-q", "get", "network.lan.ipaddr").Output(); err == nil {
		t := strings.TrimSpace(string(out))
		if t != "" {
			additionalHosts = append(additionalHosts, t)
		}
	}
	if ifaces, err := net.Interfaces(); err == nil {
		for _, iface := range ifaces {
			if iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagUp == 0 {
				continue
			}
			if addrs, err := iface.Addrs(); err == nil {
				for _, addr := range addrs {
					if ipNet, ok := addr.(*net.IPNet); ok && !ipNet.IP.IsLoopback() {
						if ip4 := ipNet.IP.To4(); ip4 != nil {
							ipStr := ip4.String()
							exists := false
							for _, h := range additionalHosts {
								if h == ipStr {
									exists = true
									break
								}
							}
							if !exists {
								additionalHosts = append(additionalHosts, ipStr)
							}
						}
					}
				}
			}
		}
	}
	if len(additionalHosts) == 0 {
		additionalHosts = []string{"127.0.0.1"}
	}
	hostsYaml := ""
	for _, h := range additionalHosts {
		hostsYaml += fmt.Sprintf("  - %s\n", h)
	}

	// 生成基础配置 (开启 API, WebRTC, HLS, RTSP)
	confContent := fmt.Sprintf(`logLevel: info
logDestinations: [stdout]
writeQueueSize: 8192

api: yes
apiAddress: 127.0.0.1:9997

rtsp: yes
rtspAddress: :8554
protocols: [tcp]

webrtc: yes
webrtcAddress: :8889
webrtcEncryption: no
webrtcIPsFromInterfaces: yes
webrtcAdditionalHosts:
%s

hls: yes
hlsAddress: :8888
hlsAlwaysRemux: yes
hlsVariant: lowLatency
hlsSegmentCount: 7
hlsSegmentDuration: 1s
hlsPartDuration: 200ms
hlsSegmentMaxSize: 50M
hlsMuxerCloseAfter: 0s

rtmp: no
srt: no

paths:
  all:
    name: ~^.*$
    rtspTransport: tcp
    rtspAnyPort: yes
`, hostsYaml)
	_ = os.WriteFile(confPath, []byte(confContent), 0644)

	// 若存在旧 pid，安全清理该进程，严禁使用 killall 影响容器
	if pidBytes, err := os.ReadFile("/var/run/mediamtx.pid"); err == nil {
		if oldPid, err := strconv.Atoi(strings.TrimSpace(string(pidBytes))); err == nil && oldPid > 0 {
			// 校验进程名称是否为 mediamtx，防止 PID 复用导致误杀宿主/容器内其他进程
			if commBytes, err := os.ReadFile(fmt.Sprintf("/proc/%d/comm", oldPid)); err == nil {
				if strings.Contains(strings.TrimSpace(string(commBytes)), "mediamtx") {
					if proc, err := os.FindProcess(oldPid); err == nil {
						_ = proc.Kill()
					}
				}
			}
		}
		_ = os.Remove("/var/run/mediamtx.pid")
		time.Sleep(200 * time.Millisecond)
	}

	log.Printf("[StreamEngine] 正在启动 MediaMTX: %s", binPath)
	cmd := exec.Command(binPath, confPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		log.Printf("[StreamEngine] 启动 MediaMTX 失败: %v", err)
		return
	}

	if cmd.Process != nil {
		_ = os.WriteFile("/var/run/mediamtx.pid", []byte(strconv.Itoa(cmd.Process.Pid)), 0644)
	}

	e.mu.Lock()
	e.mediaMTXCmd = cmd
	e.mu.Unlock()

	// 等待并同步当前数据库已有的所有在线摄像头
	time.Sleep(2 * time.Second)
	e.syncAllCamerasToMediaMTX()
}

// MediaMTXPathConfig 对应 MediaMTX REST API 的 Path 格式
type MediaMTXPathConfig struct {
	Source         string `json:"source"`
	SourceOnDemand bool   `json:"sourceOnDemand"`
	RTSPTransport  string `json:"rtspTransport"`
	RTSPAnyPort    bool   `json:"rtspAnyPort"`
}

// RequestStream 请求单路摄像头实时播放流信息
func (e *StreamEngine) RequestStream(cameraID uint, streamType string, clientHost string) (map[string]interface{}, error) {
	if streamType != "main" && streamType != "sub" {
		streamType = "main" // 默认主码流，超清画质
	}

	var cam model.Camera
	if err := e.db.First(&cam, cameraID).Error; err != nil {
		return nil, fmt.Errorf("摄像头 ID=%d 不存在", cameraID)
	}

	rawPass, _ := utils.DecryptPassword(cam.PasswordEnc)
	adp := adapter.GetAdapter(cam.Brand)
	expectedMain, expectedSub := adp.BuildStreamURLs(&cam, rawPass)
	if strings.Contains(cam.MainStreamURL, ":password@") || cam.MainStreamURL == "" ||
		strings.Contains(cam.SubStreamURL, ":password@") || cam.SubStreamURL == "" ||
		cam.MainStreamURL != expectedMain {
		cam.MainStreamURL = expectedMain
		cam.SubStreamURL = expectedSub
		_ = e.db.Model(&cam).Updates(map[string]interface{}{
			"main_stream_url": expectedMain,
			"sub_stream_url":  expectedSub,
		})
	}
	var rtspURL string
	if streamType == "main" {
		rtspURL = cam.MainStreamURL
	} else {
		rtspURL = cam.SubStreamURL
	}

	pathName := fmt.Sprintf("cam_%d_%s", cameraID, streamType)

	// 注册到 MediaMTX
	if err := e.registerPathToMediaMTX(pathName, rtspURL); err != nil {
		log.Printf("[StreamEngine] 注册流路径 %s 失败: %v", pathName, err)
	}

	if clientHost == "" {
		// 动态获取本机首选物理/局域网 IP
		if ifaces, err := net.Interfaces(); err == nil {
			for _, iface := range ifaces {
				if iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagUp == 0 {
					continue
				}
				if addrs, err := iface.Addrs(); err == nil {
					for _, addr := range addrs {
						if ipNet, ok := addr.(*net.IPNet); ok && !ipNet.IP.IsLoopback() {
							if ip4 := ipNet.IP.To4(); ip4 != nil && clientHost == "" {
								clientHost = ip4.String()
								break
							}
						}
					}
				}
				if clientHost != "" {
					break
				}
			}
		}
		if clientHost == "" {
			clientHost = "127.0.0.1"
		}
	}

	// 返回前端 WebRTC 与 HLS 播放信息
	return map[string]interface{}{
		"camera_id":   cameraID,
		"is_online":   cam.IsOnline,
		"stream_type": streamType,
		"path_name":   pathName,
		"whep_url":    fmt.Sprintf("http://%s:8889/%s/whep", clientHost, pathName),
		"hls_url":     fmt.Sprintf("http://%s:8888/%s/index.m3u8", clientHost, pathName),
		"iframe_url":  fmt.Sprintf("http://%s:8889/%s/?autoplay=true&muted=true&controls=false", clientHost, pathName),
	}, nil
}

// ReleaseStream 客户端关闭画面时释放引用
func (e *StreamEngine) ReleaseStream(cameraID uint, streamType string) {
	// MediaMTX 支持 sourceOnDemand，无客户端请求时自动断开拉流
}

// registerPathToMediaMTX 向 MediaMTX API 动态添加流路径
func (e *StreamEngine) registerPathToMediaMTX(pathName, rtspSource string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	config := MediaMTXPathConfig{
		Source:         rtspSource,
		SourceOnDemand: false, // 核心优化：iStoreOS 常驻后台拉流！MediaMTX 24小时保持 RTSP 连通，杜绝首屏打开时按需拉流握手延迟与 404
		RTSPTransport:  "tcp",
		RTSPAnyPort:    true,
	}

	bodyBytes, err := json.Marshal(config)
	if err != nil {
		return err
	}

	// 尝试 add
	apiURL := fmt.Sprintf("http://127.0.0.1:9997/v3/config/paths/add/%s", pathName)
	resp, err := e.httpClient.Post(apiURL, "application/json", bytes.NewReader(bodyBytes))
	if err == nil && (resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusCreated) {
		_ = resp.Body.Close()
		e.registered[pathName] = true
		log.Printf("[StreamEngine] 成功注册流媒体路径: %s -> %s", pathName, rtspSource)
		return nil
	}

	if resp != nil {
		respBody, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		// 如果已存在，使用 replace API 替换更新该路径源
		if resp.StatusCode == http.StatusBadRequest && bytes.Contains(respBody, []byte("already")) {
			replaceURL := fmt.Sprintf("http://127.0.0.1:9997/v3/config/paths/replace/%s", pathName)
			replaceResp, replaceErr := e.httpClient.Post(replaceURL, "application/json", bytes.NewReader(bodyBytes))
			if replaceErr == nil && (replaceResp.StatusCode == http.StatusOK || replaceResp.StatusCode == http.StatusCreated) {
				_ = replaceResp.Body.Close()
				e.registered[pathName] = true
				log.Printf("[StreamEngine] 成功更新流媒体路径: %s -> %s", pathName, rtspSource)
				return nil
			}
			if replaceResp != nil {
				_ = replaceResp.Body.Close()
			}
			e.registered[pathName] = true
			return nil
		}
		return fmt.Errorf("API 响应码: %d, 内容: %s", resp.StatusCode, string(respBody))
	}

	return err
}

// syncAllCamerasToMediaMTX 将当前数据库中所有摄像头预注册到 MediaMTX
func (e *StreamEngine) syncAllCamerasToMediaMTX() {
	var cameras []model.Camera
	if err := e.db.Find(&cameras).Error; err != nil {
		return
	}

	for _, cam := range cameras {
		rawPass, _ := utils.DecryptPassword(cam.PasswordEnc)
		if strings.Contains(cam.MainStreamURL, ":password@") || cam.MainStreamURL == "" ||
			strings.Contains(cam.SubStreamURL, ":password@") || cam.SubStreamURL == "" {
			adp := adapter.GetAdapter(cam.Brand)
			mURL, sURL := adp.BuildStreamURLs(&cam, rawPass)
			cam.MainStreamURL = mURL
			cam.SubStreamURL = sURL
			_ = e.db.Model(&cam).Updates(map[string]interface{}{
				"main_stream_url": mURL,
				"sub_stream_url":  sURL,
			})
		}
		mainURL := cam.MainStreamURL
		subURL := cam.SubStreamURL

		_ = e.registerPathToMediaMTX(fmt.Sprintf("cam_%d_main", cam.ID), mainURL)
		_ = e.registerPathToMediaMTX(fmt.Sprintf("cam_%d_sub", cam.ID), subURL)
	}
}

// RegisterCamera 将单台摄像头的流路径动态更新到 MediaMTX
func (e *StreamEngine) RegisterCamera(cam *model.Camera) {
	if cam == nil {
		return
	}
	rawPass, _ := utils.DecryptPassword(cam.PasswordEnc)
	if strings.Contains(cam.MainStreamURL, ":password@") || cam.MainStreamURL == "" ||
		strings.Contains(cam.SubStreamURL, ":password@") || cam.SubStreamURL == "" {
		adp := adapter.GetAdapter(cam.Brand)
		mURL, sURL := adp.BuildStreamURLs(cam, rawPass)
		cam.MainStreamURL = mURL
		cam.SubStreamURL = sURL
		_ = e.db.Model(cam).Updates(map[string]interface{}{
			"main_stream_url": mURL,
			"sub_stream_url":  sURL,
		})
	}
	mainURL := cam.MainStreamURL
	subURL := cam.SubStreamURL

	_ = e.registerPathToMediaMTX(fmt.Sprintf("cam_%d_main", cam.ID), mainURL)
	_ = e.registerPathToMediaMTX(fmt.Sprintf("cam_%d_sub", cam.ID), subURL)
}

// UnregisterCamera 从 MediaMTX 注销离线或已删除摄像头的流路径
func (e *StreamEngine) UnregisterCamera(cam *model.Camera) {
	if cam == nil {
		return
	}
	e.deletePathFromMediaMTX(fmt.Sprintf("cam_%d_main", cam.ID))
	e.deletePathFromMediaMTX(fmt.Sprintf("cam_%d_sub", cam.ID))
}

func (e *StreamEngine) deletePathFromMediaMTX(pathName string) {
	e.mu.Lock()
	delete(e.registered, pathName)
	e.mu.Unlock()

	delURL := fmt.Sprintf("http://127.0.0.1:9997/v3/config/paths/delete/%s", pathName)
	req, err := http.NewRequest(http.MethodDelete, delURL, nil)
	if err == nil {
		resp, _ := e.httpClient.Do(req)
		if resp != nil {
			_ = resp.Body.Close()
		}
	}
}

// trafficMonitorLoop 周期性采样 MediaMTX 视频流上下行真实吞吐量
func (e *StreamEngine) trafficMonitorLoop() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		e.sampleTraffic()
	}
}

func (e *StreamEngine) sampleTraffic() {
	resp, err := e.httpClient.Get("http://127.0.0.1:9997/v3/paths/list")
	if err != nil {
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return
	}

	var res struct {
		Items []struct {
			Ready         bool  `json:"ready"`
			BytesReceived int64 `json:"bytesReceived"`
			BytesSent     int64 `json:"bytesSent"`
			Readers       []any `json:"readers"`
		} `json:"items"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return
	}

	var totalRx, totalTx int64
	readyCnt := 0
	readerCnt := 0

	for _, item := range res.Items {
		totalRx += item.BytesReceived
		totalTx += item.BytesSent
		if item.Ready {
			readyCnt++
		}
		readerCnt += len(item.Readers)
	}

	now := time.Now()

	e.trafficMu.Lock()
	defer e.trafficMu.Unlock()

	if !e.lastTrafficSample.IsZero() {
		dt := now.Sub(e.lastTrafficSample).Seconds()
		if dt >= 0.5 {
			rxDiff := totalRx - e.lastRxBytes
			txDiff := totalTx - e.lastTxBytes

			if rxDiff < 0 {
				rxDiff = 0
			}
			if txDiff < 0 {
				txDiff = 0
			}

			instantRxMbps := float64(rxDiff*8) / (dt * 1000000.0)
			instantTxMbps := float64(txDiff*8) / (dt * 1000000.0)

			if e.trafficStats.InboundMbps > 0 {
				e.trafficStats.InboundMbps = 0.7*instantRxMbps + 0.3*e.trafficStats.InboundMbps
			} else {
				e.trafficStats.InboundMbps = instantRxMbps
			}

			if e.trafficStats.OutboundMbps > 0 {
				e.trafficStats.OutboundMbps = 0.7*instantTxMbps + 0.3*e.trafficStats.OutboundMbps
			} else {
				e.trafficStats.OutboundMbps = instantTxMbps
			}

			e.trafficStats.InboundMbps = math.Round(e.trafficStats.InboundMbps*100) / 100
			e.trafficStats.OutboundMbps = math.Round(e.trafficStats.OutboundMbps*100) / 100

			e.trafficStats.MaxInboundMbps = 160.0
			e.trafficStats.MaxChannels = 16
			e.trafficStats.ActiveInputStreams = readyCnt
			e.trafficStats.ActiveOutputStreams = readerCnt

			if e.trafficStats.MaxInboundMbps > 0 {
				usage := (e.trafficStats.InboundMbps / e.trafficStats.MaxInboundMbps) * 100.0
				e.trafficStats.InboundUsagePct = math.Round(usage*10) / 10
			}
		}
	} else {
		e.trafficStats.MaxInboundMbps = 160.0
		e.trafficStats.MaxChannels = 16
		e.trafficStats.ActiveInputStreams = readyCnt
		e.trafficStats.ActiveOutputStreams = readerCnt
	}

	e.lastRxBytes = totalRx
	e.lastTxBytes = totalTx
	e.lastTrafficSample = now
}

// GetTrafficStats 获取当前视频流上下行吞吐量统计
func (e *StreamEngine) GetTrafficStats() StreamTrafficStats {
	e.trafficMu.RLock()
	defer e.trafficMu.RUnlock()
	return e.trafficStats
}
