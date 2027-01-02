package main

import (
	"os"
	"os/exec"
	"runtime"
)

// chime は、切り替わりを知らせる音。macOS に最初から入っている。
const chime = "/System/Library/Sounds/Glass.aiff"

// toast は、Windows の通知を出す PowerShell のスクリプト。音も一緒に鳴る。
// 文章は、スクリプトの中に書き込まず、環境変数で渡す。
// 通知には送り主のアプリが必要なので、最初から入っている PowerShell の名前を借りる。
const toast = `$ErrorActionPreference = 'Stop'
$manager = [Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime]
$xml = $manager::GetTemplateContent([Windows.UI.Notifications.ToastTemplateType]::ToastText02)
$texts = $xml.GetElementsByTagName('text')
[void]$texts.Item(0).AppendChild($xml.CreateTextNode($env:TAKIBI_TITLE))
[void]$texts.Item(1).AppendChild($xml.CreateTextNode($env:TAKIBI_BODY))
$app = '{1AC14E77-02E7-4E5D-B744-2EB1AE5198B7}\WindowsPowerShell\v1.0\powershell.exe'
$manager::CreateToastNotifier($app).Show([Windows.UI.Notifications.ToastNotification]::new($xml))`

// notify は、OS の通知を出し、短い音を鳴らす。
// 終わるのを待たないので、炎は止まらない。失敗しても、何もしない。
func notify(title, body string) {
	for _, command := range notifyCommands(runtime.GOOS, title, body) {
		c := exec.Command(command[0], command[1:]...)
		c.Env = append(os.Environ(), "TAKIBI_TITLE="+title, "TAKIBI_BODY="+body)
		hideWindow(c)
		go c.Run()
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
	case "windows":
		return [][]string{{"powershell.exe", "-NoProfile", "-NonInteractive", "-Command", toast}}
	}
	return nil
}
