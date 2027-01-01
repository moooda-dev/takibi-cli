package main

import (
	"math"
	"math/rand"
)

// 炎の見た目を決めるつまみ。まずはここの数字を変えて遊ぶ。
const (
	flicker = 0.35 // 火元の明滅の強さ（0〜1）
	tear    = 0.07 // 冷たいむらが炎を裂く強さ。大きいほど舌が分かれ、先端がちぎれる
	rough   = 0.06 // 炎のふちを乱す風の強さ
)

// flame は、炎の大きさを決めるつまみ。モードごとの値は screen.go にあり、メモリ使用率で変わる。
type flame struct {
	width   float64 // 火元の幅（中心から端まで、ピクセル単位）。大きいほど太い炎
	cooling float64 // 1コマごとに失う熱。大きいほど低い炎
}

// newGrid は、高さ h・幅 w のグリッドを作る。中身は全部 0。
//
// [][]float64 は「float64 のスライス」のスライス。
// heat[y][x] で1マスを読み書きする。y は 0 が一番上、h-1 が一番下。
// 熱は 0（真っ暗）〜 1（白熱）。
func newGrid(w, h int) [][]float64 {
	grid := make([][]float64, h)
	for y := range grid {
		grid[y] = make([]float64, w)
	}
	return grid
}

// burn は、炎を1コマ進める。power は火元の強さ（0〜1）。
// スライスを渡しているので、ここで書き換えた中身は呼び出し元にも反映される。
func burn(heat [][]float64, f flame, power float64, air *wind, flow *fluid) {
	air.blow()
	ignite(heat, f, power, air)
	ruffle(heat, air, flow)
	flow.step(heat, air.push)
	flow.carry(heat)
	cool(heat, f, air, flow.pace)
}

// ignite は、一番下の数段に熱を置く。ここが火元。
func ignite(heat [][]float64, f flame, power float64, air *wind) {
	center := float64(len(heat[0])-1) / 2
	depth := 1 + int(f.width/5)

	for y := len(heat) - depth; y < len(heat); y++ {
		for x := range heat[y] {
			// 中心で 1、離れるほど 0 に近づく山の形
			d := (float64(x) - center) / f.width
			mountain := math.Exp(-d * d)
			// 火元の強いところが、ゆっくり移り変わる
			mountain *= 0.6 + 0.6*noise(float64(x)/f.width*2, air.time*0.05)

			hot := min(mountain, 1) * (1 - flicker*rand.Float64()) * power
			heat[y][x] = max(heat[y][x], hot)
		}
	}
}

// ruffle は、炎のところに細かく乱れた風を足す。まっすぐ昇るだけの炎にならないようにする。
func ruffle(heat [][]float64, air *wind, flow *fluid) {
	fine := 0.22 / (flow.pace * flow.pace) // 大きな炎では、乱れも大きくする
	// CPU が忙しいと乱れも増やす。強すぎると炎がちぎれて低くなり、メモリが減ったように見える
	power := rough * (1 + 0.4*air.busy)
	for y := range heat {
		for x, hot := range heat[y] {
			if hot > 0 {
				n := noise(float64(x)*fine, float64(y)*fine+air.time*0.17/flow.pace)
				flow.u[y][x] += power * (n*2 - 1)
			}
		}
	}
}

// cool は、炎を冷ます。
func cool(heat [][]float64, f flame, air *wind, pace float64) {
	for y := range heat {
		// 根元では裂けず、昇るほど裂けやすい
		climb := min(float64(len(heat)-1-y)/(f.width*1.5), 1)

		for x := range heat[y] {
			// 冷たいむらのところは、さらに冷ます。むらは炎と一緒に昇るので、
			// 同じところが冷え続けて裂け目になり、やがて先端がちぎれる
			cold := noise(float64(x)/f.width*1.8, (float64(y)+air.time*0.84*pace)/f.width*0.9)
			loss := f.cooling*air.loss + tear*max(cold-0.55, 0)*climb
			heat[y][x] = max(heat[y][x]-loss/pace, 0)
		}
	}
}
