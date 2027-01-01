package main

import "testing"

// 長く動かしても、色が正しい範囲に収まり、火の粉がたまり続けないこと。
func TestSceneRuns(t *testing.T) {
	for _, lay := range []layout{layoutOf(focus, 80, 24), layoutOf(rest, 80, 24)} {
		for _, level := range []float64{0, 1} {
			s := newScene(lay, woodStyles["tipi"])
			s.busy = level
			for i := 0; i < fps*60; i++ {
				s.update(level)
				if len(s.sparks) > 150 {
					t.Fatalf("火の粉が多すぎる: %d", len(s.sparks))
				}
				if i%10 != 0 {
					continue
				}
				for _, row := range s.paint(level, false) {
					for _, c := range row {
						for _, v := range []float64{c.r, c.g, c.b} {
							if !(v >= 0 && v <= 255) { // NaN もここで見つかる
								t.Fatalf("色が範囲外: %v", c)
							}
						}
					}
				}
			}
		}
	}
}

func TestCoalsGlowMoreWithLevel(t *testing.T) {
	coals := newCoals(80, 46, 15)
	total := func(level float64) float64 {
		sum := 0.0
		for i := 0; i < 200; i++ {
			smolder(coals, level, 1)
			for _, c := range coals {
				sum += c.glow
			}
		}
		return sum
	}
	if low, high := total(0), total(1); low <= 0 || high <= low {
		t.Errorf("熾火の量が使用率で増えない: 低=%v 高=%v", low, high)
	}
}

// 透過のときは、炎や薪のないところを塗らず、薪は残すこと。黒の背景では、全部塗ること。
func TestTransparentPaint(t *testing.T) {
	s := newScene(layoutOf(rest, 80, 24), woodStyles["tipi"])
	for i := 0; i < 100; i++ {
		s.update(0.5)
	}
	for _, transparent := range []bool{true, false} {
		canvas := s.paint(0, transparent)
		if got := canvas[2][2] == unpainted; got != transparent {
			t.Errorf("透過=%v: 隅が塗られていない=%v", transparent, got)
		}
		for y, row := range canvas {
			for x, c := range row {
				if c == unpainted && (!transparent || s.wood[y][x].covered) {
					t.Fatalf("透過=%v: (%d, %d) が抜けている", transparent, x, y)
				}
			}
		}
	}
}
