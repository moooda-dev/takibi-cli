package main

import "math"

const (
	glowPower  = 1.0   // 光のにじみの明るさ
	smokeBirth = 0.030 // 消えかけの炎から、1コマで生まれる煙の量
	smokeStay  = 0.975 // 1コマごとに残る煙の割合。大きいほど長く漂う
)

var (
	glowColor  = rgb{255, 105, 35}
	smokeColor = rgb{72, 60, 52}
)

// spreadLight は、炎の明るさを大きくぼかして、まわりの空気に広がる光を作る。
// 結果は glow に書く。work は計算用の置き場所。
func spreadLight(glow, work, heat [][]float64) {
	for y := range heat {
		for x, hot := range heat[y] {
			glow[y][x] = max(hot-0.1, 0) // 暗い炎は、まわりを照らさない
		}
	}
	// 四角いぼかしを3回重ねると、なめらかな丸い広がりになる
	radius := max(len(heat[0])/11, 2)
	for i := 0; i < 3; i++ {
		blurRows(work, glow, radius)
		blurColumns(glow, work, radius)
	}
}

// blurRows は、横方向に前後 radius マスの平均をとる。
//
// 1マス進むごとに、入る値を足して出る値を引く。毎回全部を足し直すより速い。
func blurRows(dst, src [][]float64, radius int) {
	for y := range src {
		sum := 0.0
		for x := -radius; x < len(src[y]); x++ {
			sum += at(src[y], x+radius) - at(src[y], x-radius-1)
			if x >= 0 {
				dst[y][x] = max(sum, 0) / float64(2*radius+1) // 計算誤差で負になるのを防ぐ
			}
		}
	}
}

// blurColumns は、縦方向に前後 radius マスの平均をとる。
func blurColumns(dst, src [][]float64, radius int) {
	h := len(src)
	for x := range src[0] {
		sum := 0.0
		for y := -radius; y < h; y++ {
			if y+radius < h {
				sum += src[y+radius][x]
			}
			if y-radius-1 >= 0 {
				sum -= src[y-radius-1][x]
			}
			if y >= 0 {
				dst[y][x] = max(sum, 0) / float64(2*radius+1) // 計算誤差で負になるのを防ぐ
			}
		}
	}
}

// at は row[x] を返す。はみ出したら 0 を返す（範囲外を直接読むと panic するため）。
func at(row []float64, x int) float64 {
	if x < 0 || x >= len(row) {
		return 0
	}
	return row[x]
}

// drift は、煙を1コマ進める。消えかけの炎から生まれ、空気の流れに乗って薄まっていく。
func drift(smoke, heat [][]float64, flow *fluid) {
	flow.carry(smoke)
	birth, stay := smokeBirth/flow.pace, math.Pow(smokeStay, 1/flow.pace)
	for y := range smoke {
		for x := range smoke[y] {
			if hot := heat[y][x]; hot > 0.01 && hot < 0.2 {
				smoke[y][x] += birth
			}
			smoke[y][x] = min(smoke[y][x]*stay, 1)
		}
	}
}

// fade は、描画範囲の左右と上の端に近いほど 0 に近づく。
// にじみや煙が端で四角く切れて見えるのを防ぐ。
func fade(x, y, w int) float64 {
	side := float64(min(x, w-1-x)) / (float64(w) * 0.25)
	top := float64(y) / 10
	return ease(clamp01(side)) * ease(clamp01(top))
}
