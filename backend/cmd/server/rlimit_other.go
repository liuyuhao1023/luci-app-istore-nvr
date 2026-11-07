//go:build !linux

package main

func setMaxFDLimit() {
	// 非 Linux 系统跳过
}
