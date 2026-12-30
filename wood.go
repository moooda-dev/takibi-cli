package main

import (
	"fmt"
	"math"
)

// log は1本の薪。根元（footX, footY）から先端（tipX, tipY）へ伸びる。
//
// 位置と太さは「薪の組み全体の高さ」を 1 とした比率で書く。こうすると、
// 集中中の小さい焚き火でも休憩中の大きい焚き火でも、同じ形を使い回せる。
// x は中心が 0 で右が正、y は地面が 0 で上が正。
type log struct {
	footX, footY float64
	tipX, tipY   float64
	thick        float64 // 太さ
}

// woodStyles は、薪の組み方の一覧。後ろに書いた薪ほど手前に重なる。炎はすべての薪の手前に描く。
// 自然に見えるよう、角度・長さ・太さをわざと不揃いにしている。
var woodStyles = map[string][]log{
	// ティピー：円錐形に立てかける
	"tipi": {
		{-0.62, 0.10, 0.10, 1.08, 0.12},
		{0.48, 0.12, -0.12, 0.98, 0.10},
		{0.70, 0.08, 0.04, 0.94, 0.13},
		{-0.82, 0.00, 0.06, 0.92, 0.15},
		{-0.36, 0.00, 0.03, 0.84, 0.11},
		{0.30, 0.00, -0.07, 1.02, 0.14},
		{0.90, 0.03, -0.02, 0.86, 0.12},
	},
	// ヤグラ：井桁に積む。横向きの薪の間に、奥へ向かう薪の切り口が見える
	"yagura": {
		{-0.52, 0.40, 0.55, 0.43, 0.13},
		{-0.50, 0.84, 0.49, 0.80, 0.12},
		{-0.70, 0.09, 0.66, 0.07, 0.17},
		{-0.47, 0.27, -0.45, 0.28, 0.19},
		{0.44, 0.26, 0.46, 0.25, 0.17},
		{-0.61, 0.46, 0.68, 0.49, 0.15},
		{-0.42, 0.65, -0.41, 0.66, 0.17},
		{0.47, 0.67, 0.48, 0.68, 0.18},
		{-0.64, 0.87, 0.58, 0.83, 0.14},
	},
}

// findWood は、名前から薪の組み方を探す。
func findWood(name string) ([]log, error) {
	logs, ok := woodStyles[name]
	if !ok {
		return nil, fmt.Errorf("薪の組み方 %q はありません（tipi か yagura を指定してください）", name)
	}
	return logs, nil
}

// woodPixel は、1ピクセルぶんの薪。
type woodPixel struct {
	covered bool    // 薪があるか
	edge    float64 // 薪の芯で 0、ふちで 1
	tone    float64 // 木肌の明るさのむら
}

// newWood は、薪を w×h のグリッドに描いたものを作る。size は組み全体の高さ（ピクセル）。
// 薪は動かないので、モードが変わったときに1回だけ作ればよい。
func newWood(logs []log, w, h int, size float64) [][]woodPixel {
	wood := make([][]woodPixel, h)
	for y := range wood {
		wood[y] = make([]woodPixel, w)
	}
	center := float64(w-1) / 2
	ground := float64(h - 1)

	for i, l := range logs {
		x1, y1 := center+l.footX*size, ground-l.footY*size
		x2, y2 := center+l.tipX*size, ground-l.tipY*size
		radius := max(l.thick*size/2, 0.55) // 細すぎると線が途切れる

		for y := range wood {
			for x := range wood[y] {
				d := distance(float64(x), float64(y), x1, y1, x2, y2)
				if d > radius {
					continue
				}
				wood[y][x] = woodPixel{
					covered: true,
					edge:    d / radius,
					// 薪ごとに明るさを変え、さらに細かいむらを付ける
					tone: 0.8 + 0.12*float64(i%4) + 0.1*math.Sin(float64(x*5+y*3+i*7)),
				}
			}
		}
	}
	return wood
}

// distance は、点 (px, py) から線分 (x1, y1)-(x2, y2) までの距離。
func distance(px, py, x1, y1, x2, y2 float64) float64 {
	dx, dy := x2-x1, y2-y1
	// 線分のどのあたりがいちばん近いか（0 が始点、1 が終点）
	t := clamp01(((px-x1)*dx + (py-y1)*dy) / (dx*dx + dy*dy))
	return math.Hypot(px-(x1+t*dx), py-(y1+t*dy))
}

// flameOverWood は、薪の手前にある炎の濃さを色ごとに決める（0〜1）。小さいほど奥の薪が見える。
// 赤を多めに残し、透けたところが灰色にならず暖かい色になるようにする。
var flameOverWood = rgb{0.92, 0.72, 0.45}

// bark は、炎に照らされた木肌の色。
var bark = rgb{92, 50, 26}

// cover は、薪の上に炎を重ねた色を返す。炎が明るいところほど、後ろの薪は見えにくくなる。
// light は炎の照り返しの強さ。
func (p woodPixel) cover(fire rgb, light float64) rgb {
	if !p.covered {
		return fire
	}
	visible := 1 - clamp01(fire.r/200)
	// ふちを少し暗くして、重なった薪どうしを見分けやすくする
	shade := p.tone * light * (1 - 0.45*p.edge*p.edge)
	seen := rgb{fire.r * flameOverWood.r, fire.g * flameOverWood.g, fire.b * flameOverWood.b}
	return mix(bark, shade*visible, seen, 1)
}

// mix は、2つの色をそれぞれの強さで足し合わせる。
func mix(a rgb, wa float64, b rgb, wb float64) rgb {
	return rgb{
		min(a.r*wa+b.r*wb, 255),
		min(a.g*wa+b.g*wb, 255),
		min(a.b*wa+b.b*wb, 255),
	}
}
