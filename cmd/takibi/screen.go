package main

import (
	"fmt"
	"strings"
	"time"
)

const (
	screenCols, screenRows = 80, 24 // 標準的なターミナルの大きさ。ここでの見た目を基準にする
	minCols, minRows       = 40, 14 // これより小さいと描けない
	maxScale               = 2.2    // 焚き火を拡大する上限。計算が重くなりすぎないようにする
)

// layout は、画面の大きさとモードから決まる、焚き火の大きさと置き場所。
type layout struct {
	cols, rows    int // 画面の大きさ（文字）
	width, height int // 絵の大きさ（ピクセル）。縦は1文字で2ピクセル
	row, col      int // 絵の左上の位置（文字、1始まり）
	timerRow      int // 集中中のタイマーを描き始める行

	// 炎を計算する範囲（ピクセル）。絵の下端の中央に置く。
	// 星空は絵の全体に広がるが、炎の計算は重いので、必要なところだけにする
	boxW, boxH, boxX, boxY int

	scale      float64 // 標準の大きさに対する、焚き火の倍率
	woodSize   float64 // 薪の組みの高さ（ピクセル）
	small, big flame   // メモリ使用率が低いとき・高いときの炎
}

// layoutOf は、モードと画面の大きさ（文字）から、配置を決める。
func layoutOf(m mode, cols, rows int) layout {
	cols, rows = max(cols, minCols), max(rows, minRows)
	if m == focus {
		return focusLayout(cols, rows)
	}
	return fullLayout(cols, rows)
}

// focusLayout は、集中中の配置。タイマーが主役で、焚き火はその下に小さく置く。
func focusLayout(cols, rows int) layout {
	const heading = 6 // 見出し、空き、数字3行、空き
	k := min(float64(cols)/screenCols, float64(rows)/screenRows, 1.6)
	l := layout{
		cols: cols, rows: rows, scale: k, woodSize: 8 * k,
		width:  min(int(44*k), cols),
		height: 2 * min(int(13*k), rows-1-heading),
		small:  flame{width: 3.2 * k, cooling: 0.046},
		big:    flame{width: 5.2 * k, cooling: 0.019},
	}
	// タイマーと焚き火をひとまとまりにして、上下左右の中央へ
	l.timerRow = max((rows-1-heading-l.height/2)/2+1, 1)
	l.row, l.col = l.timerRow+heading, (cols-l.width)/2+1
	l.boxW, l.boxH = l.width, l.height
	return l
}

// fullLayout は、休憩中と鑑賞モードの配置。一番下の行だけを残して、画面いっぱいに広げる。
func fullLayout(cols, rows int) layout {
	l := layout{cols: cols, rows: rows, width: cols, height: 2 * (rows - 1), row: 1, col: 1}
	k := min(float64(cols)/screenCols, float64(l.height)/46, maxScale)
	l.scale, l.woodSize = k, 17*k
	l.small = flame{width: 5.8 * k, cooling: 0.027}
	l.big = flame{width: 10.5 * k, cooling: 0.010}
	l.boxW, l.boxH = min(int(80*k), l.width), min(int(56*k), l.height)
	l.boxX, l.boxY = (l.width-l.boxW)/2, l.height-l.boxH
	return l
}

// flameAt は、small と big の間の炎を作る。level は 0（small）〜 1（big）。
func (l layout) flameAt(level float64) flame {
	return flame{
		width:   lerp(l.small.width, l.big.width, level),
		cooling: lerp(l.small.cooling, l.big.cooling, level),
	}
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
func (l layout) renderTimer(p *pomodoro, now time.Time, bg string) string {
	clock := p.clock(now)
	var sb strings.Builder

	if p.mode == rest {
		return l.bottomLine("Break "+clock, "130;100;80", bg)
	}

	const title = "Focus"
	fmt.Fprintf(&sb, "\x1b[%d;%dH%s\x1b[38;2;170;130;100m%s", l.timerRow, (l.cols-len(title))/2+1, bg, title)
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
		fmt.Fprintf(&sb, "\x1b[%d;%dH%s", l.timerRow+2+i/2, (l.cols-width)/2+1, line.String())
	}
	return sb.String()
}

// renderStatus は、一番下の行に、CPU 使用率、メモリ使用率、メモリの内訳を描く。集中中と鑑賞モードで使う。
func (l layout) renderStatus(c *cpu, m *memory, apps []app, bg string) string {
	text, color := "Memory --%", "130;100;80"
	if m.known {
		// 切り捨てで表示する。「90%」と出たときには必ず警告も出ている
		text = fmt.Sprintf("Memory %d%%", int(m.smooth))
	}
	text = c.label() + "  " + text // メモリの内訳とまぎれないよう、CPU は左に置く
	if m.warning() {
		text += " (low)"
		color = "255;70;40"
	}
	// 内訳は、画面の幅に入るところまで足す
	separator := " | "
	for _, a := range apps {
		more := separator + a.label()
		if cells(text+more) > l.cols {
			break
		}
		text += more
		separator = " / "
	}

	return l.bottomLine(text, color, bg)
}

// bottomLine は、一番下の行の中央に text を描く。
// 前より短くなっても古い文字が残らないよう、左右を空白で埋める。
func (l layout) bottomLine(text, color, bg string) string {
	text = shorten(text, l.cols)
	space := l.cols - cells(text)
	left := space / 2
	return fmt.Sprintf("\x1b[%d;1H%s\x1b[38;2;%sm%s%s%s",
		l.rows, bg, color, strings.Repeat(" ", left), text, strings.Repeat(" ", space-left))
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
