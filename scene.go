package main

// scene は、画面に描く焚き火の全部。
type scene struct {
	lay    layout
	heat   [][]float64
	wood   [][]woodPixel
	air    *wind
	flow   *fluid
	coals  []coal
	sparks []spark

	usual float64 // 炎のいつもの明るさ。ゆっくり追いかける平均
	light float64 // 照り返しの強さ。いつもどおりなら 1
}

// newScene は、火をつけたばかりの焚き火を作る。
func newScene(lay layout, logs []log) *scene {
	return &scene{
		lay:   lay,
		heat:  newGrid(lay.width, lay.height),
		wood:  newWood(logs, lay.width, lay.height, lay.woodSize),
		air:   &wind{},
		flow:  newFluid(lay.width, lay.height),
		coals: newCoals(lay.width, lay.height, lay.woodSize),
		light: 1,
	}
}

// update は、焚き火を1コマ進める。level は炎の大きさ（0〜1）。
func (s *scene) update(level float64) {
	burn(s.heat, s.lay.flameAt(level), s.air, s.flow)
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

// paint は、奥から順に色を重ねて1枚の絵にする。redness は炎を赤く寄せる強さ（0〜1）。
func (s *scene) paint(redness float64) [][]rgb {
	canvas := make([][]rgb, s.lay.height)

	// 薪と、その手前の炎
	for y := range canvas {
		canvas[y] = make([]rgb, s.lay.width)
		for x := range canvas[y] {
			fire := redden(colorOf(s.heat[y][x]), redness)
			canvas[y][x] = s.wood[y][x].cover(fire, s.light)
		}
	}

	// 熾火と灰。炎が明るいところでは、炎を少し透かす
	for i := range s.coals {
		c := &s.coals[i]
		fire := canvas[c.y][c.x]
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

// dot は、(x, y) に熱 heat の光る点を重ねる。もとの色のほうが明るければ、そのまま残す。
func (s *scene) dot(canvas [][]rgb, x, y, heat float64) {
	ix, iy := int(x), int(y)
	if x < 0 || y < 0 || ix >= s.lay.width || iy >= s.lay.height {
		return
	}
	c, old := colorOf(heat), canvas[iy][ix]
	canvas[iy][ix] = rgb{max(c.r, old.r), max(c.g, old.g), max(c.b, old.b)}
}
