package main

import "math"

// 空気の流れ方を決めるつまみ。
const (
	updraft   = 0.52   // 焚き火のまわり全体をゆっくり昇る流れ。1コマに進むマス数
	buoyancy  = 0.027  // 熱い空気が、まわりより速く昇ろうとする力
	expand    = 0.0125 // 熱で空気が膨らむ強さ。大きいほど太い炎
	swirl     = 0.30   // 渦を残す強さ。大きいほど細かく巻く
	drag      = 0.95   // 1コマごとに残る流れの割合。小さいほど早く静まる
	relaxStep = 24     // 圧力を計算する繰り返しの回数。多いほど正確で遅い
)

// fluid は、格子の上の空気の流れ。
//
// マスごとに風速を持つ。u は横（右が正）、v は縦（下が正）で、単位は「1コマに進むマス数」。
// 全体がゆっくり昇る流れ（updraft）は含まず、運ぶときに足す。
// 「流す → 力を加える → 圧力でならす」を毎コマ繰り返す、Stable Fluids という手法。
type fluid struct {
	w, h     int
	u, v     [][]float64
	pressure [][]float64
	work     [][]float64 // 計算の途中で使う置き場所
	spare    [][]float64

	// 速さの倍率。大きな焚き火ほど速く昇らないと、間延びして見える。
	// 大きさが4倍なら2倍（平方根）にすると、大きさが違っても同じ動き方に見える
	pace float64
}

func newFluid(w, h int) *fluid {
	return &fluid{
		w: w, h: h, pace: 1,
		u: newGrid(w, h), v: newGrid(w, h), pressure: newGrid(w, h),
		work: newGrid(w, h), spare: newGrid(w, h),
	}
}

// step は、流れを1コマ進める。heat が高いところほど強く昇る。push は横から押す力。
func (f *fluid) step(heat [][]float64, push float64) {
	// 流れ自身も、流れに運ばれる。u と v の両方を、動かす前の流れで運ぶ
	f.advect(f.work, f.u)
	f.advect(f.spare, f.v)
	f.u, f.work = f.work, f.u
	f.v, f.spare = f.spare, f.v

	keep := math.Pow(drag, 1/f.pace)
	for y := range heat {
		for x, hot := range heat[y] {
			f.u[y][x] = f.u[y][x]*keep + push*hot
			f.v[y][x] = f.v[y][x]*keep - buoyancy*hot
		}
	}
	f.keepSwirls()
	f.balance(heat)
}

// carry は、熱や煙などを流れに乗せて運ぶ。
func (f *fluid) carry(grid [][]float64) {
	f.advect(f.work, grid)
	for y := range grid {
		copy(grid[y], f.work[y])
	}
}

// advect は、src を流れで運んだ結果を dst に書く。
//
// 「このマスの空気は1コマ前にどこにいたか」をさかのぼって、そこの値を取ってくる。
func (f *fluid) advect(dst, src [][]float64) {
	for y := range dst {
		for x := range dst[y] {
			dst[y][x] = sample(src, float64(x)-f.u[y][x], float64(y)-f.v[y][x]+updraft*f.pace)
		}
	}
}

// sample は、マスの間の値を、まわりの4マスを混ぜて求める。はみ出したら端の値を使う。
func sample(grid [][]float64, x, y float64) float64 {
	x = min(max(x, 0), float64(len(grid[0])-1))
	y = min(max(y, 0), float64(len(grid)-1))
	x0, y0 := int(x), int(y)
	x1, y1 := min(x0+1, len(grid[0])-1), min(y0+1, len(grid)-1)
	tx, ty := x-float64(x0), y-float64(y0)
	return lerp(lerp(grid[y0][x0], grid[y0][x1], tx), lerp(grid[y1][x0], grid[y1][x1], tx), ty)
}

// keepSwirls は、格子が粗いせいで消えてしまう渦を、少し回し直す。
func (f *fluid) keepSwirls() {
	curl := f.work // 各マスの回転の強さ
	for y := 1; y < f.h-1; y++ {
		for x := 1; x < f.w-1; x++ {
			curl[y][x] = (f.v[y][x+1] - f.v[y][x-1] - f.u[y+1][x] + f.u[y-1][x]) / 2
		}
	}
	for y := 2; y < f.h-2; y++ {
		for x := 2; x < f.w-2; x++ {
			// 渦の中心の方向を探し、そのまわりを回る向きに押す
			dx := (math.Abs(curl[y][x+1]) - math.Abs(curl[y][x-1])) / 2
			dy := (math.Abs(curl[y+1][x]) - math.Abs(curl[y-1][x])) / 2
			length := math.Hypot(dx, dy) + 1e-5
			f.u[y][x] += swirl * dy / length * curl[y][x]
			f.v[y][x] -= swirl * dx / length * curl[y][x]
		}
	}
}

// balance は、空気が1か所に詰まったり、すき間ができたりしないように流れをならす。
//
// 炎が昇ったあとのすき間へ、横から空気が吸い寄せられる動きは、ここから生まれる。
// 左右と上は外につながっていて（圧力 0）、下は地面でふさがっている。
func (f *fluid) balance(heat [][]float64) {
	p, gap := f.pressure, f.work
	for y := range gap {
		for x := range gap[y] {
			// 熱いところは膨らむので、そのぶん空気が出ていくのは正しい
			gap[y][x] = f.divergence(x, y) - expand/f.pace*heat[y][x]
		}
	}
	for i := 0; i < relaxStep; i++ {
		for y := range p {
			for x := range p[y] {
				l, r, up, down := f.around(x, y)
				// 1.6 倍だけ行き過ぎさせると、少ない回数で落ち着く
				p[y][x] += 1.6 * ((l+r+up+down-gap[y][x])/4 - p[y][x])
			}
		}
	}
	for y := range p {
		for x := range p[y] {
			l, r, up, down := f.around(x, y)
			f.u[y][x] -= (r - l) / 2
			f.v[y][x] -= (down - up) / 2
		}
	}
}

// divergence は、マスから空気がどれだけ出ていくか（負なら集まってくるか）を返す。
func (f *fluid) divergence(x, y int) float64 {
	l, r := f.u[y][max(x-1, 0)], f.u[y][min(x+1, f.w-1)]
	up := f.v[max(y-1, 0)][x]
	down := -f.v[y][x] // 地面にぶつかった空気は、はね返る
	if y+1 < f.h {
		down = f.v[y+1][x]
	}
	return (r - l + down - up) / 2
}

// around は、上下左右の圧力を返す。
func (f *fluid) around(x, y int) (l, r, up, down float64) {
	p := f.pressure
	if x > 0 {
		l = p[y][x-1]
	}
	if x+1 < f.w {
		r = p[y][x+1]
	}
	if y > 0 {
		up = p[y-1][x]
	}
	down = p[y][x]
	if y+1 < f.h {
		down = p[y+1][x]
	}
	return
}
