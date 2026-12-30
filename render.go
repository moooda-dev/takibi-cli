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
	{0.12, rgb{50, 6, 0}},      // 暗い赤
	{0.28, rgb{170, 30, 0}},    // 赤
	{0.45, rgb{245, 100, 5}},   // オレンジ
	{0.62, rgb{255, 185, 40}},  // 黄色
	{0.80, rgb{255, 245, 200}}, // 白熱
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

// render は、グリッドを1フレーム分の文字列にする。
//
// row, col は描き始める左上の位置（文字、1始まり）。
//
// ▀ は「上半分だけ塗られた文字」。文字色が上半分、背景色が下半分の色になるので、
// 1文字で縦2ピクセルを描ける。そのため y は2つずつ進む。
func render(heat [][]float64, row, col int) string {
	var sb strings.Builder // 文字列を少しずつ組み立てる道具

	for y := 0; y+1 < len(heat); y += 2 {
		// カーソルをこの行の描き始めへ。画面は消さずに上書きするのでちらつかない
		fmt.Fprintf(&sb, "\x1b[%d;%dH", row+y/2, col)

		for x := range heat[y] {
			top := colorOf(heat[y][x])
			bottom := colorOf(heat[y+1][x])

			// 38;2;R;G;B が文字色、48;2;R;G;B が背景色
			fmt.Fprintf(&sb, "\x1b[38;2;%.0f;%.0f;%.0fm\x1b[48;2;%.0f;%.0f;%.0fm▀",
				top.r, top.g, top.b, bottom.r, bottom.g, bottom.b)
		}
	}
	return sb.String()
}
