//go:build !darwin

package main

import (
	"time"

	"github.com/shirou/gopsutil/v4/process"
)

// processMemory は、プロセスが使っている物理メモリ（バイト）を返す。
func processMemory(pid int32) (uint64, error) {
	info, err := (&process.Process{Pid: pid}).MemoryInfo()
	if err != nil {
		return 0, err
	}
	return info.RSS, nil
}

// cpuTimes は、全部のプロセスの、これまでに使った CPU 時間を調べる。
func cpuTimes() (map[int32]cpuTime, error) {
	pids, err := process.Pids()
	if err != nil {
		return nil, err
	}
	times := map[int32]cpuTime{}
	for _, pid := range pids {
		p := &process.Process{Pid: pid}
		spent, err := p.Times()
		if err != nil {
			continue
		}
		name, err := p.Exe()
		if err != nil || name == "" { // ほかの利用者のプロセスは、場所がわからないので名前で代える
			if name, err = p.Name(); err != nil {
				continue
			}
		}
		times[pid] = cpuTime{name, time.Duration((spent.User + spent.System) * float64(time.Second))}
	}
	return times, nil
}
