package main

import (
	"io"
	"os"

	"golang.org/x/term"
)

const ctrlC = 3 // Ctrl+C を押したときに届く文字

// terminalSize は、画面の横と縦の文字数を返す。調べられなければ、標準の大きさとみなす。
func terminalSize() (cols, rows int) {
	cols, rows, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || cols <= 0 || rows <= 0 {
		return screenCols, screenRows
	}
	return cols, rows
}

// watchKeys は、押されたキーを1つずつチャネルに流す。
//
// ふつうのターミナルは Enter を押すまで入力を渡さないので、すぐ届く設定（raw モード）に変える。
// 終わるときは、返した restore を必ず呼んで元に戻す。
// 入力がターミナルでないとき（パイプなど）は、何も流さない。
func watchKeys() (keys <-chan byte, restore func()) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return nil, func() {}
	}
	old, err := term.MakeRaw(fd)
	if err != nil {
		return nil, func() {}
	}

	ch := make(chan byte, 64)
	go func() {
		buf := make([]byte, 32)
		for {
			n, err := os.Stdin.Read(buf)
			if err == io.EOF && !eofStopsKeys {
				continue
			}
			if err != nil {
				return
			}
			// 矢印キーなどは、ESC から始まる数文字でまとめて届く。使わないので読み飛ばす。
			// ESC だけなら、Esc キーが押されたということ
			if n == 1 || n > 0 && buf[0] != keyEsc {
				for _, key := range buf[:n] {
					ch <- key
				}
			}
		}
	}()
	return ch, func() { term.Restore(fd, old) }
}
