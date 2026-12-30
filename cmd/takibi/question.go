package main

import (
	"fmt"
	"time"
)

// question は、一番下の行で利用者に聞くこと。
type question struct {
	text     string
	choices  string                  // 空でなければ、この中の1文字を押すだけで答えになる
	fallback string                  // 何も打たずに Enter を押したときの答え
	answer   func(text string) error // 答えを受け取る。エラーなら、理由を出してもう一度聞く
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
	if err := q.answer(text); err != nil {
		s.ask(q)
		s.prompt.label = err.Error() + " "
		s.prompt.failed = true
	}
}

// askMode は、鑑賞とポモドーロのどちらにするかを聞く。
func (s *session) askMode(now time.Time) {
	s.ask(question{
		text:    "どちらで過ごしますか？   1 鑑賞   2 ポモドーロ",
		choices: "12",
		answer: func(text string) error {
			if text == "1" {
				s.watch(now)
			} else {
				s.askTimes()
			}
			return nil
		},
	})
}

// askTimes は、集中と休憩の長さを順に聞いてから、ポモドーロを始める。
func (s *session) askTimes() {
	focusFor := s.timer.focusFor
	s.ask(timeQuestion("集中", focusFor, func(d time.Duration) {
		focusFor = d
		s.ask(timeQuestion("休憩", s.timer.restFor, func(d time.Duration) {
			s.startPomodoro(focusFor, d, time.Now())
		}))
	}))
}

// timeQuestion は、長さを聞く質問を作る。Enter だけなら now のまま。
func timeQuestion(label string, now time.Duration, set func(time.Duration)) question {
	return question{
		text:     fmt.Sprintf("%sは何分にしますか？（Enter で %s）", label, spell(now)),
		fallback: now.String(),
		answer: func(text string) error {
			d, err := parseTime(text)
			if err == nil {
				set(d)
			}
			return err
		},
	}
}

// spell は、長さを "25分" や "1分30秒" の形にする。
func spell(d time.Duration) string {
	min, sec := int(d/time.Minute), int(d%time.Minute/time.Second)
	switch {
	case sec == 0:
		return fmt.Sprintf("%d分", min)
	case min == 0:
		return fmt.Sprintf("%d秒", sec)
	}
	return fmt.Sprintf("%d分%d秒", min, sec)
}
