// takibi はターミナルで焚き火を燃やすポモドーロタイマー。炎の大きさはメモリ使用率、揺れと火の粉は CPU 使用率で決まる。q か Ctrl+C で終了。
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
	modeName := flag.String("mode", "", "watch（鑑賞）か pomodoro（省略すると watch。-focus か -break を付けると pomodoro）")
	focusFor, restFor := focusTime, breakTime
	flag.Func("focus", "集中の長さ。数字だけなら分、90s や 1h とも書ける（省略すると 25）", timeFlag(&focusFor))
	flag.Func("break", "休憩の長さ。書き方は -focus と同じ（省略すると 5）", timeFlag(&restFor))
	style := flag.String("firewood", "tipi", "薪の組み方（tipi: 円錐形、yagura: 井桁）")
	soundPath := flag.String("sound", "", "焚き火の音の mp3（省略すると ~/.config/takibi/fire.mp3）")
	volume := flag.Int("volume", 100, "音量（0〜100、0 で無音）")
	transparent := flag.Bool("transparent", false, "背景を塗らず、ターミナルの透過や壁紙を見せる")
	stars := flag.Bool("stars", true, "鑑賞モードで星空を出す（消すときは -stars=false）")
	notifying := flag.Bool("notify", true, "集中と休憩の切り替わりを通知する（切るときは -notify=false）")
	flag.Parse()

	// 時間を指定していたら、ポモドーロを始めたいとみなす
	flag.Visit(func(f *flag.Flag) {
		if *modeName == "" && (f.Name == "focus" || f.Name == "break") {
			*modeName = "pomodoro"
		}
	})
	if *modeName == "" {
		*modeName = "watch"
	}
	if *modeName != "watch" && *modeName != "pomodoro" {
		fmt.Fprintf(os.Stderr, "モード %q はありません（watch か pomodoro を指定してください）\n", *modeName)
		os.Exit(2)
	}
	wood, err := findWood(*style)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	fireSound, err := openSound(*soundPath, clamp01(float64(*volume)/100))
	if err != nil {
		fmt.Fprintln(os.Stderr, "音を流せません:", err)
		os.Exit(1)
	}

	// 終了の合図を受けても即死せず、ctx に「終わって」の印が付くようにする。
	// こうしないと、下の defer が実行されずに終了してしまう。
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	keys, restoreKeys := watchKeys()
	defer restoreKeys()

	// 別画面に切り替え → カーソルを隠す
	fmt.Print("\x1b[?1049h\x1b[?25l")
	// 終わるときに元へ戻す：色 → カーソル → 元の画面
	defer fmt.Print("\x1b[0m\x1b[?25h\x1b[?1049l")

	usageCh, cpuCh, appsCh := watchMemory(ctx), watchCPU(ctx), watchApps(ctx)
	s := &session{
		timer:     newPomodoro(time.Now(), focusFor, restFor),
		usage:     newMemory(),
		sound:     fireSound,
		wood:      wood,
		soundPath: *soundPath,
		showApps:  true,
		watching:  true,

		transparent: *transparent,
		stars:       *stars,
		notify:      notify,
		notifying:   *notifying,
	}
	s.cols, s.rows = terminalSize()
	s.relight()
	if *modeName == "pomodoro" {
		s.startPomodoro(focusFor, restFor, time.Now())
	} else {
		s.watch(time.Now())
	}

	// ticker は、一定間隔で合図をくれる時計
	ticker := time.NewTicker(time.Second / fps)
	defer ticker.Stop()

	// 終わりの合図があるまで繰り返す
	for !s.quit && ctx.Err() == nil {
		now := time.Now()

		// 届いているものを全部受け取る。default があるので、なくなったら待たずに進む
	receive:
		for {
			select {
			case key := <-keys:
				s.press(key, now)
			case u := <-usageCh:
				s.usage.set(u)
			case u := <-cpuCh:
				s.cpu.set(u)
			case s.apps = <-appsCh:
			default:
				break receive
			}
		}

		cols, rows := terminalSize()
		s.resize(cols, rows, now)
		s.update(now)
		fmt.Print(s.render(now))
		<-ticker.C // 次の合図まで待つ
	}
}
