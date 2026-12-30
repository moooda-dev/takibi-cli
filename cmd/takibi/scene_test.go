package main

import "testing"

// 長く動かしても、色が正しい範囲に収まり、火の粉がたまり続けないこと。
func TestSceneRuns(t *testing.T) {
	for _, lay := range []layout{focusLayout, restLayout} {
		for _, level := range []float64{0, 1} {
			s := newScene(lay, woodStyles["tipi"])
			for i := 0; i < fps*60; i++ {
				s.update(level)
				if len(s.sparks) > 100 {
					t.Fatalf("火の粉が多すぎる: %d", len(s.sparks))
				}
				if i%10 != 0 {
					continue
				}
				for _, row := range s.paint(level) {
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
			smolder(coals, level)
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
