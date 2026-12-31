package main

import (
	"context"
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v4/mem"
)

const (
	memoryInterval = time.Second // メモリ使用率を調べる間隔
	smoothing      = 0.03        // 1コマで最新の値に近づく割合（0〜1）。小さいほどゆっくり変わる

	calmUsage = 30.0 // この使用率（%）以下で、炎がいちばん小さくなる
	warnUsage = 90.0 // この使用率（%）以上で、炎がいちばん大きくなり、警告を出す
)

// memory は、メモリ使用率（%）を持つ。
type memory struct {
	latest float64 // 最後に調べた値
	smooth float64 // latest をゆっくり追いかける値。炎の大きさや表示にはこちらを使う
	known  bool    // 一度でも調べられたら true
}

// newMemory は、まだ調べていない状態を作る。値がわかるまでは中くらいの炎にしておく。
func newMemory() *memory {
	return &memory{latest: 60, smooth: 60}
}

// set は、新しく調べた値を入れる。最初の1回は、待たずにその値から始める。
func (m *memory) set(usage float64) {
	if !m.known {
		m.smooth = usage
	}
	m.latest, m.known = usage, true
}

// update は、smooth を latest へ少し近づける（移動平均の一種）。毎コマ呼ぶ。
func (m *memory) update() {
	m.smooth += (m.latest - m.smooth) * smoothing
}

// level は、炎の大きさを 0（小）〜 1（大）で返す。
func (m *memory) level() float64 {
	return clamp01((m.smooth - calmUsage) / (warnUsage - calmUsage))
}

// redness は、炎をどれだけ赤く寄せるかを 0〜1 で返す。
// 警告の5%手前から少しずつ赤くして、急に色が変わらないようにする。
func (m *memory) redness() float64 {
	return clamp01((m.smooth - (warnUsage - 5)) / 5)
}

// warning は、警告を出すべきなら true を返す。
func (m *memory) warning() bool {
	return m.known && m.smooth >= warnUsage
}

// percent は、"62%" の形にする。まだ調べられていなければ "--%"。
func (m *memory) percent() string {
	if !m.known {
		return "--%"
	}
	// 切り捨てで表示する。「90%」と出たときには必ず警告も出ている
	return fmt.Sprintf("%d%%", int(m.smooth))
}

// color は、使用率を表示する色を返す。警告のときは赤くする。
func (m *memory) color() string {
	if m.warning() {
		return "255;70;40"
	}
	return statusColor
}

func clamp01(v float64) float64 {
	return min(max(v, 0), 1)
}

// watchMemory は、メモリ使用率を調べ続け、結果をチャネルに流す。
//
// 調べるのに時間がかかっても炎が止まらないよう、goroutine（並行に動く関数）に任せる。
// ctx に「終わって」の印が付いたら終わる。
func watchMemory(ctx context.Context) <-chan float64 {
	ch := make(chan float64)
	go func() {
		ticker := time.NewTicker(memoryInterval)
		defer ticker.Stop()
		for {
			// 失敗したときは何も流さない。炎は前の値のまま燃え続ける
			if usage, err := readMemory(); err == nil {
				select {
				case ch <- usage:
				case <-ctx.Done():
					return
				}
			}
			select {
			case <-ticker.C:
			case <-ctx.Done():
				return
			}
		}
	}()
	return ch
}

// readMemory は、いまのメモリ使用率（%）を返す。
func readMemory() (float64, error) {
	v, err := mem.VirtualMemory()
	if err != nil {
		return 0, err
	}
	return v.UsedPercent, nil
}
