package main

import (
	"math"
	"math/rand"
)

// 星空の見た目を決めるつまみ。
const (
	starCount  = 90          // 星の数
	starPower  = 1.0         // 星の明るさ（0〜1）
	hiddenBy   = 45.0        // 後ろの色がこの明るさ（0〜255）になると、星は見えなくなる
	meteorWait = fps * 60    // 流れ星が流れる間隔の平均（コマ数）
	meteorLife = fps * 2 / 3 // 流れ星が見えている長さ（コマ数）
)

// starColors は星の色。青白い星、白い星、あたたかい色の星。
var starColors = []rgb{{190, 210, 255}, {235, 240, 255}, {255, 248, 235}, {255, 215, 170}}

// star は、1つの星。位置はピクセルではなく、文字の行と列で持つ。
type star struct {
	row, col int
	mark     rune
	color    rgb
	bright   float64 // もとの明るさ（0〜1）
	seed     float64 // 瞬き方を星ごとに変えるための値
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
	w, h   int // ピクセル単位の大きさ
}

// newSky は、w×h ピクセルの星空を作る。
func newSky(w, h int) *sky {
	s := &sky{w: w, h: h}
	taken := map[[2]int]bool{}
	rows := h / 2
	for i := 0; i < starCount; i++ {
		// 1.4乗すると 0 に近い値が少し増えるので、上のほうに多く集まる
		height := math.Pow(rand.Float64(), 1.4)
		row, col := int(height*float64(rows)*0.85), rand.Intn(w)
		if taken[[2]int{row, col}] {
			continue
		}
		taken[[2]int{row, col}] = true

		// ほとんどは暗い星で、明るい星は少しだけ
		bright := 0.42 + 0.58*math.Pow(rand.Float64(), 2.5)
		mark := '·'
		switch {
		case bright > 0.8:
			mark = '*'
		case rand.Intn(3) == 0:
			mark = '.' // 高さの違う点を混ぜて、行の並びを目立たなくする
		}
		s.stars = append(s.stars, star{
			row: row, col: col, mark: mark,
			color:  starColors[rand.Intn(len(starColors))],
			bright: bright,
			seed:   rand.Float64() * 1000,
		})
	}
	return s
}

// update は、星空を1コマ進める。
func (s *sky) update() {
	s.time++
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
		vx: side * (1.6 + 0.8*rand.Float64()), vy: 0.5 + 0.4*rand.Float64(),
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
		b := power * (1 - float64(i)/tail) * seen(canvas[y][x])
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

// seen は、その色の手前にあるものを透かして、星がどれだけ見えるか（0〜1）を返す。
func seen(c rgb) float64 {
	if c == unpainted {
		return 1
	}
	return 1 - clamp01(max(c.r, c.g, c.b)/hiddenBy)
}

// glyph は、絵の上に置く1文字。
type glyph struct {
	mark  rune
	color rgb
}

// glyphs は、いま見えている星を、行と列から引ける形で返す。
func (s *sky) glyphs(canvas [][]rgb, wood [][]woodPixel) map[[2]int]glyph {
	marks := make(map[[2]int]glyph, len(s.stars))
	for _, st := range s.stars {
		y := st.row * 2 // 1文字は縦2ピクセル
		if wood[y][st.col].covered || wood[y+1][st.col].covered {
			continue
		}
		// 上下どちらかが明るければ隠れる
		visible := min(seen(canvas[y][st.col]), seen(canvas[y+1][st.col]))
		twinkle := 0.6 + 0.6*noise(s.time*0.05+st.seed, st.seed)
		b := min(st.bright*twinkle*starPower, 1) * visible
		if b < 0.06 {
			continue
		}
		marks[[2]int{st.row, st.col}] = glyph{st.mark, rgb{st.color.r * b, st.color.g * b, st.color.b * b}}
	}
	return marks
}
