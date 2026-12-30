package main

import (
	"math"
	"math/rand"
)

// 炎の見た目を決めるつまみ。まずはここの数字を変えて遊ぶ。
const (
	edgeCool = 0.010 // 中心から離れるほど余分に失う熱。大きいほど先が細い炎
	linger   = 0.25  // 前のコマの熱を残す割合（0〜1）。大きいほどなめらかで、ゆっくり昇る
	sway     = 0.35  // 横揺れの強さ
	flicker  = 0.5   // 火元の明滅の強さ（0〜1）
)

// flame は、炎の大きさを決めるつまみ。モードごとの値は screen.go にあり、メモリ使用率で変わる。
type flame struct {
	width   float64 // 火元の幅（中心から端まで、ピクセル単位）。大きいほど太い炎
	cooling float64 // 1コマごとに失う熱。大きいほど低い炎
}

// newGrid は、高さ h・幅 w の熱量グリッドを作る。中身は全部 0（冷たい）。
//
// [][]float64 は「float64 のスライス」のスライス。
// heat[y][x] で1マスの熱を読み書きする。y は 0 が一番上、h-1 が一番下。
// 熱は 0（真っ暗）〜 1（白熱）。
func newGrid(w, h int) [][]float64 {
	heat := make([][]float64, h)
	for y := range heat {
		heat[y] = make([]float64, w)
	}
	return heat
}

// step は、炎を1フレーム進める。
// スライスを渡しているので、ここで書き換えた中身は呼び出し元にも反映される。
func step(heat [][]float64, f flame, frame int) {
	rise(heat, f, frame)
	ignite(heat, f)
}

// ignite は、一番下の段にランダムな熱を置く。ここが火元。
func ignite(heat [][]float64, f flame) {
	bottom := heat[len(heat)-1]
	center := float64(len(bottom)-1) / 2

	for x := range bottom {
		// 中心で 1、離れるほど 0 に近づく山の形
		d := (float64(x) - center) / f.width
		mountain := math.Exp(-d * d)

		bottom[x] = mountain * (1 - flicker*rand.Float64())
	}
}

// rise は、熱を1段ずつ上へ運びながら冷ます。
//
// 各マスは「1つ下の段」から熱をもらう。上の段から順に処理すると、
// もらう相手（下の段）はまだ書き換わっていないので、グリッドは1枚で足りる。
func rise(heat [][]float64, f flame, frame int) {
	h, w := len(heat), len(heat[0])
	center := float64(w-1) / 2

	for y := 0; y < h-1; y++ {
		below := heat[y+1]

		// 段ごと・時間ごとにゆっくり変わる横風。周期の違う波を足して不規則にする。
		t := float64(frame)
		fy := float64(y)
		wind := sway * (math.Sin(fy*0.15+t*0.37) + math.Sin(fy*0.07+t*0.19))

		for x := 0; x < w; x++ {
			// 風と乱れのぶんだけずれた、下の段の位置
			from := x + int(math.Round(wind+rand.Float64()*2-1))

			// 3マスの平均をとって、なめらかにする
			sum := at(below, from-1) + 4*at(below, from) + at(below, from+1)
			value := sum / 6

			// 前のコマの熱を少し残す。上下の段がなじんで、横スジが消える
			value = value*(1-linger) + heat[y][x]*linger

			// 冷ます。中心から遠いほど早く冷める
			distance := math.Abs(float64(x)-center) / f.width
			value -= (f.cooling + edgeCool*distance) * 2 * rand.Float64()

			heat[y][x] = max(value, 0)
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
