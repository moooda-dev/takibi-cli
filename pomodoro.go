package main

import (
	"fmt"
	"time"
)

const (
	focusTime = 25 * time.Minute // 集中の長さ
	breakTime = 5 * time.Minute  // 休憩の長さ
)

// mode は、いま集中中か休憩中か。
type mode int

const (
	focus mode = iota // 0
	rest              // 1（break は Go の予約語なので使えない）
)

// pomodoro は、いまのモードと、それが終わる時刻を持つ。
//
// 残り時間を毎コマ減らすのではなく、終わる時刻から逆算する。
// こうすると、コマ落ちしてもタイマーがずれない。
type pomodoro struct {
	mode   mode
	endsAt time.Time
}

// newPomodoro は、集中から始まるポモドーロを作る。
func newPomodoro(now time.Time) *pomodoro {
	return &pomodoro{mode: focus, endsAt: now.Add(focusTime)}
}

// update は、時間が来ていたら次のモードへ切り替える。切り替えたら true を返す。
//
// 現在時刻を引数でもらうので、テストで25分待たなくて済む。
func (p *pomodoro) update(now time.Time) bool {
	if now.Before(p.endsAt) {
		return false
	}
	if p.mode == focus {
		p.mode, p.endsAt = rest, now.Add(breakTime)
	} else {
		p.mode, p.endsAt = focus, now.Add(focusTime)
	}
	return true
}

// clock は、残り時間を "24:59" の形にする。
func (p *pomodoro) clock(now time.Time) string {
	// 秒未満は切り上げる。始まりが 25:00、終わる直前が 00:01 になる
	left := max(p.endsAt.Sub(now), 0)
	sec := int((left + time.Second - 1) / time.Second)
	return fmt.Sprintf("%02d:%02d", sec/60, sec%60)
}
