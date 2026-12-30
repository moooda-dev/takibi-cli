package main

import (
	"testing"
	"time"
)

func TestPomodoroSwitches(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	p := newPomodoro(now, focusTime, breakTime)

	if p.update(now.Add(focusTime - time.Millisecond)) {
		t.Fatal("集中が終わる前に切り替わった")
	}

	now = now.Add(focusTime)
	if !p.update(now) || p.mode != rest || p.clock(now) != "05:00" {
		t.Fatalf("休憩に切り替わらない: mode=%v clock=%s", p.mode, p.clock(now))
	}

	now = now.Add(breakTime)
	if !p.update(now) || p.mode != focus || p.clock(now) != "25:00" {
		t.Fatalf("集中に戻らない: mode=%v clock=%s", p.mode, p.clock(now))
	}
}

func TestClock(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	p := newPomodoro(start, focusTime, breakTime)

	cases := []struct {
		elapsed time.Duration
		want    string
	}{
		{0, "25:00"},
		{time.Second, "24:59"},
		{focusTime - time.Millisecond, "00:01"},
		{focusTime + time.Minute, "00:00"},
	}
	for _, c := range cases {
		if got := p.clock(start.Add(c.elapsed)); got != c.want {
			t.Errorf("%v 経過: got %s, want %s", c.elapsed, got, c.want)
		}
	}
}

func TestPomodoroCustomTimes(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	p := newPomodoro(now, 2*time.Hour, 90*time.Second)
	if got := p.clock(now); got != "120:00" {
		t.Errorf("集中の始まり: %s", got)
	}
	now = now.Add(2 * time.Hour)
	if !p.update(now) || p.clock(now) != "01:30" {
		t.Errorf("休憩の始まり: %s", p.clock(now))
	}
}

func TestParseTime(t *testing.T) {
	for text, want := range map[string]time.Duration{
		"50": 50 * time.Minute, "90s": 90 * time.Second, "1h30m": 90 * time.Minute, "24h": maxTime,
	} {
		if got, err := parseTime(text); err != nil || got != want {
			t.Errorf("%q: got %v %v, want %v", text, got, err, want)
		}
	}
	for _, text := range []string{"", "abc", "0", "-5", "25h", "99999999999999999999"} {
		if got, err := parseTime(text); err == nil {
			t.Errorf("%q がエラーにならない: %v", text, got)
		}
	}
}
