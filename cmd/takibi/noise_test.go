package main

import (
	"math"
	"testing"
)

func TestNoise(t *testing.T) {
	low, high := 1.0, 0.0
	for i := 0; i < 20_000; i++ {
		x, y := float64(i)*0.037-300, float64(i)*0.011-100
		v := noise(x, y)
		if v < 0 || v > 1 {
			t.Fatalf("範囲外: noise(%v, %v) = %v", x, y, v)
		}
		// 少し動いただけで大きく変わらない（格子の継ぎ目も含めて）
		if d := math.Abs(noise(x+0.001, y) - v); d > 0.01 {
			t.Fatalf("(%v, %v) で値が飛んでいる: %v", x, y, d)
		}
		low, high = min(low, v), max(high, v)
	}
	if low > 0.2 || high < 0.8 {
		t.Errorf("むらが小さすぎる: %v〜%v", low, high)
	}
}
