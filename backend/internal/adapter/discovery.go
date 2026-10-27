package adapter

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// LocalSubnet 本地网卡接口及网段信息
type LocalSubnet struct {
	Interface string `json:"interface"`
	IP        string `json:"ip"`
	Subnet    string `json:"subnet"`
	Broadcast string `json:"broadcast"`
}

// GetLocalSubnets 动态获取本机所有活跃物理/局域网接口的网段与广播地址
func GetLocalSubnets() []LocalSubnet {
	var list []LocalSubnet
	ifaces, err := net.Interfaces()
	if err != nil {
		return list
	}

	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		name := iface.Name
		if strings.HasPrefix(name, "docker") || strings.HasPrefix(name, "veth") || strings.HasPrefix(name, "lo") {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok || ipNet.IP == nil {
				continue
			}
			ip4 := ipNet.IP.To4()
			if ip4 == nil || ip4.IsLoopback() {
				continue
			}

			mask := ipNet.Mask
			bcast := make(net.IP, len(ip4))
			for i := 0; i < len(ip4); i++ {
				bcast[i] = ip4[i] | ^mask[i]
			}

			networkIP := ip4.Mask(mask)
			ones, _ := mask.Size()
			cidr := fmt.Sprintf("%s/%d", networkIP.String(), ones)

			list = append(list, LocalSubnet{
				Interface: name,
				IP:        ip4.String(),
				Subnet:    cidr,
				Broadcast: bcast.String(),
			})
		}
	}
	return list
}

// DiscoveryEngine 跨网段与本网段摄像头发现引擎
type DiscoveryEngine struct{}

func NewDiscoveryEngine() *DiscoveryEngine {
	return &DiscoveryEngine{}
}

// ONVIF WS-Discovery Probe SOAP 模板
const wsDiscoveryProbeXML = `<?xml version="1.0" encoding="utf-8"?>
<Envelope xmlns:tds="http://www.onvif.org/ver10/device/wsdl" xmlns="http://www.w3.org/2003/05/soap-envelope">
  <Header xmlns:wsa="http://schemas.xmlsoap.org/ws/2004/08/addressing">
    <wsa:MessageID>uuid:84ede3de-7dec-11d0-c360-f01234567890</wsa:MessageID>
    <wsa:To>urn:schemas-xmlsoap-org:ws:2005/04/discovery</wsa:To>
    <wsa:Action>http://schemas.xmlsoap.org/ws/2005/04/discovery/Probe</wsa:Action>
  </Header>
  <Body>
    <Probe xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns="http://schemas.xmlsoap.org/ws/2005/04/discovery">
      <Types>tds:Device</Types>
    </Probe>
  </Body>
</Envelope>`

// ProbeMulticast 多接口并发执行 ONVIF 组播 (239.255.255.250) 与定向广播探测
func (d *DiscoveryEngine) ProbeMulticast(timeoutSec int) ([]DiscoveredDevice, error) {
	if timeoutSec <= 0 {
		timeoutSec = 2
	}

	subnets := GetLocalSubnets()
	results := make(map[string]DiscoveredDevice)
	var mu sync.Mutex
	var wg sync.WaitGroup

	multicastAddr, _ := net.ResolveUDPAddr("udp4", "239.255.255.250:3702")
	selfIPs := make(map[string]bool)
	for _, s := range subnets {
		selfIPs[s.IP] = true
	}
	arpTable := getArpTable()

	for _, sub := range subnets {
		wg.Add(1)
		go func(s LocalSubnet) {
			defer wg.Done()
			localAddr, err := net.ResolveUDPAddr("udp4", net.JoinHostPort(s.IP, "0"))
			if err != nil {
				return
			}
			conn, err := net.ListenUDP("udp4", localAddr)
			if err != nil {
				return
			}
			defer conn.Close()

			_ = conn.SetDeadline(time.Now().Add(time.Duration(timeoutSec) * time.Second))

			// 同时向组播与定向广播地址发包，彻底穿透跨网卡与非标准组播交换机
			if multicastAddr != nil {
				_, _ = conn.WriteTo([]byte(wsDiscoveryProbeXML), multicastAddr)
			}
			if s.Broadcast != "" {
				if bcastAddr, err := net.ResolveUDPAddr("udp4", net.JoinHostPort(s.Broadcast, "3702")); err == nil {
					_, _ = conn.WriteTo([]byte(wsDiscoveryProbeXML), bcastAddr)
				}
			}

			buf := make([]byte, 8192)
			for {
				n, src, err := conn.ReadFrom(buf)
				if err != nil {
					break // 超时正常退出
				}

				ipStr := src.(*net.UDPAddr).IP.String()
				if selfIPs[ipStr] {
					continue
				}

				dev := parseWSDiscoveryResponse(buf[:n], ipStr, "onvif_multicast")
				if dev != nil {
					dev.Subnet = s.Subnet
					if mac, ok := arpTable[dev.IP]; ok {
						dev.MAC = mac
					}
					// 自动检查是否开放非标准 RTSP 端口 (如 5552~5565, 8554 等)
					foundCustom := false
					for p := 5552; p <= 5565; p++ {
						if isTCPPortOpen(dev.IP, p, 100*time.Millisecond) {
							dev.RTSPPort = p
							dev.Port = p
							foundCustom = true
							break
						}
					}
					if !foundCustom && isTCPPortOpen(dev.IP, 8554, 100*time.Millisecond) {
						dev.RTSPPort = 8554
						dev.Port = 8554
					}
					mu.Lock()
					results[dev.IP] = *dev
					mu.Unlock()
				}
			}
		}(sub)
	}

	wg.Wait()

	var list []DiscoveredDevice
	for _, dev := range results {
		list = append(list, dev)
	}
	return list, nil
}

