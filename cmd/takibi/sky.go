package main

import (
	"math"
	"math/rand"
)

// 星空の見た目を決めるつまみ。
const (
	starDensity = 0.14          // 1ピクセルあたりの星の数
	starPower   = 1.0           // 星の明るさ（0〜1）
	milkyWay    = 1.0           // 天の川の濃さ（0 で消える）
	turnTime    = fps * 60 * 40 // 空がひと回りする長さ（コマ数）。本物は約24時間
	hiddenBy    = 45.0          // 炎や煙がこの明るさ（0〜255）になると、星は見えなくなる
	meteorWait  = fps * 60      // 流れ星が流れる間隔の平均（コマ数）
	meteorLife  = fps * 2 / 3   // 流れ星が見えている長さ（コマ数）
)

// starColors は星の色。青白い星、白い星、あたたかい色の星。
var starColors = []rgb{{175, 200, 255}, {215, 228, 255}, {248, 248, 255}, {255, 240, 215}, {255, 205, 160}}

// star は、1つの星。位置は、空が回る中心からのずれで持つ。
type star struct {
	x, y   float64
	color  rgb
	bright float64 // もとの明るさ（0〜1）
	seed   float64 // 瞬き方を星ごとに変えるための値
}

// meteor は、流れ星。
type meteor struct {
	x, y   float64
	vx, vy float64
	life   int // 残りのコマ数。0 なら流れていない
}

// sky は、星空。
type sky struct {
	stars  []star
	meteor meteor
	time   float64
	w, h   int     // ピクセル単位の大きさ
	scale  float64 // 標準の大きさに対する倍率

	poleX, poleY float64     // 空が回る中心。画面の外にある
	light        [][]rgb     // 夜空と天の川の淡い光
	dimmest      float64     // これより暗い星は描かない
	view         [][]float64 // 炎や煙を透かして、空がどれだけ見えるか（0〜1）
}

// newSky は、w×h ピクセルの星空を作る。
func newSky(w, h int) *sky {
	s := &sky{w: w, h: h, scale: float64(h) / 46, poleX: float64(w) * 0.22, poleY: -float64(h) * 0.35, view: newGrid(w, h)}
	s.light = make([][]rgb, h)
	for y := range s.light {
		s.light[y] = make([]rgb, w)
		for x := range s.view[y] {
			s.view[y][x] = 1
		}
	}

	// 回っても星が途切れないよう、画面より広い円の中に散らす
	radius := math.Hypot(float64(w)-s.poleX, float64(h)-s.poleY)
	for i := 0; i < int(starDensity*math.Pi*radius*radius/s.scale); i++ {
		r, angle := radius*math.Sqrt(rand.Float64()), rand.Float64()*2*math.Pi
		x, y := r*math.Cos(angle), r*math.Sin(angle)
		// 天の川の中には多く、外には少なく残す
		if rand.Float64() > 0.3+1.1*galaxy(x/s.scale, y/s.scale) {
			continue
		}
		s.stars = append(s.stars, star{
			x: x, y: y,
			color: starColors[rand.Intn(len(starColors))],
			// 本物と同じく、ほとんどは暗い星で、明るい星はごくわずか
			bright: 0.32 + 0.68*math.Pow(rand.Float64(), 7),
			seed:   rand.Float64() * 1000,
		})
	}
	s.shine()
	return s
}

// galaxy は、天の川の濃さ（0〜1）を返す。位置は、空が回る中心からのずれ。
func galaxy(x, y float64) float64 {
	const tilt = 0.9                                   // 帯の傾き（ラジアン）
	across := x*math.Sin(tilt) - y*math.Cos(tilt) - 14 // 帯の中心からの距離
	along := x*math.Cos(tilt) + y*math.Sin(tilt)
	across += 7 * (noise(along*0.05+40, 3) - 0.5) // まっすぐにならないよう、うねらせる

	band := math.Exp(-across * across / 90)
	cloud := 0.35 + 0.9*noise(x*0.13+90, y*0.13+90)
	// 中心を通る、星の少ない暗いすじ
	rift := math.Exp(-(across-1.5)*(across-1.5)/7) * noise(along*0.12, 60)
	return clamp01(band * cloud * (1 - 0.8*rift))
}

// turn は、いまの空の回転を、横と縦の掛け算の値（cos と sin）で返す。
func (s *sky) turn() (cos, sin float64) {
	sin, cos = math.Sincos(s.time / turnTime * 2 * math.Pi)
	return cos, sin
}

// shine は、夜空と天の川の淡い光を計算し直す。ゆっくりしか変わらないので、毎コマはやらない。
func (s *sky) shine() {
	cos, sin := s.turn()
	for y := range s.light {
		low := float64(y) / float64(s.h) // 上で 0、地面で 1
		for x := range s.light[y] {
			// 画面の位置を、回る前の空の位置に戻す
			dx, dy := float64(x)-s.poleX, float64(y)-s.poleY
			g := galaxy((dx*cos+dy*sin)/s.scale, (dy*cos-dx*sin)/s.scale) * milkyWay

			edge := ease(clamp01((1 - low) * 2.2)) // 地面の近くは暗くする
			s.light[y][x] = rgb{(3 + 30*g) * edge, (5 + 28*g) * edge, (13 + 36*g) * edge}
		}
	}
}

