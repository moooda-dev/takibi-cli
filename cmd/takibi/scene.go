package main

import (
	"math"
	"math/rand"
)

// scene は、画面に描く焚き火の全部。
type scene struct {
	lay    layout
	heat   [][]float64
	logs   []log // 薪の組み方
	wood   [][]woodPixel
	air    *wind
	flow   *fluid
	smoke  [][]float64
	glow   [][]float64 // 炎のまわりに広がる光
	work   [][]float64 // ぼかしの計算用
	sky    *sky        // 星空。鑑賞モードでなければ nil
	coals  []coal
	sparks []spark
	stage  stage // 燃えているか、消えていくところか

	usual float64 // 炎のいつもの明るさ。ゆっくり追いかける平均
	light float64 // 照り返しの強さ。いつもどおりなら 1
	level float64 // 炎の大きさ（0〜1）
	busy  float64 // CPU の忙しさ（0〜1）。揺れと火の粉に効く
}

// newScene は、火をつけたばかりの焚き火を作る。
func newScene(lay layout, logs []log) *scene {
	w, h := lay.boxW, lay.boxH
	s := &scene{
		lay:   lay,
		logs:  logs,
		heat:  newGrid(w, h),
		wood:  newWood(logs, w, h, lay.woodSize),
		air:   &wind{},
		flow:  newFluid(w, h),
		smoke: newGrid(w, h),
		glow:  newGrid(w, h),
		work:  newGrid(w, h),
		coals: newCoals(w, h, lay.woodSize),
		light: 1,
	}
	s.flow.pace = math.Sqrt(lay.scale)
	return s
}

// inherit は、前の焚き火の炎と煙を、大きさを合わせて引き継ぐ。
// 画面の大きさが変わっても、火が消えずに燃え続けるように見せる。
func (s *scene) inherit(old *scene) {
	copyScaled(s.heat, old.heat)
	copyScaled(s.smoke, old.smoke)
	s.air = old.air
	s.stage = old.stage
	s.stack()
}

// copyScaled は、src を引き伸ばすか縮めて、dst に写す。
func copyScaled(dst, src [][]float64) {
	kx := float64(len(src[0])) / float64(len(dst[0]))
	ky := float64(len(src)) / float64(len(dst))
	for y := range dst {
		for x := range dst[y] {
			dst[y][x] = sample(src, float64(x)*kx, float64(y)*ky)
		}
	}
}

// setWood は、薪の組み方を変える。灰になったあとなら、見た目は変わらない。
func (s *scene) setWood(logs []log) {
	s.logs = logs
	if s.stage.stacking() { // 本数が変わると、組み終わる時刻も変わる
		s.stage.litAt = stackTime(logs)
	}
	s.stack()
}

// stack は、いまの段階に合わせて、薪を描き直す。
func (s *scene) stack() {
	logs, size, now := s.logs, s.lay.woodSize, s.stage.levels()
	switch {
	case s.stage.phase == dying:
		logs = collapse(logs, s.stage.time)
	case s.stage.stacking():
		logs = pile(logs, s.stage.time, float64(s.lay.boxH)/size)
	}
	s.wood = newWood(logs, s.lay.boxW, s.lay.boxH, size)
	renew(s.wood, now.fresh)
	if s.stage.phase == dying {
		crumble(s.wood, size, s.stage.time)
		heap(s.wood, size, ramp(s.stage.time, 4.2, 9.7))
	} else {
		heap(s.wood, size, now.ash)
	}
}

// extinguish は、火を消し始める。
func (s *scene) extinguish() {
	s.stage = stage{phase: dying, from: s.stage.levels()}
}

// kindle は、消した焚き火に火をつける。薪が崩れ始めていたら、新しく組み直す。
// 組み直すなら true を返す。
func (s *scene) kindle() bool {
	next := stage{phase: lighting, from: s.stage.levels()}
	rebuild := s.stage.time >= fallStart
	if rebuild {
		next.from.power, next.from.fresh = 0, 1
		next.litAt = stackTime(s.logs)
	}
	s.stage = next
	s.stack()
	return rebuild
}

// advance は、段階を1コマ進める。
func (s *scene) advance() {
	before := s.stage.time
	s.stage.time += 1.0 / fps
	if !s.stage.moving() {
		return
	}
	if s.stage.phase == lighting && s.stage.time >= s.stage.litAt+charTime {
		s.stage = stage{} // いつもの焚き火になった
	}
	s.stack()
	if s.stage.phase != dying {
		return
	}
	// 薪が地面に落ちると、火の粉と灰が舞う
	for range landed(s.logs, before, s.stage.time) {
		for range int(2 + 4*min(s.lay.woodSize/17, 1.5)) {
			s.sparks = append(s.sparks, newSpark(s.lay.boxW, s.lay.boxH, s.lay.woodSize, 1, s.flow.pace))
		}
		puff := s.smoke[max(s.lay.boxH-4, 0)]
		reach := int(s.lay.woodSize * 0.7)
		for x := max(s.lay.boxW/2-reach, 0); x < min(s.lay.boxW/2+reach, s.lay.boxW); x++ {
			puff[x] = min(puff[x]+0.4, 1)
		}
	}
}

// smokeTop は、消えたあとの煙が出るところ。薪が崩れるにつれて、先端から灰の上まで下がる。
func (s *scene) smokeTop() int {
	down := 1.0
	if s.stage.phase == dying {
		down = ramp(s.stage.time, 3.2, 6)
	}
	return s.lay.boxH - int(s.lay.woodSize*lerp(0.98, 0.37, down))
}

