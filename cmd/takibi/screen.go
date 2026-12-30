package main

import (
	"fmt"
	"strings"
	"time"
)

// 画面の大きさは固定。標準的な 80×24 のターミナルに収まるようにする。
const screenCols = 80

// layout は、モードごとの焚き火の大きさと置き場所。
type layout struct {
	width, height int     // グリッドの大きさ（ピクセル）。縦は1文字で2ピクセル
	row, col      int     // 左上の位置（文字、1始まり）
	woodSize      float64 // 薪の組みの高さ（ピクセル）
	small, big    flame   // メモリ使用率が低いとき・高いときの炎
}

// 集中中：タイマーが主役。焚き火はその下に小さく置く。
var focusLayout = layout{
	width: 44, height: 26, row: 10, col: 19,
	woodSize: 8,
	small:    flame{width: 3.2, cooling: 0.046},
	big:      flame{width: 5.2, cooling: 0.019},
}

// 休憩中と鑑賞モード：焚き火を画面いっぱいに広げる。
var restLayout = layout{
	width: 80, height: 46, row: 1, col: 1,
	woodSize: 17,
	small:    flame{width: 5.8, cooling: 0.027},
	big:      flame{width: 10.5, cooling: 0.010},
}

// flameAt は、small と big の間の炎を作る。level は 0（small）〜 1（big）。
func (l layout) flameAt(level float64) flame {
	return flame{
		width:   l.small.width + (l.big.width-l.small.width)*level,
		cooling: l.small.cooling + (l.big.cooling-l.small.cooling)*level,
	}
}

func layoutOf(m mode) layout {
	if m == focus {
		return focusLayout
	}
	return restLayout
}

// digits は、集中中のタイマー用の文字。# のところを塗る。
var digits = map[rune][5]string{
	'0': {"###", "# #", "# #", "# #", "###"},
	'1': {" # ", "## ", " # ", " # ", "###"},
	'2': {"###", "  #", "###", "#  ", "###"},
	'3': {"###", "  #", "###", "  #", "###"},
	'4': {"# #", "# #", "###", "  #", "  #"},
	'5': {"###", "#  ", "###", "  #", "###"},
	'6': {"###", "#  ", "###", "# #", "###"},
	'7': {"###", "  #", "  #", "  #", "  #"},
	'8': {"###", "# #", "###", "# #", "###"},
	'9': {"###", "# #", "###", "  #", "###"},
	':': {" ", "#", " ", "#", " "},
}

// renderTimer は、残り時間を描く。集中中は炎の上に、休憩中は一番下の行に控えめに。
func renderTimer(p *pomodoro, now time.Time, bg string) string {
	clock := p.clock(now)
	var sb strings.Builder

	if p.mode == rest {
		return bottomLine("休憩 "+clock, "130;100;80", bg)
	}

	fmt.Fprintf(&sb, "\x1b[4;%dH%s\x1b[38;2;170;130;100m集中", (screenCols-4)/2+1, bg)
	sb.WriteString("\x1b[38;2;255;200;130m")

	// 炎と同じく1文字で縦2ピクセル描くので、5段の数字が3行に収まる
	for i := 0; i < 5; i += 2 {
		var line strings.Builder
		width := 0
		for n, c := range clock {
			if n > 0 {
				line.WriteString(" ")
				width++
			}
			for x := range digits[c][i] {
				top := digits[c][i][x] == '#'
				bottom := i+1 < 5 && digits[c][i+1][x] == '#'
				line.WriteString(halfBlock(top, bottom))
				width++
			}
		}
		fmt.Fprintf(&sb, "\x1b[%d;%dH%s", 6+i/2, (screenCols-width)/2+1, line.String())
	}
	return sb.String()
}

// renderStatus は、一番下の行にメモリ使用率と、その内訳を描く。集中中と鑑賞モードで使う。
func renderStatus(m *memory, apps []app, bg string) string {
	text, color := "メモリ --%", "130;100;80"
	if m.known {
		// 切り捨てで表示する。「90%」と出たときには必ず警告も出ている
		text = fmt.Sprintf("メモリ %d%%", int(m.smooth))
	}
	if m.warning() {
		text += " 残りわずか"
		color = "255;70;40"
	}
	// 内訳は、画面の幅に入るところまで足す
	separator := "｜"
	for _, a := range apps {
		more := separator + a.label()
		if cells(text+more) > screenCols {
			break
		}
		text += more
		separator = " / "
	}

	return bottomLine(text, color, bg)
}

// bottomLine は、一番下の行の中央に text を描く。
// 前より短くなっても古い文字が残らないよう、左右を空白で埋める。
func bottomLine(text, color, bg string) string {
	space := max(screenCols-cells(text), 0)
	left := space / 2
	return fmt.Sprintf("\x1b[24;1H%s\x1b[38;2;%sm%s%s%s",
		bg, color, strings.Repeat(" ", left), text, strings.Repeat(" ", space-left))
}

// halfBlock は、上半分・下半分を塗るかどうかに合う文字を返す。
func halfBlock(top, bottom bool) string {
	switch {
	case top && bottom:
		return "█"
	case top:
		return "▀"
	case bottom:
		return "▄"
	}
	return " "
}
