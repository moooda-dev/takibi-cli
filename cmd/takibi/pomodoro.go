package main

import (
	"errors"
	"fmt"
	"strconv"
	"time"
)

const (
	focusTime = 25 * time.Minute // 何も指定しないときの、集中の長さ
	breakTime = 5 * time.Minute  // 何も指定しないときの、休憩の長さ
	maxTime   = 24 * time.Hour   // 指定できるいちばん長い時間
)

// mode は、いま集中中か休憩中か。
type mode int

const (
	focus    mode = iota // 0
	rest                 // 1（break は Go の予約語なので使えない）
	watching             // 2。タイマーを使わない鑑賞モード
)

// pomodoro は、集中と休憩のどちらかと、それが終わる時刻を持つ。
//
// 残り時間を毎コマ減らすのではなく、終わる時刻から逆算する。
// こうすると、コマ落ちしてもタイマーがずれない。
type pomodoro struct {
	mode     mode
	endsAt   time.Time
	pausedAt time.Time // 一時停止した時刻。動いていれば、ゼロ値（何も入っていない時刻）

	focusFor, restFor time.Duration // 集中と休憩の長さ

	record            // 型の名前だけを書くと「埋め込み」になり、p.done のように直接使える
	counted time.Time // ここまでの時間は、record に足してある
}

// record は、アプリを起動してからのポモドーロの記録。
type record struct {
	done           int           // 最後までやり終えた集中の回数
	worked, rested time.Duration // 集中した時間と、休憩した時間。止めていたあいだは含まない
}

// worthShowing は、結果として見せるほどの記録があれば true を返す。
func (r record) worthShowing() bool {
	return r.done > 0 || r.worked >= time.Minute
}

// newPomodoro は、集中から始まるポモドーロを作る。
func newPomodoro(now time.Time, focusFor, restFor time.Duration) *pomodoro {
	return &pomodoro{mode: focus, endsAt: now.Add(focusFor), focusFor: focusFor, restFor: restFor, counted: now}
}

// update は、時間が来ていたら次のモードへ切り替える。切り替えたら true を返す。
//
// 現在時刻を引数でもらうので、テストで25分待たなくて済む。
func (p *pomodoro) update(now time.Time) bool {
	p.count(now)
	if p.paused() || now.Before(p.endsAt) {
		return false
	}
	if p.mode == focus {
		p.mode, p.endsAt = rest, now.Add(p.restFor)
	} else {
		p.mode, p.endsAt = focus, now.Add(p.focusFor)
	}
	return true
}

// count は、前に数えたときから now までの時間を、記録に足す。
// 止めているあいだと、終わる時刻を過ぎたあと（PC のスリープ中など）は足さない。
func (p *pomodoro) count(now time.Time) {
	end := now
	if p.endsAt.Before(now) {
		end = p.endsAt
	}
	if spent := end.Sub(p.counted); spent > 0 && !p.paused() {
		if p.mode == focus {
			p.worked += spent
		} else {
			p.rested += spent
		}
	}
	p.counted = now
}

// setLength は、モード m の長さを変える。
// いま m の最中なら、新しい長さで数え直して true を返す。
func (p *pomodoro) setLength(m mode, d time.Duration, now time.Time) bool {
	if m == focus {
		p.focusFor = d
	} else {
		p.restFor = d
	}
	if p.mode != m {
		return false
	}
	p.count(now)
	p.endsAt = now.Add(d)
	if p.paused() { // 止めたまま、新しい長さにする
		p.pausedAt = now
	}
	return true
}

// paused は、一時停止中なら true を返す。
func (p *pomodoro) paused() bool {
	return !p.pausedAt.IsZero()
}

// pause は、一時停止する。
func (p *pomodoro) pause(now time.Time) {
	p.count(now)
	p.pausedAt = now
}

// resume は、続きから再開する。止まっていた長さだけ、終わる時刻を後ろにずらす。
func (p *pomodoro) resume(now time.Time) {
	p.count(now)
	p.endsAt = p.endsAt.Add(now.Sub(p.pausedAt))
	p.pausedAt = time.Time{}
}

// skip は、いまの集中か休憩を、すぐに終わらせる。止まっていれば動かす。
func (p *pomodoro) skip(now time.Time) {
	p.count(now)
	p.endsAt, p.pausedAt = now, time.Time{}
}

// clock は、残り時間を "24:59" の形にする。
func (p *pomodoro) clock(now time.Time) string {
	if p.paused() {
		now = p.pausedAt // 止めたときの残り時間のままにする
	}
	// 秒未満は切り上げる。始まりが 25:00、終わる直前が 00:01 になる
	left := max(p.endsAt.Sub(now), 0)
	sec := int((left + time.Second - 1) / time.Second)
	return fmt.Sprintf("%02d:%02d", sec/60, sec%60)
}

// parseTime は、時間の指定を読み取る。数字だけなら分とみなす。"90s" や "1h30m" とも書ける。
func parseTime(text string) (time.Duration, error) {
	if _, err := strconv.Atoi(text); err == nil {
		text += "m"
	}
	d, err := time.ParseDuration(text)
	if err != nil {
		return 0, errors.New("Use a time like 50 (minutes), 90s or 1h30m")
	}
	if d < time.Second || d > maxTime {
		return 0, errors.New("Use a time between 1 second and 24 hours")
	}
	return d, nil
}

// timeFlag は、*d に時間を読み込むための関数を作る。flag.Func に渡して使う。
func timeFlag(d *time.Duration) func(string) error {
	return func(text string) (err error) {
		parsed, err := parseTime(text)
		if err == nil {
			*d = parsed
		}
		return err
	}
}
