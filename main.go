// takibi はターミナルで焚き火を燃やすポモドーロタイマー。炎の大きさはメモリ使用率で決まる。Ctrl+C で終了。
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
	flag.Parse()
	logs, err := findWood(*style)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	// Ctrl+C を受けても即死せず、ctx に「終わって」の印が付くようにする。
	// こうしないと、下の defer が実行されずに終了してしまう。
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 別画面に切り替え → カーソルを隠す → 背景を黒にして全体を塗る
	fmt.Print("\x1b[?1049h\x1b[?25l\x1b[48;2;0;0;0m\x1b[2J")
	// 終わるときに元へ戻す：色 → カーソル → 元の画面
	defer fmt.Print("\x1b[0m\x1b[?25h\x1b[?1049l")

	timer := newPomodoro(time.Now())
	usage := newMemory()
	usageCh := watchMemory(ctx)
	lay := layoutOf(timer.mode)
	heat := newGrid(lay.width, lay.height)
	air := newWind(lay.height)
	wood := newWood(logs, lay.width, lay.height, lay.woodSize)

	// ticker は、一定間隔で合図をくれる時計
	ticker := time.NewTicker(time.Second / fps)
	defer ticker.Stop()

	// 「終わって」の印が付くまで繰り返す
	for ctx.Err() == nil {
		now := time.Now()
		if timer.update(now) {
			// モードが変わったら画面を消し、新しい大きさで火をつけ直す
			lay = layoutOf(timer.mode)
			heat = newGrid(lay.width, lay.height)
			air = newWind(lay.height)
			wood = newWood(logs, lay.width, lay.height, lay.woodSize)
			fmt.Print("\x1b[48;2;0;0;0m\x1b[2J")
		}

		// 新しい使用率が届いていれば受け取る。default があるので、なければ待たずに進む
		select {
		case u := <-usageCh:
			usage.set(u)
		default:
		}
		usage.update()

		step(heat, lay.flameAt(usage.level()), air)
		out := render(heat, wood, usage.redness(), lay.row, lay.col) + renderTimer(timer, now)
		if timer.mode == focus {
			out += renderStatus(usage)
		}
		fmt.Print(out)
		<-ticker.C // 次の合図まで待つ
	}
}
