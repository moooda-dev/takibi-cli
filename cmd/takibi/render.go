package main

import (
	"fmt"
	"math"
	"strconv"
	"unicode/utf8"
)

// rgb は1つの色。関連する値をまとめたものが構造体（struct）。
type rgb struct {
	r, g, b float64 // それぞれ 0〜255
}

// colorStop は「この熱のときは、この色」という目印。
type colorStop struct {
	heat  float64
	color rgb
}

// palette は熱の低い順に並べる。目印の間の色は colorOf が混ぜて作る。
var palette = []colorStop{
	{0.00, rgb{0, 0, 0}},       // 真っ暗
	{0.07, rgb{50, 6, 0}},      // 暗い赤
	{0.17, rgb{170, 30, 0}},    // 赤
	{0.32, rgb{245, 100, 5}},   // オレンジ
	{0.50, rgb{255, 185, 40}},  // 黄色
	{0.74, rgb{255, 245, 200}}, // 白熱
}

// colorOf は、熱を色に変換する。
func colorOf(heat float64) rgb {
	for i := 1; i < len(palette); i++ {
		low, high := palette[i-1], palette[i]
		if heat < high.heat {
			// low から high までのどのあたりか（0〜1）
			t := (heat - low.heat) / (high.heat - low.heat)
			return rgb{
				low.color.r + (high.color.r-low.color.r)*t,
				low.color.g + (high.color.g-low.color.g)*t,
				low.color.b + (high.color.b-low.color.b)*t,
			}
		}
	}
	return palette[len(palette)-1].color
}

// redden は、緑と青を減らして色を赤く寄せる。amount は 0（そのまま）〜 1。
func redden(c rgb, amount float64) rgb {
	return rgb{c.r, c.g * (1 - 0.4*amount), c.b * (1 - 0.5*amount)}
}

// unpainted は「何も塗らない」という印。背景を透過にするとき、炎や薪のないところに使う。
var unpainted = rgb{-1, -1, -1}

// background は、背景の色を指定するエスケープ文字列を返す。
//
// ターミナルの透過や壁紙は、背景色を指定していないマスにだけ効く。
// そのため透過のときは、黒ではなく「指定なし」（49）にする。
func background(transparent bool) string {
	if transparent {
		return "\x1b[49m"
	}
	return "\x1b[48;2;0;0;0m"
}

// cell は、画面の1マスに出ているもの。
type cell struct {
	fg, bg rgb // 文字色と背景色。塗らないなら unpainted
	mark   rune
}

// newCell は、上下2ピクセルの色から1マスを作る。
//
// ▀ は「上半分だけ塗られた文字」。文字色が上半分、背景色が下半分の色になるので、
// 1文字で縦2ピクセルを描ける。
func newCell(top, bottom rgb) cell {
	switch {
	case top == unpainted && bottom == unpainted:
		return cell{unpainted, unpainted, ' '}
	case top == unpainted: // 下半分だけ塗る
		return cell{bottom, unpainted, '▄'}
	}
	return cell{top, bottom, '▀'}
}

// near は、見分けがつかないほど近い色なら true を返す。
func near(a, b rgb) bool {
	if a == unpainted || b == unpainted {
		return a == b
	}
	const slight = 2.5
	return math.Abs(a.r-b.r) < slight && math.Abs(a.g-b.g) < slight && math.Abs(a.b-b.b) < slight
}

// painter は、絵をターミナルに描く。前に描いたものを覚えておき、変わったマスだけを描き直す。
// 大きな画面を毎コマ全部描き直すと、ターミナルの処理が追いつかなくなるため。
type painter struct {
	shown [][]cell
}

// forget は、覚えているものを捨てる。画面を消したときに呼ぶ。次は全部描き直す。
func (p *painter) forget() { p.shown = nil }

// render は、絵を1フレーム分の文字列にする。row, col は描き始める左上の位置（文字、1始まり）。
// marks は、絵の代わりに文字を置くマス（星）。なければ nil でよい。
func (p *painter) render(canvas [][]rgb, marks map[[2]int]glyph, row, col int) string {
	rows := len(canvas) / 2
	fresh := len(p.shown) != rows || rows > 0 && len(p.shown[0]) != len(canvas[0])
	if fresh {
		p.shown = make([][]cell, rows)
		for y := range p.shown {
			p.shown[y] = make([]cell, len(canvas[0]))
		}
	}

	var out []byte
	unknown := rgb{-2, -2, -2}
	fg, bg := unknown, unknown // いまターミナルに指定してある色。同じなら指定し直さない

	for y := range p.shown { // 1文字で縦2ピクセル
		next := -1 // カーソルがある列。続きのマスを描くなら、動かさなくてよい
		for x := range p.shown[y] {
			c := newCell(canvas[y*2][x], canvas[y*2+1][x])
			if g, ok := marks[[2]int{y, x}]; ok {
				c = cell{g.color, canvas[y*2+1][x], g.mark}
			}
			old := p.shown[y][x]
			if !fresh && c.mark == old.mark && near(c.fg, old.fg) && near(c.bg, old.bg) {
				continue
			}
			p.shown[y][x] = c

			if next != x {
				out = fmt.Appendf(out, "\x1b[%d;%dH", row+y, col+x)
			}
			if c.fg != fg && c.mark != ' ' {
				out = appendColor(out, "38", c.fg)
				fg = c.fg
			}
			if c.bg != bg {
				out = appendColor(out, "48", c.bg)
				bg = c.bg
			}
			out = utf8.AppendRune(out, c.mark)
			next = x + 1
		}
	}
	return string(out)
}

// appendColor は、色を指定するエスケープ文字列を足す。
// kind は、文字色なら 38、背景色なら 48。背景色の unpainted は「指定なし」（49）になる。
func appendColor(out []byte, kind string, c rgb) []byte {
	if c == unpainted {
		return append(out, "\x1b[49m"...)
	}
	out = append(out, "\x1b["...)
	out = append(out, kind...)
	out = append(out, ";2"...)
	for _, v := range [3]float64{c.r, c.g, c.b} {
		out = append(out, ';')
		out = strconv.AppendInt(out, int64(v+0.5), 10)
	}
	return append(out, 'm')
}
