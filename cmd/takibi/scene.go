package main

// scene は、画面に描く焚き火の全部。
type scene struct {
	lay    layout
	heat   [][]float64
	wood   [][]woodPixel
	air    *wind
	flow   *fluid
	smoke  [][]float64
	glow   [][]float64 // 炎のまわりに広がる光
	work   [][]float64 // ぼかしの計算用
	sky    *sky        // 星空。鑑賞モードでなければ nil
	coals  []coal
	sparks []spark

	usual float64 // 炎のいつもの明るさ。ゆっくり追いかける平均
	light float64 // 照り返しの強さ。いつもどおりなら 1
	level float64 // 炎の大きさ（0〜1）
}

// newScene は、火をつけたばかりの焚き火を作る。
func newScene(lay layout, logs []log) *scene {
	return &scene{
		lay:   lay,
		heat:  newGrid(lay.width, lay.height),
		wood:  newWood(logs, lay.width, lay.height, lay.woodSize),
		air:   &wind{},
		flow:  newFluid(lay.width, lay.height),
		smoke: newGrid(lay.width, lay.height),
		glow:  newGrid(lay.width, lay.height),
		work:  newGrid(lay.width, lay.height),
		coals: newCoals(lay.width, lay.height, lay.woodSize),
		light: 1,
	}
}

// setWood は、火をつけたまま薪を組み替える。
func (s *scene) setWood(logs []log) {
	s.wood = newWood(logs, s.lay.width, s.lay.height, s.lay.woodSize)
}

// update は、焚き火を1コマ進める。level は炎の大きさ（0〜1）。
func (s *scene) update(level float64) {
	s.level = level
	burn(s.heat, s.lay.flameAt(level), s.air, s.flow)
	if s.sky != nil {
		s.sky.update()
	}
	drift(s.smoke, s.heat, s.flow)
	spreadLight(s.glow, s.work, s.heat)
	smolder(s.coals, level)
	s.sparks = emit(s.sparks, s.lay.width, s.lay.height, s.lay.woodSize, level)
	s.sparks = fly(s.sparks, s.lay.width, s.flow)

	// 炎がいつもより強ければ明るく、弱ければ暗く照らす
	total := 0.0
	for _, row := range s.heat {
		for _, v := range row {
			total += v
		}
	}
	s.usual += (total - s.usual) * 0.03
	target := min(max(1+2*(total/max(s.usual, 1)-1), 0.55), 1.5)
	s.light += (target - s.light) * 0.35
}

// faint は、透過のときに描かない炎の明るさ。これより暗いと、背景の上で黒い汚れに見える。
const faint = 85

// paint は、奥から順に色を重ねて1枚の絵にする。redness は炎を赤く寄せる強さ（0〜1）。
// transparent なら、炎や薪のないところを塗らずに残す。
func (s *scene) paint(redness float64, transparent bool) [][]rgb {
	canvas := make([][]rgb, s.lay.height)

	// 薪と、その手前の炎。さらに煙と光のにじみを重ねる
	for y := range canvas {
		canvas[y] = make([]rgb, s.lay.width)
		for x := range canvas[y] {
			fire := redden(colorOf(s.heat[y][x]), redness)
			c := s.wood[y][x].cover(fire, s.light, s.ember(x, y))
			switch {
			case !transparent:
				c = s.haze(c, x, y, redness)
			case !s.wood[y][x].covered && fire.r < faint:
				c = unpainted
			}
			canvas[y][x] = c
		}
	}

	if s.sky != nil {
		s.sky.paintBehind(canvas, s.wood, transparent)
		s.sky.drawMeteor(canvas)
	}

	// 熾火と灰。炎が明るいところでは、炎を少し透かす
	for i := range s.coals {
		c := &s.coals[i]
		fire := canvas[c.y][c.x]
		if fire == unpainted {
			fire = rgb{}
		}
		// 青を減らして透かし、白い炎の中でも灰色に濁らないようにする
		through := rgb{fire.r * 0.75, fire.g * 0.5, fire.b * 0.15}
		canvas[c.y][c.x] = mix(through, 1, redden(c.color(s.light), redness), 0.8)
	}

	// 火の粉。軌跡は古いほど暗い
	for i := range s.sparks {
		p := &s.sparks[i]
		b := p.brightness()
		for j := len(p.trail) - 1; j >= 0; j-- {
			s.dot(canvas, p.trail[j].x, p.trail[j].y, b*(0.3-0.08*float64(j)))
		}
		s.dot(canvas, p.x, p.y, 0.15+0.55*b)
	}
	return canvas
}

// ember は、薪の割れ目の中の熾火の強さ（0〜1）。場所ごとにずれて、ゆっくり明滅する。
func (s *scene) ember(x, y int) float64 {
	breath := noise(float64(x)*0.25, float64(y)*0.25+s.air.time*0.03)
	return clamp01((0.45 + 0.4*s.level) * (0.4 + 1.2*breath))
}

// haze は、c の上に、煙と光のにじみを重ねる。
func (s *scene) haze(c rgb, x, y int, redness float64) rgb {
	edge := fade(x, y, s.lay.width)
	glow := s.glow[y][x]

	// 煙は炎に照らされたところほど明るい。明るい炎の上では見えない
	smoke := s.smoke[y][x] * edge * (0.35 + 1.5*glow) * (1 - clamp01(c.r/160))
	c = mix(c, 1, smokeColor, smoke)
	return mix(c, 1, redden(glowColor, redness), glow*glowPower*edge)
}

// marks は、絵の上に置く星を返す。paint のあとに呼ぶ。
func (s *scene) marks() map[[2]int]glyph {
	if s.sky == nil {
		return nil
	}
	return s.sky.glyphs()
}

// dot は、(x, y) に熱 heat の光る点を重ねる。もとの色のほうが明るければ、そのまま残す。
func (s *scene) dot(canvas [][]rgb, x, y, heat float64) {
	ix, iy := int(x), int(y)
	if x < 0 || y < 0 || ix >= s.lay.width || iy >= s.lay.height {
		return
	}
	c, old := colorOf(heat), canvas[iy][ix]
	if old == unpainted && c.r < faint {
		return
	}
	canvas[iy][ix] = rgb{max(c.r, old.r), max(c.g, old.g), max(c.b, old.b)}
}
