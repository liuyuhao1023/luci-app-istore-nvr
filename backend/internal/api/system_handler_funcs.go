package api

import (
	"bufio"
	"net"
	"os"
	"runtime"
	"strings"
)

func detectOSDistro() string {
	// 1. /etc/os-release PRETTY_NAME
	if data, err := os.ReadFile("/etc/os-release"); err == nil {
		scanner := bufio.NewScanner(strings.NewReader(string(data)))
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "PRETTY_NAME=") {
				val := strings.TrimPrefix(line, "PRETTY_NAME=")
				val = strings.Trim(val, "\"' ")
				if val != "" {
					return val
				}
			}
		}
	}
	// 2. /etc/openwrt_release DISTRIB_DESCRIPTION
	if data, err := os.ReadFile("/etc/openwrt_release"); err == nil {
		scanner := bufio.NewScanner(strings.NewReader(string(data)))
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "DISTRIB_DESCRIPTION=") {
				val := strings.TrimPrefix(line, "DISTRIB_DESCRIPTION=")
				val = strings.Trim(val, "\"' ")
				if val != "" {
					return val
				}
			}
		}
	}
	// 3. /etc/issue
	if data, err := os.ReadFile("/etc/issue"); err == nil {
		lines := strings.Split(string(data), "\n")
		if len(lines) > 0 {
			line := strings.TrimSpace(lines[0])
			if line != "" && !strings.HasPrefix(line, "\\") {
				return line
			}
		}
	}
	return runtime.GOOS + " (" + runtime.GOARCH + ")"
}

func detectNetworkInterfaces() []string {
	var list []string
	ifaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range ifaces {
			if iface.Flags&net.FlagLoopback == 0 && iface.Flags&net.FlagUp != 0 {
				list = append(list, iface.Name)
			}
		}
	}
	if len(list) == 0 {
		list = []string{"eth0"}
	}
	return list
}

func detectLocalIPs() []string {
	var ips []string
	ifaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range ifaces {
			if iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagUp == 0 {
				continue
			}
			addrs, err := iface.Addrs()
			if err != nil {
				continue
			}
			for _, addr := range addrs {
				if ipNet, ok := addr.(*net.IPNet); ok && !ipNet.IP.IsLoopback() {
					if ip4 := ipNet.IP.To4(); ip4 != nil {
						ips = append(ips, ip4.String())
					}
				}
			}
		}
	}
	return ips
}
