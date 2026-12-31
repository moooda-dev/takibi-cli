package main

import "math/rand"

// 炎の揺らぎ方を決めるつまみ。
const (
	leanPower   = 0.035 // 横から押す風の強さ
	breathPower = 0.40  // 炎の高さの伸び縮みの強さ（0〜1）
	gust        = 1.4   // CPU がとても忙しいとき、横風をどれだけ足すか（倍率）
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

// wind は、外から炎に働きかける気まぐれな風。空気の流れそのものは fluid が計算する。
type wind struct {
	lean, breath wander

	busy float64 // CPU の忙しさ（0〜1）。大きいほど激しく揺らす
	time float64 // 始まってからのコマ数
	push float64 // いま横から押す力
	loss float64 // 熱の失いやすさの倍率。1 より小さいと炎が伸びる
}

// blow は、風を1コマ進める。
func (w *wind) blow() {
	w.time++
	w.push = leanPower * (1 + gust*w.busy) * w.lean.next(12, 90, 0.07)
	w.loss = 1 + breathPower*w.breath.next(5, 40, 0.15)
}
