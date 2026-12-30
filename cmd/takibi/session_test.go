package main

import (
	"testing"
	"time"
)

func newTestSession(now time.Time) *session {
	s := &session{timer: newPomodoro(now, focusTime, breakTime), usage: newMemory(), wood: "tipi", showApps: true}
	s.relight()
	return s
}

// typeKeys は、文字列を1文字ずつ打つ。
func typeKeys(s *session, text string, now time.Time) {
	for i := 0; i < len(text); i++ {
		s.press(text[i], now)
	}
}

func TestCommands(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s := newTestSession(now)

	typeKeys(s, ":focus 50\r", now)
	if got := s.timer.clock(now); got != "50:00" || s.prompt.failed {
		t.Errorf("集中が50分にならない: %s（%s）", got, s.prompt.message)
	}
	typeKeys(s, ":break 90s\r", now)
	if got := s.timer.clock(now); got != "50:00" {
		t.Errorf("休憩を変えたのに集中の残り時間が変わった: %s", got)
	}
	typeKeys(s, ":skip\r", now)
	if !s.timer.update(now) || s.timer.mode != rest || s.timer.clock(now) != "01:30" {
		t.Errorf("休憩へ進まない: %s", s.timer.clock(now))
	}
	for _, c := range []struct{ line, want string }{
		{"firewood", "yagura"}, {"firewood", "tipi"}, {"firewood yagura", "yagura"}, {"firewood tipi", "tipi"},
	} {
		if typeKeys(s, ":"+c.line+"\r", now); s.wood != c.want {
			t.Errorf("%s のあと: %s", c.line, s.wood)
		}
	}
	typeKeys(s, ":memory off\r", now)
	if s.showApps {
		t.Error("内訳が消えない")
	}
	typeKeys(s, ":quit\r", now)
	if !s.quit {
		t.Error("終わらない")
	}
}

// 間違ったコマンドはエラーを出し、何も変えないこと。
func TestBadCommands(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, line := range []string{"focus", "focus abc", "break -1", "firewood log", "volume 101", "volume", "memory x", "nothing"} {
		s := newTestSession(now)
		typeKeys(s, ":"+line+"\r", now)
		if !s.prompt.failed || s.prompt.message == "" {
			t.Errorf("%q がエラーにならない: %q", line, s.prompt.message)
		}
		if s.timer.clock(now) != "25:00" || s.wood != "tipi" || !s.showApps || s.quit {
			t.Errorf("%q で設定が変わった", line)
		}
	}
}

// 入力中は w や q もただの文字になり、Esc・Backspace・Ctrl+C が効くこと。
func TestPromptEditing(t *testing.T) {
	now := time.Now()
	s := newTestSession(now)

	typeKeys(s, ":wqm", now)
	if s.prompt.text != "wqm" || s.quit || s.wood != "tipi" {
		t.Errorf("入力中にキー操作が動いた: %q", s.prompt.text)
	}
	typeKeys(s, "\x7f\x7f", now)
	if s.prompt.text != "w" {
		t.Errorf("Backspace で消えない: %q", s.prompt.text)
	}
	typeKeys(s, "\x1b", now)
	if s.prompt.open {
		t.Error("Esc で閉じない")
	}
	typeKeys(s, ":abc\x03", now)
	if !s.quit {
		t.Error("入力中に Ctrl+C で終わらない")
	}
}

// 案内や長い入力も、画面の幅に収まること。
func TestPromptFitsScreen(t *testing.T) {
	now := time.Now()
	s := newTestSession(now)
	s.prompt.start()
	for i := 0; i < 200; i++ {
		s.press('a', now)
	}
	text, _, _ := s.prompt.line(now)
	for _, line := range []string{keyHint, helpText, text} {
		if cells(line) > screenCols {
			t.Errorf("幅が %d: %s", cells(line), line)
		}
	}
	typeKeys(s, "\r", now) // 長いエラーも収まる
	if text, _, _ := s.prompt.line(now); cells(text) > screenCols {
		t.Errorf("エラーの幅が %d", cells(text))
	}
}
