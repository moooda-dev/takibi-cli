//go:build !darwin

package main

import "github.com/shirou/gopsutil/v4/process"

// processMemory は、プロセスが使っている物理メモリ（バイト）を返す。
func processMemory(pid int32) (uint64, error) {
	info, err := (&process.Process{Pid: pid}).MemoryInfo()
	if err != nil {
		return 0, err
	}
	return info.RSS, nil
}
