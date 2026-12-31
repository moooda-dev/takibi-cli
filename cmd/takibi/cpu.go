package main

import (
	"context"
	"time"

	cpustat "github.com/shirou/gopsutil/v4/cpu"
)

const (
	cpuInterval  = time.Second // CPU 使用率を測る間隔。この間の平均を使う
	cpuSmoothing = 0.05        // 1コマで最新の値に近づく割合（0〜1）。一瞬の上下では炎を変えない

	idleCPU = 10.0 // この使用率（%）以下なら、いつもの静かな炎
	busyCPU = 70.0 // この使用率（%）以上で、いちばん激しい炎
)

// cpu は、CPU 使用率（%）を持つ。
//
// 秒ごとに大きく上下するので、数字では出さず、炎の揺れと火の粉で表す。
// 炎の大きさはメモリ使用率を表すので、CPU では変えない。
type cpu struct {
	latest float64 // 最後に測った値。測れないうちは 0 で、静かな炎になる
	smooth float64 // latest を追いかける値
}

// update は、smooth を latest へ少し近づける。毎コマ呼ぶ。
func (c *cpu) update() {
	c.smooth += (c.latest - c.smooth) * cpuSmoothing
}

// busy は、CPU の忙しさを 0（暇）〜 1（とても忙しい）で返す。
func (c *cpu) busy() float64 {
	return clamp01((c.smooth - idleCPU) / (busyCPU - idleCPU))
}

// watchCPU は、CPU 使用率（全コアの平均）を測り続け、結果をチャネルに流す。
// 測れない環境では何も流さず、炎は静かなまま燃え続ける。
func watchCPU(ctx context.Context) <-chan float64 {
	ch := make(chan float64)
	go func() {
		for {
			// 測り始めと終わりの差から求めるので、cpuInterval のあいだ待つ
			usage, err := cpustat.PercentWithContext(ctx, cpuInterval, false)
			if err != nil || len(usage) == 0 {
				return
			}
			select {
			case ch <- usage[0]:
			case <-ctx.Done():
				return
			}
		}
	}()
	return ch
}
