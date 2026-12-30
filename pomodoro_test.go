package main

import (
	"testing"
	"time"
)

func TestPomodoroSwitches(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	p := newPomodoro(now)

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
	p := newPomodoro(start)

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