// update は、焚き火を1コマ進める。level は炎の大きさ（0〜1）。
func (s *scene) update(level float64) {
	s.level = level
	s.air.busy = s.busy
	s.advance()
	fire, power := s.stage.flame(s.lay.flameAt(level))
	now := s.stage.levels()
	if now.fume > 0 {
		fume(s.smoke, s.flow, s.smokeTop(), now.fume, s.lay.woodSize/17, s.air.time)
	}
	burn(s.heat, fire, power, s.air, s.flow)
	if s.sky != nil {
		s.sky.update()
	}
	drift(s.smoke, s.heat, s.flow)
	spreadLight(s.glow, s.work, s.heat)
	smolder(s.coals, level, now.ember)
	if rand.Float64() < now.power*now.power { // 火が弱いと、火の粉も減る
		s.sparks = emit(s.sparks, s.lay.boxW, s.lay.boxH, s.lay.woodSize, level, s.busy, s.flow.pace)
	}
	s.sparks = fly(s.sparks, s.lay.boxW, s.flow)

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
	for y := range canvas {
		canvas[y] = make([]rgb, s.lay.width)
		if transparent {
			for x := range canvas[y] {
				canvas[y][x] = unpainted
			}
		}
	}

	// box は、絵のうち炎を計算している範囲。書き換えると canvas も変わる
	box := make([][]rgb, s.lay.boxH)
	for y := range box {
		box[y] = canvas[s.lay.boxY+y][s.lay.boxX : s.lay.boxX+s.lay.boxW]
	}

	now := s.stage.levels()
	light := s.light * (0.35 + 0.65*now.ember)      // 火が消えると、照らすものがない
	light = lerp(light, 1, now.fresh*(1-now.power)) // 組みたての薪は、暗くても見えるようにする

	// 薪と、その手前の炎。さらに煙と光のにじみを重ねる
	for y := range box {
		for x := range box[y] {
			fire := redden(colorOf(s.heat[y][x]), redness)
			c := s.wood[y][x].cover(fire, light, s.ember(x, y, now.ember))
			switch {
			case !transparent:
				c = s.haze(c, x, y, redness, now.fume)
			case !s.wood[y][x].covered && fire.r < faint:
				c = unpainted
			}
			box[y][x] = c
		}
	}

	if s.sky != nil {
		s.sky.paintBehind(canvas, s.covered, transparent)
		s.sky.drawMeteor(canvas)
	}

	// 熾火と灰。炎が明るいところでは、炎を少し透かす
	for i := range s.coals {
		c := &s.coals[i]
		fire := box[c.y][c.x]
		if fire == unpainted {
			fire = rgb{}
		}
		// 青を減らして透かし、白い炎の中でも灰色に濁らないようにする
		through := mix(rgb{fire.r * 0.75, fire.g * 0.5, fire.b * 0.15}, 1-now.ash, rgb{}, 0)
		box[c.y][c.x] = mix(through, 1, redden(c.color(light, now.ash), redness), 0.8)
	}

	// 火の粉。軌跡は古いほど暗い
	for i := range s.sparks {
		p := &s.sparks[i]
		b := p.brightness()
		for j := len(p.trail) - 1; j >= 0; j-- {
			dot(box, p.trail[j].x, p.trail[j].y, b*(0.3-0.08*float64(j)))
		}
		dot(box, p.x, p.y, 0.15+0.55*b)
	}
	return canvas
}

// covered は、絵の (x, y) に薪があれば true を返す。
func (s *scene) covered(x, y int) bool {
	x, y = x-s.lay.boxX, y-s.lay.boxY
	return y >= 0 && x >= 0 && x < s.lay.boxW && s.wood[y][x].covered
}

// ember は、薪の割れ目の中の熾火の強さ（0〜1）。場所ごとにずれて、ゆっくり明滅する。power は全体の強さ。
func (s *scene) ember(x, y int, power float64) float64 {
	breath := noise(float64(x)*0.25, float64(y)*0.25+s.air.time*0.03)
	return clamp01((0.45 + 0.4*s.level) * (0.4 + 1.2*breath) * power)
}

// haze は、c の上に、煙と光のにじみを重ねる。fume は、火が消えたあとの煙の強さ。
func (s *scene) haze(c rgb, x, y int, redness, fume float64) rgb {
	edge := fade(x, y, s.lay.boxW)
	glow := s.glow[y][x]

	// 煙は炎に照らされたところほど明るい。明るい炎の上では見えない
	smoke := s.smoke[y][x] * edge * (0.35 + 1.5*glow) * (1 - clamp01(c.r/160))
	c = mix(c, 1, smokeColor, smoke)
	c = mix(c, 1, fumeColor, 0.62*clamp01(s.smoke[y][x]*1.15)*fume*edge)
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
func dot(canvas [][]rgb, x, y, heat float64) {
	ix, iy := int(x), int(y)
	if x < 0 || y < 0 || iy >= len(canvas) || ix >= len(canvas[iy]) {
		return
	}
	c, old := colorOf(heat), canvas[iy][ix]
	if old == unpainted && c.r < faint {
		return
	}
	canvas[iy][ix] = rgb{max(c.r, old.r), max(c.g, old.g), max(c.b, old.b)}
}
