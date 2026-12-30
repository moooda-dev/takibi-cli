package main

import (
	"os/exec"
	"runtime"
)

// chime は、切り替わりを知らせる音。macOS に最初から入っている。
const chime = "/System/Library/Sounds/Glass.aiff"

// notify は、OS の通知を出し、短い音を鳴らす。
// 終わるのを待たないので、炎は止まらない。失敗しても、何もしない。
func notify(title, body string) {
	for _, command := range notifyCommands(runtime.GOOS, title, body) {
		go exec.Command(command[0], command[1:]...).Run()
	}
}

// notifyCommands は、通知のために動かすコマンドを返す。
func notifyCommands(system, title, body string) [][]string {
	switch system {
	case "darwin":
		return [][]string{
			// 文章は、スクリプトの中に書き込まず、引数として渡す。
			// こうすると、文章に " などが入っていても壊れない
			{"osascript",
				"-e", "on run argv",
				"-e", "display notification (item 2 of argv) with title (item 1 of argv)",
				"-e", "end run",
				title, body},
			// 通知が止められていても気づけるよう、音は別に鳴らす
			{"afplay", chime},
		}
	case "linux":
		return [][]string{{"notify-send", title, body}}
	}
	return nil
}
