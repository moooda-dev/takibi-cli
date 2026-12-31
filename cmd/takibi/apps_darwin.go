package main

import (
	"fmt"
	"os"
	"os/exec"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// usageInfo は、macOS の rusage_info_v0 と同じ並びの入れ物。使うのは footprint だけ。
type usageInfo struct {
	uuid      [16]byte
	_         [7]uint64 // CPU 時間、起こされた回数、物理メモリなど
	footprint uint64
	_         [2]uint64 // 始まった時刻と終わった時刻
}

// loadUsage は、macOS の proc_pid_rusage を呼べるようにする。最初の1回だけ準備する。
var loadUsage = sync.OnceValues(func() (func(pid, kind int32, info unsafe.Pointer) int32, error) {
	lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_LAZY)
	if err != nil {
		return nil, err
	}
	symbol, err := purego.Dlsym(lib, "proc_pid_rusage")
	if err != nil {
		return nil, err
	}
	var call func(pid, kind int32, info unsafe.Pointer) int32
	purego.RegisterFunc(&call, symbol)
	return call, nil
})

// processMemory は、プロセスが使っているメモリ（バイト）を返す。
//
// macOS は使っていないメモリを圧縮するので、物理メモリの量だけを見ると実際よりずっと小さく出る。
// 圧縮されたぶんも含む footprint を使う。アクティビティモニタの「メモリ」と同じ考え方。
func processMemory(pid int32) (uint64, error) {
	call, err := loadUsage()
	if err != nil {
		return 0, err
	}
	var info usageInfo
	if call(pid, 0, unsafe.Pointer(&info)) != 0 {
		return 0, fmt.Errorf("cannot inspect process %d", pid)
	}
	return info.footprint, nil
}

// cpuTimes は、全部のプロセスの、これまでに使った CPU 時間を調べる。
//
// proc_pid_rusage では、ほかの利用者や管理者のプロセスを調べられない。
// 全部を見る権限を持つ、macOS に最初から入っている ps に聞く。
// ps なら、動いているあいだに実行ファイルが消えたアプリ（更新したあとなど）の名前もわかる。
func cpuTimes() (map[int32]cpuTime, error) {
	command := exec.Command("/bin/ps", "-Awwo", "pid=,time=,comm=")
	command.Env = append(os.Environ(), "LC_ALL=C") // 小数点が「,」になる地域でも読めるようにする
	out, err := command.Output()
	if err != nil {
		return nil, err
	}
	return parsePS(string(out)), nil
}
