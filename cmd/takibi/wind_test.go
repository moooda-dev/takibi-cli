package main

import (
	"math"
	"testing"
)

// 風が決めた範囲を超えず、左右どちらかに偏り続けないこと。
func TestWindStaysInRange(t *testing.T) {
	w := &wind{}
	const frames = 200_000
	sum := 0.0
	for i := 0; i < frames; i++ {
		w.blow()
		if math.Abs(w.push) > leanPower {
			t.Fatalf("風が強すぎる: %v", w.push)
		}
		if w.loss < 1-breathPower || w.loss > 1+breathPower {
			t.Fatalf("熱の失い方が範囲外: %v", w.loss)
		}
		sum += w.push / leanPower
	}
	if mean := sum / frames; math.Abs(mean) > 0.05 {
		t.Errorf("風が片側に偏っている: 平均 %v", mean)
	}
}
