package main

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// 切り替わるたびに1回だけ、次にやることと長さを知らせること。
func TestAnnounce(t *testing.T) {
	now := time.Now()
	var got []string
	s := newTestSession(now)
	s.notify = func(title, body string) { got = append(got, title+" "+body) }
	s.notifying = true

	now = now.Add(focusTime)
	s.update(now)
	s.update(now.Add(time.Second))
	now = now.Add(breakTime)
	s.update(now)
	want := []string{"takibi | Work finished Take a break for 5 min", "takibi | Break finished Work for 25 min"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}

	got = nil
	typeKeys(s, ":skip\r", now)
	s.update(now)
	if s.timer.mode != rest || len(got) != 0 {
		t.Errorf("skip で通知した: %q", got)
	}
	now = now.Add(breakTime)
	s.update(now)
	if len(got) != 1 {
		t.Errorf("skip の次の切り替わりが通知されない: %q", got)
	}

	got = nil
	typeKeys(s, ":notify off\r", now)
	now = now.Add(focusTime)
	s.update(now)
	if len(got) != 0 {
		t.Errorf("オフなのに通知した: %q", got)
	}

	s.notifying = true
	typeKeys(s, ":watch\r", now)
	s.update(now.Add(24 * time.Hour))
	if len(got) != 0 {
		t.Errorf("鑑賞モードで通知した: %q", got)
	}
}

// 文章は、スクリプトの一部ではなく、引数として渡ること。
func TestNotifyCommands(t *testing.T) {
	title, body := `a" & (do shell script "x") & "`, "b"
	command := notifyCommands("darwin", title, body)[0]
	if n := len(command); command[n-2] != title || command[n-1] != body {
		t.Errorf("引数になっていない: %q", command)
	}
	for _, part := range notifyCommands("windows", title, body)[0] {
		if strings.Contains(part, title) {
			t.Errorf("スクリプトに文章が混ざっている: %q", part)
		}
	}
	if notifyCommands("plan9", title, body) != nil {
		t.Error("対応していない OS で、コマンドを動かそうとした")
	}
}
