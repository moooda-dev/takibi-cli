// takibi はターミナルで焚き火を燃やすポモドーロタイマー。炎の大きさはメモリ使用率で決まる。q か Ctrl+C で終了。
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const fps = 24 // 1秒あたりのコマ数

func main() {
	style := flag.String("wood", "tipi", "薪の組み方（tipi: 円錐形、yagura: 井桁）")
	soundPath := flag.String("sound", "", "焚き火の音の mp3（省略すると ~/.config/takibi/fire.mp3）")
	volume := flag.Int("volume", 100, "音量（0〜100、0 で無音）")
	focusFor, restFor := focusTime, breakTime
	flag.Func("focus", "集中の長さ。数字だけなら分、90s や 1h とも書ける（省略すると 25）", timeFlag(&focusFor))
	flag.Func("break", "休憩の長さ。書き方は -focus と同じ（省略すると 5）", timeFlag(&restFor))
	flag.Parse()
	logs, err := findWood(*style)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	fireSound, err := openSound(*soundPath, clamp01(float64(*volume)/100))
	if err != nil {
		fmt.Fprintln(os.Stderr, "音を流せません:", err)
		os.Exit(1)
	}

	// Ctrl+C を受けても即死せず、ctx に「終わって」の印が付くようにする。
	// こうしないと、下の defer が実行されずに終了してしまう。
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	keys, restoreKeys := watchKeys()
	defer restoreKeys()

	// 別画面に切り替え → カーソルを隠す → 背景を黒にして全体を塗る
	fmt.Print("\x1b[?1049h\x1b[?25l\x1b[48;2;0;0;0m\x1b[2J")
	// 終わるときに元へ戻す：色 → カーソル → 元の画面
	defer fmt.Print("\x1b[0m\x1b[?25h\x1b[?1049l")

	timer := newPomodoro(time.Now(), focusFor, restFor)
	usage := newMemory()
	usageCh := watchMemory(ctx)
	var apps []app // メモリを多く使っているアプリ
	appsCh := watchApps(ctx)
	showApps := true
	lay := layoutOf(timer.mode)
	fire := newScene(lay, logs)

	// ticker は、一定間隔で合図をくれる時計
	ticker := time.NewTicker(time.Second / fps)
	defer ticker.Stop()

	// 「終わって」の印が付くまで繰り返す
	for ctx.Err() == nil {
		now := time.Now()
		if timer.update(now) {
			// モードが変わったら画面を消し、新しい大きさで火をつけ直す
			lay = layoutOf(timer.mode)
			fire = newScene(lay, logs)
			fmt.Print("\x1b[48;2;0;0;0m\x1b[2J")
		}

		// 押されたキーがあれば受け取る
		select {
		case key := <-keys:
			switch key {
			case 'q', ctrlC: // raw モードでは、Ctrl+C もただの文字として届く
				stop()
			case 'w':
				*style = nextWood(*style)
				logs = woodStyles[*style]
				fire.setWood(logs)
			case 'm':
				showApps = !showApps
			}
		default:
		}

		// 新しい使用率が届いていれば受け取る。default があるので、なければ待たずに進む
		select {
		case u := <-usageCh:
			usage.set(u)
		default:
		}
		select {
		case apps = <-appsCh:
		default:
		}
		usage.update()

		fire.update(usage.level())
		fireSound.update(timer.mode, usage.level())
		out := render(fire.paint(usage.redness()), lay.row, lay.col) + renderTimer(timer, now)
		if timer.mode == focus {
			if showApps {
				out += renderStatus(usage, apps)
			} else {
				out += renderStatus(usage, nil)
			}
		}
		fmt.Print(out)
		<-ticker.C // 次の合図まで待つ
	}
}
