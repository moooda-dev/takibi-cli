package main

import "math/rand"

// coal は、焚き火の下にたまった熾火や灰の1粒（1ピクセル）。
type coal struct {
	x, y  int
	rank  float64 // 光りにくさ（0〜1）。小さい粒から順に光る
	tone  float64 // 灰としての明るさ
	pulse wander  // ゆっくりした明滅
	glow  float64 // いまの光の強さ（0〜1）
}

// newCoals は、w×h のグリッドの底に熾火と灰を敷く。size は薪の組みの高さ。
func newCoals(w, h int, size float64) []coal {
	var coals []coal
	center := float64(w-1) / 2
	spread := size * 1.15 // 中心から端までの広がり

	for x := 0; x < w; x++ {
		d := (float64(x) - center) / spread
		if d < -1 || d > 1 {
			continue
		}
		// 中央ほど高く盛り上がり、でこぼこした山
		pile := size * 0.16 * (1 - d*d) * (0.5 + rand.Float64())
		for y := 0; y <= int(pile); y++ {
			coals = append(coals, coal{
				x: x, y: h - 1 - y,
				// 外側と上のほうは冷めていて、光りにくい
				rank: clamp01(0.55*rand.Float64() + 0.45*d*d + 0.1*float64(y)),
				tone: 0.5 + 0.5*rand.Float64(),
			})
		}
	}
	return coals
}

// smolder は、熾火の明滅を1コマ進める。level（0〜1）が大きいほど多くの粒が光る。
// ember は熾火の強さ（0〜1）。火が消えると 0 に近づく。
func smolder(coals []coal, level, ember float64) {
	hot := 0.35 + 0.5*level
	for i := range coals {
		c := &coals[i] // コピーではなく本物を書き換えるため、ポインタで受け取る
		breath := c.pulse.next(20, 80, 0.05)
		c.glow = clamp01((hot-c.rank)*2.5) * (0.65 + 0.35*breath) * ember
	}
}

var (
	ash     = rgb{58, 52, 48}  // 熾火にまじる灰
	coldAsh = rgb{100, 96, 95} // 燃え尽きて、冷えた灰
)

// color は、熾火の色を返す。light は炎の照り返しの強さ、cold は冷えた灰になった割合（0〜1）。
func (c *coal) color(light, cold float64) rgb {
	// 熾火は炎ほど白くならない。いちばん強くてもオレンジまで
	gray := mix(ash, light*(1-cold), coldAsh, cold) // 冷えた灰は、炎がなくても白く見える
	return mix(gray, c.tone*(1-c.glow), colorOf(c.glow*0.36), 1)
}
