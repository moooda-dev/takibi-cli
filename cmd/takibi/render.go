package main

import (
	"fmt"
	"strings"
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

// render は、絵を1フレーム分の文字列にする。row, col は描き始める左上の位置（文字、1始まり）。
//
// marks は、絵の代わりに文字を置くマス（星）。なければ nil でよい。
//
// ▀ は「上半分だけ塗られた文字」。文字色が上半分、背景色が下半分の色になるので、
// 1文字で縦2ピクセルを描ける。そのため y は2つずつ進む。
func render(canvas [][]rgb, marks map[[2]int]glyph, row, col int) string {
	var sb strings.Builder // 文字列を少しずつ組み立てる道具

	for y := 0; y+1 < len(canvas); y += 2 {
		// カーソルをこの行の描き始めへ。画面は消さずに上書きするのでちらつかない
		fmt.Fprintf(&sb, "\x1b[%d;%dH", row+y/2, col)

		for x := range canvas[y] {
			top, bottom := canvas[y][x], canvas[y+1][x]

			if g, ok := marks[[2]int{y / 2, x}]; ok {
				bg := "\x1b[49m"
				if bottom != unpainted {
					bg = fmt.Sprintf("\x1b[48;2;%.0f;%.0f;%.0fm", bottom.r, bottom.g, bottom.b)
				}
				fmt.Fprintf(&sb, "%s\x1b[38;2;%.0f;%.0f;%.0fm%c", bg, g.color.r, g.color.g, g.color.b, g.mark)
				continue
			}

			// 38;2;R;G;B が文字色、48;2;R;G;B が背景色、49 が背景色の指定なし
			switch {
			case top == unpainted && bottom == unpainted:
				sb.WriteString("\x1b[49m ")
			case top == unpainted: // 下半分だけ塗る
				fmt.Fprintf(&sb, "\x1b[38;2;%.0f;%.0f;%.0fm\x1b[49m▄", bottom.r, bottom.g, bottom.b)
			case bottom == unpainted: // 上半分だけ塗る
				fmt.Fprintf(&sb, "\x1b[38;2;%.0f;%.0f;%.0fm\x1b[49m▀", top.r, top.g, top.b)
			default:
				fmt.Fprintf(&sb, "\x1b[38;2;%.0f;%.0f;%.0fm\x1b[48;2;%.0f;%.0f;%.0fm▀",
					top.r, top.g, top.b, bottom.r, bottom.g, bottom.b)
			}
		}
	}
	return sb.String()
}
