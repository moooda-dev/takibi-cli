package main

import (
	"context"
	"fmt"
	"math"
	"testing"
	"time"
)

func TestCPUBusy(t *testing.T) {
	for _, tt := range []struct{ usage, want float64 }{
		{0, 0}, {idleCPU, 0}, {40, 0.5}, {busyCPU, 1}, {100, 1},
	} {
		c := cpu{smooth: tt.usage}
		if got := c.busy(); math.Abs(got-tt.want) > 1e-9 {
			t.Errorf("%v%%: 忙しさ %v（%v のはず）", tt.usage, got, tt.want)
		}
	}
}

// 一瞬だけ忙しくなっても炎はあまり変わらず、忙しさが続けば激しくなること。
func TestCPUIgnoresSpikes(t *testing.T) {
	c := cpu{latest: 100}
	c.update()
	if c.busy() > 0.1 {
		t.Errorf("1コマで変わりすぎ: %v", c.busy())
	}
	for i := 0; i < fps*3; i++ {
		c.update()
	}
	if c.busy() < 1 {
		t.Errorf("3秒たっても激しくならない: %v", c.busy())
	}
}

func TestWatchCPU(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	select {
	case got := <-watchCPU(ctx):
		if got < 0 || got > 100 {
			t.Errorf("使用率が範囲外: %v", got)
		}
	case <-ctx.Done():
		t.Error("使用率が届かない")
	}
}

// 忙しいほど揺れと火の粉が増え、メモリを表す炎の大きさはほとんど変わらないこと。
func TestBusyFlame(t *testing.T) {
	measure := func(level, busy float64) (heat, sway, sparks float64) {
		s := newScene(layoutOf(watching, 80, 24), woodStyles["tipi"])
		s.busy = busy
		const warmup, frames = fps * 5, fps * 60
		var sum, square float64
		for i := 0; i < warmup+frames; i++ {
			s.update(level)
			if i < warmup {
				continue
			}
			total, moment := 0.0, 0.0
			for _, row := range s.heat {
				for x, v := range row {
					total += v
					moment += v * float64(x)
				}
			}
			center := moment / total // 炎の重心の横位置
			sum += center
			square += center * center
			heat += total / frames
			sparks += float64(len(s.sparks)) / frames
		}
		mean := sum / frames
		return heat, math.Sqrt(square/frames - mean*mean), sparks
	}
	for _, level := range []float64{0, 0.5, 1} {
		t.Run(fmt.Sprint(level), func(t *testing.T) {
			t.Parallel()
			heat0, sway0, sparks0 := measure(level, 0)
			heat1, sway1, sparks1 := measure(level, 1)
			t.Logf("熱 %.0f→%.0f、揺れ %.2f→%.2f、火の粉 %.1f→%.1f",
				heat0, heat1, sway0, sway1, sparks0, sparks1)
			if r := heat1 / heat0; r < 0.75 || r > 1.25 {
				t.Errorf("炎の大きさが変わりすぎ: %.2f 倍", r)
			}
			if sway1 < sway0*1.3 {
				t.Errorf("揺れが増えない: %.2f→%.2f", sway0, sway1)
			}
			if sparks1 < sparks0*1.5 {
				t.Errorf("火の粉が増えない: %.1f→%.1f", sparks0, sparks1)
			}
		})
	}
}
