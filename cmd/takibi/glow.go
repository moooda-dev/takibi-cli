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
	fumeColor  = rgb{158, 160, 168} // 火が消えたあとの、白い煙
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

// fume は、火が消えたあとの煙を1コマ進める。高さ top（上から数えたピクセル）のあたりから昇らせる。
// power は煙の強さ（0〜1）、k は標準の大きさに対する倍率、time は始まってからのコマ数。
func fume(smoke [][]float64, flow *fluid, top int, power, k, time float64) {
	h, w, pace := len(smoke), len(smoke[0]), flow.pace
	time /= pace
	row := make([]float64, w)
	for y := range smoke {
		climb := clamp01(float64(top-y) / (22 * k)) // 出どころで 0、高く昇ると 1
		fy := float64(y) / k
		// 昇るほど大きく蛇行し、細かく乱れる
		bend := noise(3.7, fy*0.085+time*0.055)*2 - 1
		copy(row, smoke[y])
		for x := range smoke[y] {
			fx := float64(x) / k
			curl := noise(fx*0.17+50, fy*0.17+time*0.1)*2 - 1
			flow.u[y][x] += power * climb * (0.085*bend + 0.11*curl)
			flow.v[y][x] -= power * buoyancy * 0.2 * min(row[x], 0.8) // 残った熱で昇る
			if y >= top {
				continue
			}
			// まわりへ薄く広がり、ところどころちぎれる
			smoke[y][x] += 0.1 * power * clamp01(climb*1.5) / pace * (at(row, x-1) + at(row, x+1) - 2*row[x])
			hole := noise(fx*0.28+90, fy*0.16+time*0.085)
			smoke[y][x] *= 1 - power*0.16*max(hole-0.42, 0)*(0.5+climb)/pace
		}
	}

	// 煙の出どころ。ゆっくり横に動き、濃さもむらになる
	center := float64(w-1)/2 + 2.5*k*(noise(time*0.05, 9)*2-1)
	reach := int(3 * k)
	for y := max(top-reach, 0); y <= min(top+reach, h-1); y++ {
		for x := range smoke[y] {
			d := (float64(x) - center) / (1.7 * k)
			smoke[y][x] += 0.17 / pace * power * math.Exp(-d*d) * (0.15 + 1.4*noise(float64(x)/k*0.4, time*0.09))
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
