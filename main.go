// takibi はターミナルで焚き火を燃やす。Ctrl+C で終了。
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const (
	width  = 60 // 横の文字数
	height = 44 // 縦のピクセル数。1文字で2ピクセル描くので、22行分になる
	fps    = 24 // 1秒あたりのコマ数
)

func main() {
	// Ctrl+C を受けても即死せず、ctx に「終わって」の印が付くようにする。
	// こうしないと、下の defer が実行されずに終了してしまう。
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 別画面に切り替え → カーソルを隠す → 背景を黒にして全体を塗る
	fmt.Print("\x1b[?1049h\x1b[?25l\x1b[48;2;0;0;0m\x1b[2J")
	// 終わるときに元へ戻す：色 → カーソル → 元の画面
	defer fmt.Print("\x1b[0m\x1b[?25h\x1b[?1049l")

	heat := newGrid(width, height)
	fire := flame{width: 8, cooling: 0.009}

	// ticker は、一定間隔で合図をくれる時計
	ticker := time.NewTicker(time.Second / fps)
	defer ticker.Stop()

	// 「終わって」の印が付くまで繰り返す
	for frame := 0; ctx.Err() == nil; frame++ {
		step(heat, fire, frame)
		fmt.Print(render(heat, 1, 1))
		<-ticker.C // 次の合図まで待つ
	}
}