// 常用监控摄像头服务端口: 554(RTSP), 5552~5565(多路自定义RTSP端口池), 80(HTTP), 8000(海康SDK/HTTP), 37777(大华), 8080(HTTP), 8899(ONVIF), 88(HTTP), 8554(RTSP), 9101(中维), 34567(雄迈)
var commonCameraPorts = []int{
	554,
	5552, 5553, 5554, 5555, 5556, 5557, 5558, 5559, 5560, 5561, 5562, 5563, 5564, 5565,
	80, 8000, 37777, 8080, 8899, 88, 8554, 9101, 34567,
}

// ScanSubnets 极速并发扫描指定网段 (CIDR 或 IP范围)，自动展开所有本机网段并探测摄像头
func (d *DiscoveryEngine) ScanSubnets(ctx context.Context, cidrList []string, concurrency int) ([]DiscoveredDevice, error) {
	if concurrency <= 0 {
		concurrency = 100 // 高并发，确保 /24 网段 1~2 秒内完成
	}

	localSubs := GetLocalSubnets()
	selfIPs := make(map[string]bool)
	for _, s := range localSubs {
		selfIPs[s.IP] = true
	}

	// 自动识别 "all", "所有网段" 或空列表 -> 自动填充所有网卡网段
	if len(cidrList) == 0 {
		for _, s := range localSubs {
			cidrList = append(cidrList, s.Subnet)
		}
	} else {
		var expanded []string
		for _, item := range cidrList {
			trimmed := strings.TrimSpace(item)
			if strings.EqualFold(trimmed, "all") || trimmed == "所有网段" || trimmed == "本机全部网段" {
				for _, s := range localSubs {
					expanded = append(expanded, s.Subnet)
				}
			} else if trimmed != "" {
				expanded = append(expanded, trimmed)
			}
		}
		cidrList = expanded
	}

	var targetIPs []string
	seenIP := make(map[string]bool)
	ipToSubnet := make(map[string]string)

	for _, item := range cidrList {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		ips, err := parseIPRangeOrCIDR(item)
		if err == nil {
			for _, ip := range ips {
				if !seenIP[ip] && !selfIPs[ip] {
					seenIP[ip] = true
					targetIPs = append(targetIPs, ip)
					ipToSubnet[ip] = item
				}
			}
		}
	}

	if len(targetIPs) == 0 {
		return nil, fmt.Errorf("未解析到有效的扫描目标IP")
	}

	arpTable := getArpTable()

	ipChan := make(chan string, len(targetIPs))
	for _, ip := range targetIPs {
		ipChan <- ip
	}
	close(ipChan)

	var mu sync.Mutex
	var discovered []DiscoveredDevice
	var wg sync.WaitGroup

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ip := range ipChan {
				select {
				case <-ctx.Done():
					return
				default:
					if dev := d.probeSingleTarget(ip); dev != nil {
						if sub, ok := ipToSubnet[dev.IP]; ok {
							dev.Subnet = sub
						}
						if mac, ok := arpTable[dev.IP]; ok {
							dev.MAC = mac
						}
						mu.Lock()
						discovered = append(discovered, *dev)
						mu.Unlock()
					}
				}
			}
		}()
	}

	wg.Wait()
	return discovered, nil
}

