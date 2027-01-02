//go:build !windows

package main

import (
	"syscall"
	"testing"
	"time"
)

// selfCPU は、自分が使った CPU 時間を返す。
func selfCPU(t *testing.T) time.Duration {
	var r syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &r); err != nil {
		t.Fatal(err)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
