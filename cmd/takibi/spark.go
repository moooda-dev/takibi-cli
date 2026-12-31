package main

import "math/rand"

// spark は、舞い上がる火の粉。
type spark struct {
	x, y   float64
	vx, vy float64  // 1コマで進む量。vy は上向きが正
	life   int      // 残りのコマ数
	span   int      // 生まれたときの寿命
	trail  [3]point // 少し前にいた場所。新しい順
}

type point struct{ x, y float64 }

// newSpark は、薪のあたりから火の粉を1つ飛ばす。power は勢い、pace は大きさに合わせた速さの倍率。
func newSpark(w, h int, size, power, pace float64) spark {
	s := spark{
		x:    float64(w-1)/2 + (rand.Float64()*2-1)*size*0.4,
		y:    float64(h-1) - rand.Float64()*size*0.6,
		vx:   (rand.Float64()*2 - 1) * 0.35 * power * pace,
		vy:   (0.4 + 0.5*rand.Float64()) * power * pace,
		span: int(float64(14+rand.Intn(32)) * pace),
	}
	s.life = s.span
	for i := range s.trail {
		s.trail[i] = point{s.x, s.y}
	}
	return s
}

// emit は、このコマで生まれる火の粉を足す。炎の大きさ level と CPU の忙しさ busy（どちらも 0〜1）が大きいほど多い。
func emit(sparks []spark, w, h int, size, level, busy, pace float64) []spark {
	scale := min(size/17, 1.5) // 小さい焚き火では数も減らす
	if rand.Float64() < (0.06+0.35*level+0.8*busy)*scale {
		sparks = append(sparks, newSpark(w, h, size, 1, pace))
	}
	// 薪が爆ぜて、まとめて飛ぶ
	if rand.Float64() < 0.004+0.012*level+0.04*busy {
		for n := 3 + rand.Intn(int(4+8*scale)); n > 0; n-- {
			sparks = append(sparks, newSpark(w, h, size, 1.4, pace))
		}
	}
	return sparks
}

// fly は、火の粉を1コマ進め、燃え尽きたものと画面の外に出たものを取り除く。
func fly(sparks []spark, w int, flow *fluid) []spark {
	alive := sparks[:0] // 同じスライスを使い回し、残すものだけ前から詰める
	for _, s := range sparks {
		copy(s.trail[1:], s.trail[:])
		s.trail[0] = point{s.x, s.y}

		s.vx += (rand.Float64()*2 - 1) * 0.09 // 軽いのでふらつく
		s.vx *= 0.93
		// 飛び出した勢いに、空気の流れを足して進む
		s.x += s.vx + sample(flow.u, s.x, s.y)*0.7
		s.y -= s.vy*0.6 - sample(flow.v, s.x, s.y)*0.5
		s.life--

		if s.life > 0 && s.y >= 0 && s.x >= 0 && s.x < float64(w) {
			alive = append(alive, s)
		}
	}
	return alive
}

// brightness は、火の粉の明るさ（0〜1）。燃え尽きるにつれて暗くなる。
func (s *spark) brightness() float64 {
	return float64(s.life) / float64(s.span)
}
