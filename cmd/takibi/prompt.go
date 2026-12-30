package main

import "time"

const (
	keyEnter     = '\r'
	keyEsc       = 0x1b
	keyBackspace = 0x7f
	keyCtrlH     = 0x08 // Backspace がこちらで届くターミナルもある
	keyCtrlU     = 0x15 // 入力を全部消す

	messageTime = 4 * time.Second // 結果を表示しておく長さ
)

// prompt は、一番下の行に出る入力欄と、その結果の表示。
type prompt struct {
	open  bool
	label string // 入力欄の前に出す文字
	text  string

	message string
	failed  bool // message や label がエラーなら true
	until   time.Time
}

// start は、入力欄を開く。
func (p *prompt) start() {
	p.open, p.label, p.text, p.message, p.failed = true, ": ", "", "", false
}

// say は、しばらくのあいだ message を表示する。
func (p *prompt) say(message string, failed bool, now time.Time, d time.Duration) {
	p.message, p.failed, p.until = message, failed, now.Add(d)
}

// press は、入力欄を開いているときのキーを受け取る。
// Enter が押されたら、入力された文字列と true を返す。
func (p *prompt) press(key byte) (string, bool) {
	switch {
	case key == keyEnter || key == '\n':
		p.open = false
		return p.text, true
	case key == keyEsc:
		p.open = false
	case key == keyBackspace || key == keyCtrlH:
		if p.text != "" {
			p.text = p.text[:len(p.text)-1]
		}
	case key == keyCtrlU:
		p.text = ""
	case key >= ' ' && key < 0x7f && cells(p.label+p.text)+2 <= screenCols: // 打つ文字とカーソルのぶん
		p.text += string(rune(key)) // 使うのは半角の英数字と記号だけ
	}
	return "", false
}

// line は、一番下の行に出す文字と色を返す。出すものがなければ ok は false。
func (p *prompt) line(now time.Time) (text, color string, ok bool) {
	switch {
	case p.open && p.failed:
		return p.label + p.text + "█", "255;110;70", true
	case p.open:
		return p.label + p.text + "█", "255;200;130", true
	case p.message == "" || !now.Before(p.until):
		return "", "", false
	case p.failed:
		return p.message, "255;110;70", true
	}
	return p.message, "190;150;115", true
}
