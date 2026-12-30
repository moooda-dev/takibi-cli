package main

import "math"

// noise は、なめらかに変化するでたらめな模様から、(x, y) の値を 0〜1 で返す。
// 近い場所どうしは近い値になるので、雲や炎のような自然なむらを作れる。
func noise(x, y float64) float64 {
	// 大きなむらに、細かいむらを少し足す
	return 0.7*smoothNoise(x, y) + 0.3*smoothNoise(x*2.1+17, y*2.1+31)
}

// smoothNoise は、格子の4つの角に置いた乱数を、なめらかに混ぜる。
func smoothNoise(x, y float64) float64 {
	x0, y0 := math.Floor(x), math.Floor(y)
	tx, ty := ease(x-x0), ease(y-y0)
	ix, iy := int64(x0), int64(y0)

	top := lerp(hash(ix, iy), hash(ix+1, iy), tx)
	bottom := lerp(hash(ix, iy+1), hash(ix+1, iy+1), tx)
	return lerp(top, bottom, ty)
}

// ease は、0〜1 の動き出しと止まりぎわをゆるやかにする。格子の継ぎ目が目立たなくなる。
func ease(t float64) float64 { return t * t * (3 - 2*t) }

// lerp は、a と b を t（0〜1）の割合で混ぜる。
func lerp(a, b, t float64) float64 { return a + (b-a)*t }

// hash は、整数の組から 0〜1 の乱数のような値を作る。同じ組なら、いつも同じ値になる。
func hash(x, y int64) float64 {
	h := uint64(x)*0x9E3779B97F4A7C15 ^ uint64(y)*0xC2B2AE3D27D4EB4F
	h = (h ^ h>>32) * 0xD6E8FEB86659FD93
	h = (h ^ h>>32) * 0xD6E8FEB86659FD93
	h ^= h >> 32
	return float64(h>>11) / (1 << 53)
}
