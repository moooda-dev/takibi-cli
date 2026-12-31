package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const statusColor = "130;100;80" // 使用率や休憩の残り時間の、控えめな色

const (
	screenCols, screenRows = 80, 24 // 標準的なターミナルの大きさ。ここでの見た目を基準にする
	minCols, minRows       = 40, 14 // これより小さいと描けない
	statusRows             = 2      // CPU とメモリの使用率を出す行数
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
	switch m {
	case focus:
		return focusLayout(cols, rows)
	case watching:
		return fullLayout(cols, rows, statusRows)
	}
	return fullLayout(cols, rows, 1) // 休憩中は、残り時間の1行だけ
}

// focusLayout は、集中中の配置。タイマーが主役で、焚き火はその下に小さく置く。
func focusLayout(cols, rows int) layout {
	const heading = 6 // 見出し、空き、数字3行、空き
	k := min(float64(cols)/screenCols, float64(rows)/screenRows, 1.6)
	l := layout{
		cols: cols, rows: rows, scale: k, woodSize: 8 * k,
		width:  min(int(44*k), cols),
		height: 2 * min(int(13*k), rows-statusRows-heading),
		small:  flame{width: 3.2 * k, cooling: 0.046},
		big:    flame{width: 5.2 * k, cooling: 0.019},
	}
	// タイマーと焚き火をひとまとまりにして、上下左右の中央へ
	l.timerRow = max((rows-statusRows-heading-l.height/2)/2+1, 1)
	l.row, l.col = l.timerRow+heading, (cols-l.width)/2+1
	l.boxW, l.boxH = l.width, l.height
	return l
}

// fullLayout は、休憩中と鑑賞モードの配置。下の bottom 行だけを残して、画面いっぱいに広げる。
func fullLayout(cols, rows, bottom int) layout {
	l := layout{cols: cols, rows: rows, width: cols, height: 2 * (rows - bottom), row: 1, col: 1}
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
	clock, state, color := p.clock(now), "", "255;200;130"
	if p.paused() {
		state, color = " (paused)", "150;115;85" // 数字も暗くして、止まっていることを伝える
	}
	var sb strings.Builder

	if p.mode == rest {
		return l.bottomLine(fmt.Sprintf("Break %s | %d done%s", clock, p.done, state), statusColor, bg)
	}

	title := fmt.Sprintf("Work #%d%s", p.done+1, state) // 終わった数の次が、いまの回
	sb.WriteString(l.centered(l.timerRow, title, "170;130;100", bg))
	fmt.Fprintf(&sb, "\x1b[38;2;%sm", color)

	lines, width := bigText(clock)
	for i, line := range lines {
		fmt.Fprintf(&sb, "\x1b[%d;%dH%s", l.timerRow+2+i, (l.cols-width)/2+1, line)
	}
	return sb.String()
}

// bigText は、数字を digits の大きな文字にする。3行の文字列と、その幅を返す。
func bigText(text string) (lines [3]string, width int) {
	// 炎と同じく1文字で縦2ピクセル描くので、5段の数字が3行に収まる
	for row := range lines {
		var line strings.Builder
		for n, c := range text {
			if n > 0 {
				line.WriteString(" ")
			}
			for x := range digits[c][0] {
				top := digits[c][row*2][x] == '#'
				bottom := row*2+1 < 5 && digits[c][row*2+1][x] == '#'
				line.WriteString(halfBlock(top, bottom))
			}
		}
		lines[row] = line.String()
	}
	return lines, cells(lines[0])
}

// renderResult は、ポモドーロの結果を、中央の焚き火と重ならないよう左上に描く。
// 左に終わった回数を大きく、右に時間を並べる。まわりに余白をとって、星や炎から浮かせる。
func (l layout) renderResult(r record, bg string) string {
	number, _ := bigText(strconv.Itoa(r.done))
	label := "pomodoros done"
	if r.done == 1 {
		label = "pomodoro done"
	}
	texts := [3]string{label, "Work   " + spellTotal(r.worked), "Break  " + spellTotal(r.rested)}

	textWidth := 0
	for _, text := range texts {
		textWidth = max(textWidth, cells(text))
	}
	const margin, gap = 3, 3
	width := margin + cells(number[0]) + gap + textWidth + margin
	row, col := 1+l.rows/12, min(1+l.cols/40, l.cols-width+1) // 狭い画面でも、右にはみ出さないように

	var sb strings.Builder
	sb.WriteString(bg)
	blank := strings.Repeat(" ", width)
	for i := range 5 {
		fmt.Fprintf(&sb, "\x1b[%d;%dH%s", row+i, col, blank)
	}
	for i, text := range texts {
		color := "170;130;100"
		if i == 0 {
			color = "255;200;130"
		}
		fmt.Fprintf(&sb, "\x1b[%d;%dH\x1b[38;2;255;200;130m%s\x1b[38;2;%sm%s%s",
			row+1+i, col+margin, number[i], color, strings.Repeat(" ", gap), text)
	}
	return sb.String()
}

// renderStatus は、下の2行に、CPU とメモリの使用率と、それぞれの内訳を描く。集中中と鑑賞モードで使う。
func (l layout) renderStatus(c *cpu, m *memory, apps breakdown, bg string) string {
	// %-6s は6文字になるまで右を、%4s は4文字になるまで左を空白で埋める。これで上下の数字がそろう
	upper := fmt.Sprintf("%-6s %4s", "CPU", c.percent())
	lower := fmt.Sprintf("%-6s %4s", "Memory", m.percent())
	if m.warning() {
		lower += " (low)"
	}
	upper, lower = l.addApps(upper, apps.cpu), l.addApps(lower, apps.memory)

	// 同じ幅にしてから中央に置くと、2行の左端がそろう
	width := max(cells(upper), cells(lower))
	upper += strings.Repeat(" ", width-cells(upper))
	lower += strings.Repeat(" ", width-cells(lower))
	return l.centered(l.rows-1, upper, statusColor, bg) + l.centered(l.rows, lower, m.color(), bg)
}

// addApps は、text の後ろに、画面の幅に入るところまで内訳を足す。
func (l layout) addApps(text string, apps []app) string {
	separator := " | "
	for _, a := range apps {
		more := separator + a.label()
		if cells(text+more) > l.cols {
			break
		}
		text += more
		separator = " / "
	}
	return text
}

// renderBrief は、下から2行目に使用率だけを描く。案内や入力欄が、一番下の行に出ているときに使う。
func (l layout) renderBrief(c *cpu, m *memory, bg string) string {
	text := "CPU " + c.percent() + "  Memory " + m.percent()
	if m.warning() {
		text += " (low)"
	}
	return l.centered(l.rows-1, text, m.color(), bg)
}

// bottomLine は、一番下の行の中央に text を描く。
func (l layout) bottomLine(text, color, bg string) string {
	return l.centered(l.rows, text, color, bg)
}

// centered は、上から row 行目の中央に text を描く。
// 前より短くなっても古い文字が残らないよう、左右を空白で埋める。
func (l layout) centered(row int, text, color, bg string) string {
	text = shorten(text, l.cols)
	space := l.cols - cells(text)
	left := space / 2
	return fmt.Sprintf("\x1b[%d;1H%s\x1b[38;2;%sm%s%s%s",
		row, bg, color, strings.Repeat(" ", left), text, strings.Repeat(" ", space-left))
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
