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
	modeName := flag.String("mode", "", "start `mode`: watch or pomodoro (default watch, or pomodoro when -work or -break is given)")
	focusFor, restFor := focusTime, breakTime
	flag.Func("work", "work `length` in minutes, or like 90s or 1h (default 25)", timeFlag(&focusFor))
	flag.Func("focus", "old name of -work, same `length`", timeFlag(&focusFor)) // v0.1.0 での名前
	flag.Func("break", "break `length`, same format as -work (default 5)", timeFlag(&restFor))
	style := flag.String("firewood", "tipi", "firewood `style`: tipi (cone) or yagura (log cabin)")
	soundPath := flag.String("sound", "", "mp3 `file` of a campfire sound (default ~/.config/takibi/fire.mp3)")
	volume := flag.Int("volume", 100, "volume, 0 (silent) to 100")
	transparent := flag.Bool("transparent", false, "leave the background unpainted to show the terminal behind the fire")
	stars := flag.Bool("stars", true, "show the starry sky in watch mode (-stars=false to hide)")
	notifying := flag.Bool("notify", true, "notify when work or break ends (-notify=false to turn off)")
	flag.Parse()

	// 時間を指定していたら、ポモドーロを始めたいとみなす
	flag.Visit(func(f *flag.Flag) {
		if *modeName == "" && (f.Name == "work" || f.Name == "focus" || f.Name == "break") {
			*modeName = "pomodoro"
		}
	})
	if *modeName == "" {
		*modeName = "watch"
	}
	if *modeName != "watch" && *modeName != "pomodoro" {
		fmt.Fprintf(os.Stderr, "unknown mode %q (use watch or pomodoro)\n", *modeName)
		os.Exit(2)
	}
	wood, err := findWood(*style)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	fireSound, err := openSound(*soundPath, clamp01(float64(*volume)/100))
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot play sound:", err)
		os.Exit(1)
	}

	// 終了の合図を受けても即死せず、ctx に「終わって」の印が付くようにする。
	// こうしないと、下の defer が実行されずに終了してしまう。
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	restoreScreen, err := prepareScreen()
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot draw on this terminal (try Windows Terminal):", err)
		os.Exit(1)
	}
	defer restoreScreen()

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
