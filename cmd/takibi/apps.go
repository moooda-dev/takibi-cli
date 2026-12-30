package main

import (
	"cmp"
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/shirou/gopsutil/v4/process"
)

const (
	appsInterval = 3 * time.Second // 内訳を調べる間隔
	topApps      = 3               // ラベルに出すアプリの数
	nameCells    = 20              // アプリ名の最大の幅（半角の文字数）
)

// app は、1つのアプリが使っているメモリ。
type app struct {
	name  string
	bytes uint64
}

// label は、"Slack 1.1GB" の形にする。
func (a app) label() string {
	const mb, gb = 1 << 20, 1 << 30
	if a.bytes >= gb {
		return fmt.Sprintf("%s %.1fGB", shorten(a.name, nameCells), float64(a.bytes)/gb)
	}
	return fmt.Sprintf("%s %dMB", shorten(a.name, nameCells), a.bytes/mb)
}

// watchApps は、メモリを多く使っているアプリを調べ続け、多い順にチャネルへ流す。
func watchApps(ctx context.Context) <-chan []app {
	ch := make(chan []app)
	go func() {
		ticker := time.NewTicker(appsInterval)
		defer ticker.Stop()
		for {
			if apps, err := readApps(); err == nil {
				select {
				case ch <- apps:
				case <-ctx.Done():
					return
				}
			}
			select {
			case <-ticker.C:
			case <-ctx.Done():
				return
			}
		}
	}()
	return ch
}

// readApps は、いま動いているプロセスをアプリごとにまとめ、上位だけを返す。
// ほかの利用者やシステムのプロセスは調べられないことがある。そのときは飛ばす。
func readApps() ([]app, error) {
	pids, err := process.Pids()
	if err != nil {
		return nil, err
	}
	total := map[string]uint64{}
	for _, pid := range pids {
		used, err := processMemory(pid)
		if err != nil {
			continue
		}
		path, err := (&process.Process{Pid: pid}).Exe()
		if err != nil || path == "" {
			continue
		}
		total[appName(path)] += used
	}
	return top(total, topApps), nil
}

// top は、メモリの多い順に n 個を選ぶ。
func top(total map[string]uint64, n int) []app {
	var apps []app
	for name, bytes := range total {
		apps = append(apps, app{name, bytes})
	}
	slices.SortFunc(apps, func(a, b app) int {
		return cmp.Or(cmp.Compare(b.bytes, a.bytes), cmp.Compare(a.name, b.name))
	})
	return apps[:min(n, len(apps))]
}

// appName は、実行ファイルの場所からアプリの名前を決める。
//
// ブラウザなどは、アプリの中にある補助のプログラムをたくさん動かす。
// いちばん外側の「〜.app」の名前を使うと、それらが1つにまとまる。
func appName(path string) string {
	if i := strings.Index(path, ".app/"); i >= 0 {
		return filepath.Base(path[:i])
	}
	return filepath.Base(path)
}

// cells は、文字列をターミナルに出したときの幅を返す。日本語などの全角は2マス。
func cells(s string) int {
	n := 0
	for _, c := range s {
		n += runeCells(c)
	}
	return n
}

func runeCells(c rune) int {
	switch {
	case c < ' ' || c >= 0x300 && c <= 0x36f: // 制御文字や、前の文字に重なる記号
		return 0
	case c >= 0x1100 && c <= 0x115f, // ハングル
		c >= 0x2e80 && c <= 0xa4cf, // かな・漢字
		c >= 0xac00 && c <= 0xd7a3,
		c >= 0xf900 && c <= 0xfaff,
		c >= 0xfe30 && c <= 0xfe6f,
		c >= 0xff00 && c <= 0xff60, // 全角の英数字と記号
		c >= 0xffe0 && c <= 0xffe6,
		c >= 0x1f300 && c <= 0x1faff, // 絵文字
		c >= 0x20000 && c <= 0x3fffd:
		return 2
	}
	return 1
}

// shorten は、幅が limit に収まるように切り詰める。切ったときは最後に … を付ける。
// 表示を乱す制御文字は取り除く。
func shorten(s string, limit int) string {
	s = strings.Map(func(c rune) rune {
		if c < ' ' || c >= 0x7f && c < 0xa0 {
			return -1 // 負の値を返すと、その文字が消える
		}
		return c
	}, s)
	if cells(s) <= limit {
		return s
	}
	used := 0
	for i, c := range s {
		if used += runeCells(c); used > limit-1 {
			return strings.TrimRight(s[:i], " ") + "…"
		}
	}
	return s
}

// tail は、幅が limit に収まるように、前のほうを切り捨てる。
func tail(s string, limit int) string {
	for cells(s) > limit {
		_, size := utf8.DecodeRuneInString(s)
		s = s[size:]
	}
	return s
}
