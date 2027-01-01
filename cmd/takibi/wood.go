package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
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
		{-0.62, 0.10, 0.10, 1.08, 0.16},
		{0.48, 0.12, -0.12, 0.98, 0.14},
		{0.70, 0.08, 0.04, 0.94, 0.18},
		{-0.82, 0.00, 0.06, 0.92, 0.20},
		{-0.36, 0.00, 0.03, 0.84, 0.15},
		{0.30, 0.00, -0.07, 1.02, 0.19},
		{0.90, 0.03, -0.02, 0.86, 0.16},
	},
	// ヤグラ：井桁に積む。横向きの薪の間に、奥へ向かう薪の切り口が見える
	"yagura": {
		{-0.52, 0.40, 0.55, 0.43, 0.18},
		{-0.50, 0.84, 0.49, 0.80, 0.16},
		{-0.70, 0.09, 0.66, 0.07, 0.23},
		{-0.47, 0.27, -0.45, 0.28, 0.26},
		{0.44, 0.26, 0.46, 0.25, 0.23},
		{-0.61, 0.46, 0.68, 0.49, 0.20},
		{-0.42, 0.65, -0.41, 0.66, 0.23},
		{0.47, 0.67, 0.48, 0.68, 0.24},
		{-0.64, 0.87, 0.58, 0.83, 0.19},
	},
}

// woodOrder は、キーで切り替えるときの順番。
var woodOrder = []string{"tipi", "yagura"}

// nextWood は、name の次の組み方の名前を返す。最後まで行ったら最初に戻る。
func nextWood(name string) string {
	i := slices.Index(woodOrder, name)
	return woodOrder[(i+1)%len(woodOrder)]
}

// findWood は、入力された名前から薪の組み方を探し、正式な名前を返す。
func findWood(name string) (string, error) {
	switch strings.ToLower(name) {
	case "tipi", "tipy", "tepee", "ティピー":
		return "tipi", nil
	case "yagura", "ヤグラ":
		return "yagura", nil
	}
	return "", fmt.Errorf("Unknown firewood %q (use tipi or yagura)", name)
}

// woodPixel は、1ピクセルぶんの薪。
type woodPixel struct {
	covered bool    // 薪があるか
	tone    float64 // 木肌の明るさ。木目・ふちの影・炎に向いた面の明るさを含む
	char    float64 // 焦げ具合（0〜1）
	ash     float64 // 灰になった割合（0〜1）
	crack   float64 // 割れ目の深さ（0〜1）。深いほど中の熾火が見える
}

// newWood は、薪を w×h のグリッドに描いたものを作る。size は組み全体の高さ（ピクセル）。
// 燃えているあいだは薪が動かないので、1回だけ作ればよい。崩れる途中では、毎コマ作り直す。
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

		// 薪が入る範囲だけを調べる
		top, bottom := int(min(y1, y2)-radius), int(max(y1, y2)+radius)+1
		left, right := int(min(x1, x2)-radius), int(max(x1, x2)+radius)+1
		for y := max(top, 0); y <= min(bottom, h-1); y++ {
			for x := max(left, 0); x <= min(right, w-1); x++ {
				along, side := position(float64(x), float64(y), x1, y1, x2, y2)
				edge := math.Abs(side) / radius // 薪の芯で 0、ふちで 1
				if edge > 1 {
					continue
				}
				wood[y][x] = grain(l, i, along, side/radius, edge, size)

				// 炎の中心へ向いた面ほど明るい
				toFire := math.Hypot(center-float64(x), ground-size*0.35-float64(y))
				wood[y][x].tone *= 1.25 - 0.5*clamp01(toFire/size)
				// 炎の中心に近いほど、焦げて、割れ目の中も熱い
				far := clamp01(toFire / (size * 0.9))
				wood[y][x].char *= 1 - 0.7*far
				wood[y][x].crack *= 1 - 0.75*far*far
			}
		}
	}
	return wood
}

// grain は、薪の表面の模様を作る。
//
// along は根元から先端までの位置（0〜1）、side は芯からのずれ（-1〜1）。
// 薪の向きに沿った座標で模様を作るので、斜めの薪でも木目が薪に沿う。
func grain(l log, i int, along, side, edge, size float64) woodPixel {
	seed := float64(i) * 13.7 // 薪ごとに違う模様にする
	length := math.Hypot(l.tipX-l.footX, l.tipY-l.footY) * size

	// 長さ方向にはゆっくり、横方向には細かく変わる、すじ状のむら
	streak := noise(along*length*0.35+seed, side*2.2+seed)
	bump := noise(along*length*0.9+seed, side+seed*2)
	tone := (0.55 + 0.75*streak) * (0.85 + 0.3*bump)
	tone *= 1 - 0.45*edge*edge // ふちは影になり、丸みが出る

	// むらの谷になっているところを割れ目にする
	split := noise(along*length*0.45+seed*3, side*1.6+seed)
	return woodPixel{
		covered: true,
		tone:    tone,
		char:    clamp01(0.45 + 0.9*bump),
		crack:   clamp01((split-0.60)*6) * (1 - 0.5*edge),
	}
}

// position は、点 (px, py) が薪のどこにあるかを返す。
// along は根元で 0、先端で 1。side は芯からの距離で、片側が正、反対側が負。
func position(px, py, x1, y1, x2, y2 float64) (along, side float64) {
	dx, dy := x2-x1, y2-y1
	// 線分のどのあたりがいちばん近いか
	along = clamp01(((px-x1)*dx + (py-y1)*dy) / (dx*dx + dy*dy))
	side = math.Hypot(px-(x1+along*dx), py-(y1+along*dy))
	if (px-x1)*dy-(py-y1)*dx < 0 {
		side = -side
	}
	return along, side
}

// flameOverWood は、薪の手前にある炎の濃さを色ごとに決める（0〜1）。小さいほど奥の薪が見える。
// 赤を多めに残し、透けたところが灰色にならず暖かい色になるようにする。
var flameOverWood = rgb{0.92, 0.72, 0.45}

var (
	bark    = rgb{118, 66, 34} // 炎に照らされた木肌
	charred = rgb{26, 18, 15}  // 焦げたところ
)

// cover は、薪の上に炎を重ねた色を返す。炎が明るいところほど、後ろの薪は見えにくくなる。
// light は炎の照り返しの強さ、ember は割れ目の中の熾火の強さ（0〜1）。
func (p woodPixel) cover(fire rgb, light, ember float64) rgb {
	if !p.covered {
		return fire
	}
	visible := 1 - clamp01(fire.r/200)
	skin := mix(bark, (1-p.char)*p.tone*light, charred, p.char*light)
	skin = mix(skin, 1-p.ash, coldAsh, p.ash*p.tone)
	// 割れ目の熾火は自分で光るので、炎越しでも見える
	inside := colorOf(p.crack * ember * 0.42)
	seen := rgb{fire.r * flameOverWood.r, fire.g * flameOverWood.g, fire.b * flameOverWood.b}
	return mix(mix(skin, visible, seen, 1), 1, inside, 0.35+0.65*visible)
}

// mix は、2つの色をそれぞれの強さで足し合わせる。
func mix(a rgb, wa float64, b rgb, wb float64) rgb {
	return rgb{
		min(a.r*wa+b.r*wb, 255),
		min(a.g*wa+b.g*wb, 255),
		min(a.b*wa+b.b*wb, 255),
	}
}
