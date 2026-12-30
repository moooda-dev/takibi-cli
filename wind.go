package main

import "math/rand"

// 炎の揺らぎ方を決めるつまみ。
const (
	leanPower   = 0.28 // 炎全体の傾きの強さ
	curlPower   = 0.60 // 昇っていくうねりの強さ
	breathPower = 0.45 // 炎の高さの伸び縮みの強さ（0〜1）
)

// wander は、-1〜1 の間を気まぐれにさまよう値。
//
// ランダムな目標へなめらかに近づき、ランダムな時間がたつと次の目標を選ぶ。
// sin と違って周期がないので、同じ揺れを繰り返さない。
type wander struct {
	value  float64
	target float64
	left   int // 次の目標を選ぶまでのコマ数
}

// next は1コマ進めて、新しい値を返す。目標は shortest〜longest コマごとに変わる。
// ease は、1コマで目標へ近づく割合（0〜1）。
func (w *wander) next(shortest, longest int, ease float64) float64 {
	if w.left <= 0 {
		w.target = rand.Float64()*2 - 1
		w.left = shortest + rand.Intn(longest-shortest+1)
	}
	w.left--
	w.value += (w.target - w.value) * ease
	return w.value
}

// wind は、炎を揺らす空気の流れ。
type wind struct {
	lean, curl, breath wander

	time   float64   // 始まってからのコマ数
	column []float64 // 段ごとのうねり。添字はグリッドの y と同じ
	push   float64   // いまの傾き
	loss   float64   // 熱の失いやすさの倍率。1 より小さいと炎が伸びる
}

// newWind は、高さ h のグリッド用の風を作る。
func newWind(h int) *wind {
	return &wind{column: make([]float64, h), loss: 1}
}

// blow は、風を1コマ進める。
func (w *wind) blow() {
	w.time++
	w.push = leanPower * w.lean.next(12, 90, 0.07)
	w.loss = 1 + breathPower*w.breath.next(5, 40, 0.15)

	// うねりを1段ずつ上へ送り、根元に新しいうねりを入れる
	copy(w.column, w.column[1:])
	w.column[len(w.column)-1] = curlPower * w.curl.next(3, 16, 0.3)
}

// at は、y 段目に吹く横風の強さを返す。
func (w *wind) at(y int) float64 {
	// 根元は薪に守られているので弱く、8段上で全部の強さになる
	height := float64(len(w.column) - 1 - y)
	return (w.push + w.column[y]) * min(height/8, 1)
}
