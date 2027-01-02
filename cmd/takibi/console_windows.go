package main

import (
	"os"
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

// eofStopsKeys は、入力の終わり（EOF）が届いたら、キーを待つのをやめるか。
// Windows では Ctrl+Z を押しただけでも EOF が届く。やめると q も効かなくなるので、待ち続ける。
const eofStopsKeys = false

// prepareScreen は、色やカーソル移動の指示（エスケープシーケンス）が効くようにする。
// Windows では、頼まないと文字のまま表示されることがある。返した restore で元に戻す。
func prepareScreen() (restore func(), err error) {
	out := windows.Handle(os.Stdout.Fd())
	var old uint32
	if windows.GetConsoleMode(out, &old) != nil {
		return func() {}, nil // 出力先がターミナルでない（ファイルなど）
	}
	mode := old | windows.ENABLE_PROCESSED_OUTPUT | windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING
	if err := windows.SetConsoleMode(out, mode); err != nil {
		return nil, err
	}
	return func() { windows.SetConsoleMode(out, old) }, nil
}

// hideWindow は、command を、焚き火の画面に触らせずに裏で動かす。
func hideWindow(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
}
