package main

import "testing"

// 光は炎の外へ広がり、遠いほど暗く、左右で同じ明るさになること。
func TestSpreadLight(t *testing.T) {
	const w, h = 41, 30
	heat, glow, work := newGrid(w, h), newGrid(w, h), newGrid(w, h)
	for y := 12; y < 18; y++ {
		for x := 18; x <= 22; x++ {
			heat[y][x] = 1
		}
	}
	spreadLight(glow, work, heat)
	near, far := glow[15][25], glow[15][29]
	if near <= far || far <= 0 {
		t.Errorf("光の広がり方がおかしい: 近く=%v 遠く=%v", near, far)
	}
	if d := glow[15][15] - near; d > 1e-9 || d < -1e-9 {
		t.Errorf("左右で明るさが違う: 差 %v", d)
	}
}

// 煙は生まれ、炎が消えればなくなること。
func TestSmokeComesAndGoes(t *testing.T) {
	const w, h = 30, 26
	flow, heat, smoke := newFluid(w, h), newGrid(w, h), newGrid(w, h)
	total := func() (sum float64) {
		for _, row := range smoke {
			for _, v := range row {
				sum += v
			}
		}
		return sum
	}
	heat[20][15] = 0.1
	for i := 0; i < 20; i++ {
		drift(smoke, heat, flow)
	}
	if total() <= 0 {
		t.Fatal("煙が出ない")
	}
	heat[20][15] = 0
	for i := 0; i < 400; i++ {
		drift(smoke, heat, flow)
	}
	if v := total(); v > 0.01 {
		t.Errorf("煙が消えない: %v", v)
	}
}
