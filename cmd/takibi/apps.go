package main

import (
	"cmp"
	"context"
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/shirou/gopsutil/v4/process"
)

const (
	appsInterval = 3 * time.Second // 内訳を調べる間隔。CPU は、この間の平均になる
	firstApps    = time.Second     // 最初だけは早めに調べ直して、CPU の内訳を待たせない
	topApps      = 3               // ラベルに出すアプリの数
	nameCells    = 20              // アプリ名の最大の幅（半角の文字数）
	minAppCPU    = 0.5             // これより小さい CPU 使用率（%）は、0% と出てしまうので載せない
)

// app は、1つのアプリの名前と、使っている量。
type app struct {
	name  string
	usage string // "1.1GB" や "12%"
}

// label は、"Slack 1.1GB" の形にする。
func (a app) label() string {
	return shorten(a.name, nameCells) + " " + a.usage
}

// breakdown は、CPU とメモリを多く使っているアプリ。どちらも多い順。
type breakdown struct {
	cpu, memory []app
}

// watchApps は、アプリごとの内訳を調べ続け、チャネルへ流す。
func watchApps(ctx context.Context) <-chan breakdown {
	ch := make(chan breakdown)
	go func() {
		var m appMeter
		wait := firstApps
		for {
			if apps, err := m.read(); err == nil {
				select {
				case ch <- apps:
				case <-ctx.Done():
					return
				}
			}
			select {
			case <-time.After(wait):
			case <-ctx.Done():
				return
			}
			wait = appsInterval
		}
	}()
	return ch
}

// cpuTime は、1つのプロセスの実行ファイルの場所と、これまでに使った CPU 時間。
type cpuTime struct {
	path  string
	spent time.Duration
}

// appMeter は、アプリごとの内訳を調べる。
//
// OS が教えてくれるのは、プロセスが始まってから使った CPU 時間の合計だけ。
// 前に調べたときの値を覚えておき、増えたぶんから使用率を求める。
type appMeter struct {
	times map[int32]cpuTime // 前に調べたときの CPU 時間。プロセスの番号で引く
	at    time.Time         // 前に調べた時刻
}

// read は、CPU とメモリの内訳を調べる。
func (m *appMeter) read() (breakdown, error) {
	memory, err := readMemoryApps()
	if err != nil {
		return breakdown{}, err
	}
	return breakdown{cpu: m.readCPUApps(), memory: memory}, nil
}

// readCPUApps は、前に調べてから CPU を多く使ったアプリの、上位だけを返す。
// 1回目は比べる相手がないので、空になる。
func (m *appMeter) readCPUApps() []app {
	times, err := cpuTimes()
	if err != nil {
		return nil
	}
	now := time.Now()
	// 全部のコアを使い切ったときの CPU 時間。これに対する割合にすると、全体の使用率と比べられる
	full := now.Sub(m.at) * time.Duration(runtime.NumCPU())

	total := map[string]float64{}
	for pid, t := range times {
		// 番号が別のプロセスに使い回されていたら、比べられないので数えない
		before, ok := m.times[pid]
		if ok && before.path == t.path && t.spent > before.spent {
			total[appName(t.path)] += float64(t.spent-before.spent) / float64(full) * 100
		}
	}
	m.times, m.at = times, now
	return top(total, topApps, minAppCPU, percentText)
}

// readMemoryApps は、メモリを多く使っているアプリの、上位だけを返す。
// ほかの利用者やシステムのプロセスは調べられないことがある。そのときは飛ばす。
func readMemoryApps() ([]app, error) {
	pids, err := process.Pids()
	if err != nil {
		return nil, err
	}
	total := map[string]float64{}
	for _, pid := range pids {
		used, err := processMemory(pid)
		if err != nil {
			continue
		}
		path, err := (&process.Process{Pid: pid}).Exe()
		if err != nil || path == "" {
			continue
		}
		total[appName(path)] += float64(used)
	}
	return top(total, topApps, 0, bytesText), nil
}

// parsePS は、ps の出力を読み取る。1行は「番号 CPU時間 実行ファイルの場所」。
func parsePS(out string) map[int32]cpuTime {
	times := map[int32]cpuTime{}
	for line := range strings.Lines(out) {
		number, rest, _ := strings.Cut(strings.TrimSpace(line), " ")
		clock, path, _ := strings.Cut(strings.TrimSpace(rest), " ")
		pid, err := strconv.ParseInt(number, 10, 32)
		spent, ok := parseClock(clock)
		if err != nil || !ok || path == "" {
			continue
		}
		// ログインシェルの名前には、先頭に - が付いている
		times[int32(pid)] = cpuTime{strings.TrimPrefix(strings.TrimSpace(path), "-"), spent}
	}
	return times
}

// parseClock は、"12:34.56"（分:秒）や "1:02:03"（時:分:秒）の形の時間を読み取る。
func parseClock(text string) (time.Duration, bool) {
	total := 0.0
	for part := range strings.SplitSeq(text, ":") {
		v, err := strconv.ParseFloat(part, 64)
		if err != nil {
			return 0, false
		}
		total = total*60 + v
	}
	return time.Duration(total * float64(time.Second)), true
}

// top は、least 以上のものから、多い順に n 個を選ぶ。text は、量を表示する形にする関数。
func top(total map[string]float64, n int, least float64, text func(float64) string) []app {
	var names []string
	for name, amount := range total {
		if amount >= least {
			names = append(names, name)
		}
	}
	slices.SortFunc(names, func(a, b string) int {
		return cmp.Or(cmp.Compare(total[b], total[a]), cmp.Compare(a, b))
	})
	var apps []app
	for _, name := range names[:min(n, len(names))] {
		apps = append(apps, app{name, text(total[name])})
	}
	return apps
}

// percentText は、使用率を "12%" の形にする。
func percentText(percent float64) string {
	return fmt.Sprintf("%.0f%%", percent)
}

// bytesText は、バイト数を "1.1GB" や "500MB" の形にする。
func bytesText(bytes float64) string {
	const mb, gb = 1 << 20, 1 << 30
	if bytes >= gb {
		return fmt.Sprintf("%.1fGB", bytes/gb)
	}
	return fmt.Sprintf("%dMB", int(bytes/mb))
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