// update は、星空を1コマ進める。
func (s *sky) update() {
	s.time++
	if int(s.time)%fps == 0 {
		s.shine()
	}
	m := &s.meteor
	if m.life > 0 {
		m.x += m.vx
		m.y += m.vy
		m.life--
		return
	}
	if rand.Intn(meteorWait) == 0 {
		s.launch()
	}
}

// launch は、流れ星を1つ流す。
func (s *sky) launch() {
	side := 1.0
	if rand.Intn(2) == 0 {
		side = -1
	}
	s.meteor = meteor{
		x:  float64(s.w) * (0.5 - side*(0.1+0.3*rand.Float64())),
		y:  float64(s.h) * 0.2 * rand.Float64(),
		vx: side * (1.6 + 0.8*rand.Float64()) * s.scale, vy: (0.5 + 0.4*rand.Float64()) * s.scale,
		life: meteorLife,
	}
}

// drawMeteor は、流れ星と尾を絵に重ねる。
func (s *sky) drawMeteor(canvas [][]rgb) {
	m := s.meteor
	if m.life <= 0 {
		return
	}
	// 現れるときと消えるときは暗くする
	power := math.Sin(math.Pi * float64(m.life) / meteorLife)
	const tail = 9
	for i := 0; i < tail; i++ {
		back := float64(i) * 0.5
		x, y := int(m.x-m.vx*back), int(m.y-m.vy*back)
		if x < 0 || y < 0 || x >= s.w || y >= s.h {
			continue
		}
		b := power * (1 - float64(i)/tail) * s.view[y][x]
		if b < 0.1 {
			continue
		}
		base := canvas[y][x]
		if base == unpainted {
			base = rgb{}
		}
		canvas[y][x] = mix(base, 1, rgb{215, 228, 255}, b*0.8)
	}
}

// paintBehind は、描き終わった炎や煙の後ろに、夜空の光を足す。
// transparent なら、光は足さず、空の見え方だけを調べる。
func (s *sky) paintBehind(canvas [][]rgb, covered func(x, y int) bool, transparent bool) {
	s.dimmest = 0.1
	if transparent {
		s.dimmest = 0.3 // 明るい背景の上では、暗い星が黒い点に見えてしまう
	}
	for y := range canvas {
		for x, c := range canvas[y] {
			view := 1.0
			switch {
			case covered(x, y):
				view = 0
			case c != unpainted:
				view = 1 - clamp01(max(c.r, c.g, c.b)/hiddenBy)
			}
			s.view[y][x] = view
			if !transparent && view > 0 {
				canvas[y][x] = mix(c, 1, s.light[y][x], view)
			}
		}
	}
}

// glyph は、絵の上に置く1文字。
type glyph struct {
	mark  rune
	color rgb
}

// 点字の文字は、1マスを横2×縦4に分けた点の組み合わせでできている。
// dots[縦][横] は、その点に当たる数。足し合わせると、1文字に複数の点を打てる。
var dots = [4][2]rune{{0x01, 0x08}, {0x02, 0x10}, {0x04, 0x20}, {0x40, 0x80}}

const (
	braille = 0x2800 // 点が1つもない点字の文字
	bigStar = '•'
)

// glyphs は、いま見えている星を、行と列から引ける形で返す。
func (s *sky) glyphs() map[[2]int]glyph {
	cos, sin := s.turn()
	marks := map[[2]int]glyph{}
	power := map[[2]int]float64{}

	for _, st := range s.stars {
		x := s.poleX + st.x*cos - st.y*sin
		y := s.poleY + st.x*sin + st.y*cos
		if x < 0 || y < 0 || x >= float64(s.w) || y >= float64(s.h) {
			continue
		}
		low := y / float64(s.h) // 上で 0、地面で 1

		// 地平線に近いほど空気を長く通るので、強く瞬き、暗く、赤っぽくなる
		shake := 0.12 + 0.5*low
		twinkle := 1 + shake*(2*noise(s.time*0.16+st.seed, st.seed)-1)
		b := min(st.bright*twinkle*(1-0.75*low*low)*starPower, 1) * s.view[int(y)][int(x)]
		if b < s.dimmest {
			continue
		}

		at := [2]int{int(y) / 2, int(x)}
		dotX, dotY := int(x*2)%2, int(y*2)%4
		g := marks[at]
		switch {
		case st.bright > 0.8: // 特に明るい星は、大きな丸い点にする
			g.mark = bigStar
		case g.mark != bigStar:
			g.mark |= braille | dots[dotY][dotX]
		}
		if b > power[at] { // 同じマスに星が重なったら、明るいほうの色にする
			power[at] = b
			g.color = rgb{st.color.r * b, st.color.g * b * (1 - 0.15*low), st.color.b * b * (1 - 0.35*low)}
		}
		marks[at] = g
	}
	return marks
}
