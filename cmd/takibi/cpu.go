package main

import (
	"context"
	"fmt"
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
// 画面の下に数字で出し、炎の揺れと火の粉でも表す。
// 炎の大きさはメモリ使用率を表すので、CPU では変えない。
type cpu struct {
	latest float64 // 最後に測った値。表示にはこちらを使い、数字が毎コマ動かないようにする
	smooth float64 // latest をゆっくり追いかける値。炎にはこちらを使う
	known  bool    // 一度でも測れたら true。それまでは静かな炎にしておく
}

// set は、新しく測った値を入れる。
func (c *cpu) set(usage float64) {
	c.latest, c.known = usage, true
}

// percent は、"23%" の形にする。まだ測れていなければ "--%"。
func (c *cpu) percent() string {
	if !c.known {
		return "--%"
	}
	return fmt.Sprintf("%.0f%%", c.latest)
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
