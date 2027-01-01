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

// 薪を組んで、火をつける流れ。組み始めてからの秒数で書く。
const (
	stackStart = 0.7  // 灰が片づき、最初の薪が落ちてくる
	stackGap   = 0.32 // 次の薪までの間隔
	dropTime   = 0.45 // 1本が落ちてくる長さ
	spreadTime = 4.0  // 火がついてから、いつもの大きさになるまでの長さ
	charTime   = 7.0  // 火がついてから、薪が焦げるまでの長さ
)

// phase は、焚き火がいまどの段階にあるか。
type phase int

const (
	burning  phase = iota // 燃えている
	dying                 // 火が消えていく。最後は灰だけになる
	lighting              // 薪を組んで、火をつけている
)

// levels は、火の様子を表す強さ。どれも 0〜1。
type levels struct {
	power float64 // 火元
	ember float64 // 熾火。炎が消えたあとも、しばらく赤く残る
	fume  float64 // 消えたあとに、薪や灰から昇る煙
	ash   float64 // 薪が灰になった割合
	fresh float64 // 薪の新しさ。1 なら、まだ焦げていない
}

// stage は、焚き火の段階と、その段階になってからの秒数。
// 火の様子は、すべてここから決まる。
type stage struct {
	phase phase
	time  float64
	from  levels  // 段階が変わったときの様子。途中で切り替えても、なめらかにつながる
	litAt float64 // 火がつく時刻。lighting のときだけ使う
}

// ramp は、t が from から to へ進むあいだに、0 から 1 へなめらかに増える。
func ramp(t, from, to float64) float64 {
	return ease(clamp01((t - from) / (to - from)))
}

// levels は、いまの火の様子を返す。
func (s stage) levels() levels {
	t, from := s.time, s.from
	switch s.phase {
	case dying:
		return levels{
			power: from.power * clamp01(1-t/fireOut),
			ember: from.ember * max(1-t/10.5, 0.14*(1-ramp(t, 20, smokeOut))),
			fume:  ramp(t, 1.6, 3.8) * (1 - 0.35*ramp(t, 8, 13)) * (1 - ramp(t, 20, smokeOut)),
			ash:   ramp(t, 4, 9),
			fresh: from.fresh,
		}
	case lighting:
		lit := t - s.litAt // 火がついてからの秒数
		swept := 1 - ramp(t, 0, stackStart)
		return levels{
			power: lerp(from.power, 1, ramp(lit, 0, spreadTime)),
			ember: lerp(from.ember, 1, ramp(lit, 0.3, 6)),
			fume:  from.fume * swept,
			ash:   from.ash * swept,
			fresh: from.fresh * (1 - ramp(lit, 0.5, charTime)),
		}
	}
	return levels{power: 1, ember: 1}
}

// flame は、火の様子に合わせた炎を返す。火をつけたばかりなら、細くて低い。
func (s stage) flame(f flame) (spread flame, power float64) {
	power = s.levels().power
	if s.phase != lighting {
		return f, power
	}
	f.width *= lerp(0.25, 1, power)
	f.cooling *= lerp(2.2, 1, power)
	return f, min(power*4, 1) // 小さくても、芯は熱い
}

// moving は、薪の見た目が変わっている途中なら true を返す。
func (s stage) moving() bool {
	switch s.phase {
	case dying:
		return s.time >= fallStart && s.time < ashDone+0.5
	case lighting:
		return true
	}
	return false
}

// stacking は、薪を組んでいる途中なら true を返す。
func (s stage) stacking() bool { return s.phase == lighting && s.time < s.litAt }

// fromGround は、薪を低い順に並べたときの、番号の一覧を返す。
func fromGround(logs []log) []int {
	order := make([]int, len(logs))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		return cmp.Compare(logs[a].bottom(), logs[b].bottom())
	})
	return order
}

// stackTime は、薪を全部組んで、火をつけるまでの秒数。
func stackTime(logs []log) float64 {
	return stackStart + stackGap*float64(len(logs)-1) + dropTime + 0.6
}

// pile は、組み始めて t 秒たったときの、積まれていく薪を返す。height は落とし始める高さ。
func pile(logs []log, t, height float64) []log {
	stacked := slices.Clone(logs)
	for n, i := range fromGround(logs) { // 下の薪から積む
		p := clamp01((t - stackStart - stackGap*float64(n)) / dropTime)
		up := height * (1 - p*p) // 重さで、だんだん速く落ちる
		if p == 0 {
			up = height * 2 // 順番が来るまでは、画面の外で待つ
		}
		stacked[i].footY += up
		stacked[i].tipY += up
	}
	return stacked
}

// fallAt は、薪ごとの倒れ始める時刻を返す。下の薪から順に倒れるので、上の薪が宙に浮かない。
func fallAt(logs []log) []float64 {
	// 立てかけた薪は、ばらばらに倒れる。積んだ薪は、下が抜けると続けて崩れる
	gap := 0.15
	if logs[0].leaning() {
		gap = 0.45
	}
	at := make([]float64, len(logs))
	for n, i := range fromGround(logs) {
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

// crumble は、薪を白く灰にしながら砕く。t は消し始めてからの秒数。
func crumble(wood [][]woodPixel, size, t float64) {
	k := size / 17 // 標準の大きさに対する倍率。模様の細かさをそろえる
	white, broken := ramp(t, 4, 9), ramp(t, 5.8, ashDone)
	for y := range wood {
		for x := range wood[y] {
			p := &wood[y][x]
			if !p.covered {
				continue
			}
			fx, fy := float64(x)/k, float64(y)/k
			n := 0.65*noise(fx*0.55+7, fy*0.7) + 0.35*noise(fx*1.3, fy*1.3+40)
			p.ash = clamp01((white*1.5 - n) * 2.5)
			if broken >= 1 || n < broken*1.05 {
				*p = woodPixel{}
			}
		}
	}
}

// heap は、灰の山を描く。まだ灰になっていない薪は、山の手前に残す。
// amount は山の大きさ（0〜1）。
func heap(wood [][]woodPixel, size, amount float64) {
	h, w, k := len(wood), len(wood[0]), size/17
	for x := range w {
		top := ashTop(x, w, size) * amount
		for y := h - 1; y >= 0 && float64(h-1-y) < top; y-- {
			p := &wood[y][x]
			if p.covered && p.ash < 0.6 {
				continue
			}
			fx, fy, depth := float64(x)/k, float64(y)/k, top-float64(h-1-y)
			*p = woodPixel{
				covered: true,
				ash:     1,
				tone:    0.5 + 0.62*noise(fx*0.9+3, fy*0.9+11) + 0.14*clamp01(1-depth/2), // 表面は少し明るい
				crack:   clamp01((noise(fx*0.7+31, fy*0.7) - 0.66) * 7),
			}
		}
	}
}

// renew は、薪を新しく見せる。新しいほど、焦げも割れ目も少ない。fresh は新しさ（0〜1）。
func renew(wood [][]woodPixel, fresh float64) {
	for y := range wood {
		for x := range wood[y] {
			wood[y][x].char *= 1 - 0.85*fresh
			wood[y][x].crack *= 1 - fresh
		}
	}
}

// ashTop は、灰の山の、横の位置 x での高さ（ピクセル）。
func ashTop(x, w int, size float64) float64 {
	d := (float64(x) - float64(w-1)/2) / (size * 1.12)
	return size * 0.30 * max(1-d*d, 0) * (0.72 + 0.5*noise(float64(x)/size*5.6, 77))
}
