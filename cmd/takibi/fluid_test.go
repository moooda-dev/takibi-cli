package main

import (
	"math"
	"testing"
)

// 熱を置くと、その上の空気が昇り、横の空気が吸い寄せられること。
func TestFluidRisesAndDrawsAirIn(t *testing.T) {
	const w, h = 41, 40
	f, heat := newFluid(w, h), newGrid(w, h)
	for i := 0; i < 30; i++ {
		for x := 17; x <= 23; x++ {
			heat[h-1][x], heat[h-2][x] = 1, 1
		}
		f.step(heat, 0)
		f.carry(heat)
	}
	if v := f.v[h-6][20]; v >= 0 {
		t.Errorf("中央の空気が昇っていない: %v", v)
	}
	if l, r := f.u[h-3][11], f.u[h-3][29]; l <= 0 || r >= 0 {
		t.Errorf("横の空気が吸い寄せられていない: 左=%v 右=%v", l, r)
	}
}

// 圧力でならしたあとは、空気の詰まりやすき間が大きく減ること。
func TestFluidBalance(t *testing.T) {
	const w, h = 30, 26
	f := newFluid(w, h)
	for y := 8; y < 16; y++ {
		for x := 10; x < 20; x++ {
			f.v[y][x] = -math.Exp(-math.Pow(float64(x)-14.5, 2)/8 - math.Pow(float64(y)-11.5, 2)/8)
		}
	}
	total := func() float64 {
		sum := 0.0
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				sum += math.Abs(f.divergence(x, y))
			}
		}
		return sum
	}
	before := total()
	f.balance(newGrid(w, h)) // 熱がなければ膨らまない
	if after := total(); after > before*0.4 {
		t.Errorf("ならしきれていない: 前=%v 後=%v", before, after)
	}
}