// probeSingleTarget 快速单目标多协议并发探测
func (d *DiscoveryEngine) probeSingleTarget(ip string) *DiscoveredDevice {
	// 1. 常用端口并发探测 (350ms 超时，死 IP 不会产生累积延迟)
	connectTimeout := 350 * time.Millisecond
	openPorts := checkAllOpenCameraPorts(ip, commonCameraPorts, connectTimeout)
	if len(openPorts) == 0 {
		return nil
	}

	// 智能识别 RTSP 视频流端口 (优先匹配 5552~5565 现场自定义 RTSP 端口池)
	rtspPort := 554
	for p := 5552; p <= 5565; p++ {
		if openPorts[p] {
			rtspPort = p
			break
		}
	}
	if rtspPort == 554 && openPorts[8554] {
		rtspPort = 8554
	} else if rtspPort == 554 && openPorts[554] {
		rtspPort = 554
	}

	// 智能识别 HTTP / ONVIF Web 管理端口
	httpPort := 80
	if openPorts[80] {
		httpPort = 80
	} else if openPorts[8080] {
		httpPort = 8080
	} else if openPorts[8899] {
		httpPort = 8899
	} else if openPorts[88] {
		httpPort = 88
	} else if openPorts[8000] {
		httpPort = 8000
	}

	// 2. 确认有端口开放后，探测单播 ONVIF Probe (500ms 超时)
	if unicastDev := d.probeUnicastONVIF(ip, 500*time.Millisecond); unicastDev != nil {
		if unicastDev.RTSPPort == 0 || unicastDev.RTSPPort == 554 {
			unicastDev.RTSPPort = rtspPort
			unicastDev.Port = rtspPort
		}
		if unicastDev.HTTPPort == 0 || unicastDev.HTTPPort == 80 {
			unicastDev.HTTPPort = httpPort
		}
		return unicastDev
	}

	// 3. 自动识别设备品牌厂商
	brand := DetectBrand(ip, httpPort, rtspPort)
	if brand == "" || brand == "general" {
		// 严密检查: 如果只有普通 HTTP/Web 端口 (80/8080/88) 开放，而无任何视频码流/监控私有端口
		// 且未响应 ONVIF，说明只是普通路由器、交换机或 NAS Web 管理页面，过滤排除
		hasVideoService := openPorts[554] || openPorts[8000] ||
			openPorts[37777] || openPorts[9101] || openPorts[34567] || openPorts[8554]
		for p := 5552; p <= 5565; p++ {
			if openPorts[p] {
				hasVideoService = true
				break
			}
		}

		if !hasVideoService {
			return nil
		}
		brand = "general"
	}

	modelName := "网络摄像机"
	switch brand {
	case "hikvision":
		modelName = "海康威视 IPC"
	case "jovision":
		modelName = "中维世纪 IPC"
	case "dahua":
		modelName = "大华网络摄像机"
	case "tplink":
		modelName = "TP-Link IPC"
	case "xiongmai":
		modelName = "雄迈 IPC"
	case "uniview":
		modelName = "宇视网络摄像机"
	}

	return &DiscoveredDevice{
		IP:          ip,
		Port:        rtspPort,
		RTSPPort:    rtspPort,
		HTTPPort:    httpPort,
		Brand:       brand,
		Model:       modelName,
		ProbeMethod: "auto_detect",
	}
}

// checkAllOpenCameraPorts 并发探测所有指定端口的开放状态
func checkAllOpenCameraPorts(ip string, ports []int, timeout time.Duration) map[int]bool {
	type portRes struct {
		port int
		open bool
	}
	ch := make(chan portRes, len(ports))
	for _, p := range ports {
		go func(port int) {
			conn, err := net.DialTimeout("tcp", net.JoinHostPort(ip, strconv.Itoa(port)), timeout)
			if err == nil {
				_ = conn.Close()
				ch <- portRes{port: port, open: true}
			} else {
				ch <- portRes{port: port, open: false}
			}
		}(p)
	}

	openPorts := make(map[int]bool)
	for i := 0; i < len(ports); i++ {
		res := <-ch
		if res.open {
			openPorts[res.port] = true
		}
	}
	return openPorts
}

// probeUnicastONVIF 发送单播 UDP 3702 探测跨网段 ONVIF 设备
func (d *DiscoveryEngine) probeUnicastONVIF(ip string, timeout time.Duration) *DiscoveredDevice {
	targetAddr, err := net.ResolveUDPAddr("udp4", net.JoinHostPort(ip, "3702"))
	if err != nil {
		return nil
	}

	conn, err := net.ListenUDP("udp4", nil)
	if err != nil {
		return nil
	}
	defer conn.Close()

	_ = conn.SetDeadline(time.Now().Add(timeout))
	if _, err := conn.WriteTo([]byte(wsDiscoveryProbeXML), targetAddr); err != nil {
		return nil
	}

	buf := make([]byte, 4096)
	n, _, err := conn.ReadFrom(buf)
	if err != nil {
		return nil
	}

	return parseWSDiscoveryResponse(buf[:n], ip, "unicast_onvif")
}

// isTCPPortOpen 快速检查 TCP 端口
func isTCPPortOpen(ip string, port int, timeout time.Duration) bool {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(ip, strconv.Itoa(port)), timeout)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

