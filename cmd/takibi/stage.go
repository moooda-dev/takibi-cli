package main

import (
	"cmp"
	"math"
	"slices"
)

// 火が消えていく流れ。消し始めてからの秒数で書く。
const (
	fireOut   = 3.2  // 炎が消える
	fallStart = 2.8  // 薪が倒れ始める
	fallTime  = 0.75 // 1本が倒れきるまでの長さ
	ashDone   = 10.6 // 全部が灰になる
	smokeOut  = 75.0 // 灰から昇る煙が消える
)

// phase は、焚き火がいまどの段階にあるか。
type phase int

const (
	burning phase = iota // 燃えている
	dying                // 火が消えていく。最後は灰だけになる
)

// stage は、焚き火の段階と、その段階になってからの秒数。
// 炎や煙の強さは、すべてこの2つから決まる。
type stage struct {
	phase phase
	time  float64
}

// ramp は、t が from から to へ進むあいだに、0 から 1 へなめらかに増える。
func ramp(t, from, to float64) float64 {
	return ease(clamp01((t - from) / (to - from)))
}

// power は、火元の強さ（0〜1）。
func (s stage) power() float64 {
	if s.phase == dying {
		return clamp01(1 - s.time/fireOut)
	}
	return 1
}

// ember は、熾火の強さ（0〜1）。炎が消えたあとも、しばらく赤く残る。
func (s stage) ember() float64 {
	if s.phase == dying {
		return max(1-s.time/10.5, 0.14*(1-ramp(s.time, 20, smokeOut)))
	}
	return 1
}

// fume は、消えたあとに薪や灰から昇る煙の強さ（0〜1）。
func (s stage) fume() float64 {
	if s.phase == dying {
		return ramp(s.time, 1.6, 3.8) * (1 - 0.35*ramp(s.time, 8, 13)) * (1 - ramp(s.time, 20, smokeOut))
	}
	return 0
}

// ash は、薪が灰になった割合（0〜1）。
func (s stage) ash() float64 {
	if s.phase == dying {
		return ramp(s.time, 4, 9)
	}
	return 0
}

// moving は、薪の形が変わっている途中なら true を返す。
func (s stage) moving() bool {
	return s.phase == dying && s.time >= fallStart && s.time < ashDone+0.5
}

// fallAt は、薪ごとの倒れ始める時刻を返す。下の薪から順に倒れるので、上の薪が宙に浮かない。
func fallAt(logs []log) []float64 {
	order := make([]int, len(logs))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		return cmp.Compare(logs[a].bottom(), logs[b].bottom())
	})
	// 立てかけた薪は、ばらばらに倒れる。積んだ薪は、下が抜けると続けて崩れる
	gap := 0.15
	if logs[0].leaning() {
		gap = 0.45
	}
	at := make([]float64, len(logs))
	for n, i := range order {
		at[i] = fallStart + gap*float64(n)
	}
	return at
}

// bottom は、薪のいちばん低いところの高さ。
func (l log) bottom() float64 { return min(l.footY, l.tipY) }

// leaning は、立てかけた薪なら true を返す。
func (l log) leaning() bool { return math.Abs(l.tipY-l.footY) > 0.3 }

// collapse は、消し始めて t 秒たったときの、倒れていく薪を返す。
func collapse(logs []log, t float64) []log {
	at := fallAt(logs)
	fallen := slices.Clone(logs) // 元の組み方を書き換えないように、写してから動かす
	for i := range fallen {
		l := &fallen[i]
		p := (t - at[i]) / fallTime
		if p <= 0 {
			continue
		}
		fall := p * p // 重さで、だんだん速く落ちる
		if p > 1 {    // 地面で小さくはねて、止まる
			fall = 1 - 0.07*math.Abs(math.Sin((p-1)*5))*math.Exp(-(p-1)*3.5)
		}
		tipX := l.tipX
		if l.leaning() { // 先端が、根元の反対側へ倒れる
			tipX = l.footX*0.75 - math.Copysign(0.62+0.07*float64(i%3), l.footX)
		}
		l.tipX = lerp(l.tipX, tipX, fall)
		l.tipY = lerp(l.tipY, 0.07+0.045*float64(i%4), fall)
		l.footX *= 1 - 0.25*fall
		l.footY = lerp(l.footY, 0.03*float64(i%3), fall)
		l.thick *= 1 - 0.3*fall // 燃えて、細くなっている
	}
	return fallen
}

// landed は、前のコマの時刻 before から now までに、地面に落ちた薪の本数を返す。
func landed(logs []log, before, now float64) int {
	count := 0
	for _, at := range fallAt(logs) {
		if end := at + fallTime; before < end && end <= now {
			count++
		}
	}
	return count
}

// crumble は、薪を白く灰にしながら砕き、その下に灰の山を盛る。t は消し始めてからの秒数。
func crumble(wood [][]woodPixel, size, t float64) {
	h, w := len(wood), len(wood[0])
	k := size / 17 // 標準の大きさに対する倍率。模様の細かさをそろえる
	white, broken := ramp(t, 4, 9), ramp(t, 5.8, ashDone)
	for y := range wood {
		for x := range wood[y] {
			p := &wood[y][x]
			fx, fy := float64(x)/k, float64(y)/k
			if p.covered {
				n := 0.65*noise(fx*0.55+7, fy*0.7) + 0.35*noise(fx*1.3, fy*1.3+40)
				p.ash = clamp01((white*1.5 - n) * 2.5)
				if broken >= 1 || n < broken*1.05 {
					*p = woodPixel{}
				}
			}
			depth := ashTop(x, w, size)*ramp(t, 4.2, 9.7) - float64(h-1-y)
			if depth <= 0 || p.covered && p.ash < 0.6 && broken < 0.5 {
				continue
			}
			*p = woodPixel{
				covered: true,
				ash:     1,
				tone:    0.5 + 0.62*noise(fx*0.9+3, fy*0.9+11) + 0.14*clamp01(1-depth/2), // 表面は少し明るい
				crack:   clamp01((noise(fx*0.7+31, fy*0.7) - 0.66) * 7),
			}
		}
	}
}

// ashTop は、灰の山の、横の位置 x での高さ（ピクセル）。
func ashTop(x, w int, size float64) float64 {
	d := (float64(x) - float64(w-1)/2) / (size * 1.12)
	return size * 0.30 * max(1-d*d, 0) * (0.72 + 0.5*noise(float64(x)/size*5.6, 77))
}
