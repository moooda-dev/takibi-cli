package main

import (
	"fmt"
	"time"
)

// question は、一番下の行で利用者に聞くこと。
type question struct {
	text     string
	fallback string                                 // 何も打たずに Enter を押したときの答え
	answer   func(text string, now time.Time) error // 答えを受け取る。エラーなら、理由を出してもう一度聞く
}

// ask は、質問を出して答えを待つ。
func (s *session) ask(q question) {
	s.prompt.start()
	s.prompt.label = q.text + " "
	s.question = &q
}

// reply は、質問の答えを処理する。
func (s *session) reply(text string, now time.Time) {
	q := *s.question
	s.question = nil // answer の中で次の質問を出せるよう、先に片付ける
	if text == "" {
		text = q.fallback
	}
	if err := q.answer(text, now); err != nil {
		s.ask(q)
		s.prompt.label = err.Error() + " "
		s.prompt.failed = true
	}
}

// askTimes は、集中と休憩の長さを順に聞いてから、ポモドーロを始める。
func (s *session) askTimes() {
	focusFor := s.timer.focusFor
	s.ask(timeQuestion("Work", focusFor, func(d time.Duration, now time.Time) {
		focusFor = d
		s.ask(timeQuestion("Break", s.timer.restFor, func(d time.Duration, now time.Time) {
			s.startPomodoro(focusFor, d, now)
		}))
	}))
}

// timeQuestion は、長さを聞く質問を作る。Enter だけなら current のまま。
func timeQuestion(label string, current time.Duration, set func(time.Duration, time.Time)) question {
	return question{
		text:     fmt.Sprintf("%s for how many minutes? (Enter for %s)", label, spell(current)),
		fallback: current.String(),
		answer: func(text string, now time.Time) error {
			d, err := parseTime(text)
			if err == nil {
				set(d, now)
			}
			return err
		},
	}
}

// spell は、長さを "25 min" や "1 min 30 sec" の形にする。
func spell(d time.Duration) string {
	min, sec := int(d/time.Minute), int(d%time.Minute/time.Second)
	switch {
	case sec == 0:
		return fmt.Sprintf("%d min", min)
	case min == 0:
		return fmt.Sprintf("%d sec", sec)
	}
	return fmt.Sprintf("%d min %d sec", min, sec)
}

// spellTotal は、合計の時間を "1 h 40 min" の形にする。1分以上なら、秒は省く。
func spellTotal(d time.Duration) string {
	if d < time.Minute {
		return spell(d.Truncate(time.Second))
	}
	text := spell((d % time.Hour).Truncate(time.Minute))
	if d >= time.Hour {
		text = fmt.Sprintf("%d h %s", int(d/time.Hour), text)
	}
	return text
}