// parseWSDiscoveryResponse 解析 WS-Discovery XML 报文
func parseWSDiscoveryResponse(data []byte, ip, method string) *DiscoveredDevice {
	dev := &DiscoveredDevice{
		IP:          ip,
		Port:        554,
		RTSPPort:    554,
		HTTPPort:    80,
		Brand:       "general",
		ProbeMethod: method,
	}

	raw := string(data)
	lower := strings.ToLower(raw)
	if strings.Contains(lower, "hikvision") || strings.Contains(lower, "hik") {
		dev.Brand = "hikvision"
	} else if strings.Contains(lower, "dahua") || strings.Contains(lower, "dh-") {
		dev.Brand = "dahua"
	} else if strings.Contains(lower, "jovision") || strings.Contains(lower, "jvs") {
		dev.Brand = "jovision"
	} else if strings.Contains(lower, "tp-link") || strings.Contains(lower, "tplink") {
		dev.Brand = "tplink"
	} else if strings.Contains(lower, "uniview") || strings.Contains(lower, "univ") {
		dev.Brand = "uniview"
	} else if strings.Contains(lower, "xiongmai") || strings.Contains(lower, "xm") {
		dev.Brand = "xiongmai"
	}

	// 简易抽取 XAddrs 地址并尝试提取 HTTP 端口
	var xaddrs string
	if start := strings.Index(raw, "<d:XAddrs>"); start != -1 {
		end := strings.Index(raw[start:], "</d:XAddrs>")
		if end != -1 {
			xaddrs = strings.TrimSpace(raw[start+10 : start+end])
			dev.Model = fmt.Sprintf("ONVIF (%s)", xaddrs)
		}
	} else if start := strings.Index(raw, "http://"); start != -1 {
		end := strings.IndexAny(raw[start:], " \r\n<\"'")
		if end != -1 {
			xaddrs = raw[start : start+end]
			dev.Model = fmt.Sprintf("ONVIF (%s)", xaddrs)
		}
	}

	if xaddrs != "" {
		if u, err := url.Parse(xaddrs); err == nil && u.Port() != "" {
			if p, err := strconv.Atoi(u.Port()); err == nil && p > 0 {
				dev.HTTPPort = p
			}
		}
	}

	if dev.Model == "" {
		dev.Model = "ONVIF 兼容网络摄像机"
	}

	return dev
}

// parseIPRangeOrCIDR 解析用户输入的 IP、网段(CIDR) 或范围 (IP-IP)
func parseIPRangeOrCIDR(input string) ([]string, error) {
	input = strings.TrimSpace(input)

	// 情况 1: CIDR 格式
	if _, ipNet, err := net.ParseCIDR(input); err == nil {
		var ips []string
		for ip := ipNet.IP.Mask(ipNet.Mask); ipNet.Contains(ip); incIP(ip) {
			ips = append(ips, ip.String())
			if len(ips) > 2048 {
				break
			}
		}
		// 去除网络号与广播地址 (针对 /24 等子网)
		if len(ips) > 2 {
			return ips[1 : len(ips)-1], nil
		}
		return ips, nil
	}

	// 情况 2: IP-IP 范围 (例如 192.168.2.1-192.168.2.100)
	if strings.Contains(input, "-") {
		parts := strings.Split(input, "-")
		if len(parts) == 2 {
			startIP := net.ParseIP(strings.TrimSpace(parts[0]))
			endStr := strings.TrimSpace(parts[1])
			var endIP net.IP
			if strings.Contains(endStr, ".") {
				endIP = net.ParseIP(endStr)
			} else {
				lastDot := strings.LastIndex(parts[0], ".")
				if lastDot != -1 {
					endIP = net.ParseIP(parts[0][:lastDot+1] + endStr)
				}
			}

			if startIP != nil && endIP != nil {
				var ips []string
				curr := make(net.IP, len(startIP))
				copy(curr, startIP)
				for bytes.Compare(curr, endIP) <= 0 {
					ips = append(ips, curr.String())
					incIP(curr)
					if len(ips) > 2048 {
						break
					}
				}
				return ips, nil
			}
		}
	}

	// 情况 3: 单个 IP
	if parsed := net.ParseIP(input); parsed != nil {
		return []string{parsed.String()}, nil
	}

	return nil, fmt.Errorf("无法识别的IP或网段格式: %s", input)
}

func incIP(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] > 0 {
			break
		}
	}
}

// getArpTable 从系统 /proc/net/arp 读取邻居表
func getArpTable() map[string]string {
	table := make(map[string]string)
	f, err := os.Open("/proc/net/arp")
	if err != nil {
		return table
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) >= 4 && fields[0] != "IP" {
			ip := fields[0]
			flags := fields[2]
			mac := fields[3]
			if flags != "0x0" && mac != "00:00:00:00:00:00" {
				table[ip] = mac
			}
		}
	}
	return table
}
