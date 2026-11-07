//go:build linux

package main

import (
	"log"
	"syscall"
)

func setMaxFDLimit() {
	var rLimit syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &rLimit); err == nil {
		rLimit.Cur = 65535
		rLimit.Max = 65535
		if err := syscall.Setrlimit(syscall.RLIMIT_NOFILE, &rLimit); err == nil {
			log.Printf("[System] 已成功将文件句柄上限提升至 65535 (满足 64 路并发监控需求)")
		} else {
			// 尝试提升至 Max
			rLimit.Cur = rLimit.Max
			_ = syscall.Setrlimit(syscall.RLIMIT_NOFILE, &rLimit)
			log.Printf("[System] 已将文件句柄上限提升至当前最高: %d", rLimit.Cur)
		}
	}
}
