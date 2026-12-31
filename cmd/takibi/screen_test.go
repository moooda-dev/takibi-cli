package main

import (
	"regexp"
	"strconv"
	"testing"
	"time"
)

// どんな大きさでも、絵とタイマーが画面に収まり、互いに重ならないこと。
func TestLayoutFits(t *testing.T) {
	for cols := 1; cols <= 400; cols += 7 {
		for rows := 1; rows <= 140; rows += 3 {
			w, h := max(cols, minCols), max(rows, minRows)
			for _, m := range []mode{focus, rest, watching} {
				l := layoutOf(m, cols, rows)
				bottom := l.row + l.height/2 - 1
				free := statusRows // 絵の下に空けておく行数
				if m == rest {
					free = 1
				}
				if l.col < 1 || l.row < 1 || l.col+l.width-1 > w || bottom > h-free || l.height%2 != 0 {
					t.Fatalf("%d×%d: 絵がはみ出している: %+v", cols, rows, l)
				}
				if l.boxX < 0 || l.boxY < 0 || l.boxX+l.boxW > l.width || l.boxY+l.boxH != l.height {
					t.Fatalf("%d×%d: 炎の範囲がおかしい: %+v", cols, rows, l)
				}
				if m == focus && (l.timerRow < 1 || l.timerRow+5 > l.row) {
					t.Fatalf("%d×%d: タイマーと焚き火が重なっている: %+v", cols, rows, l)
				}
			}
		}
	}
}

// カーソルの移動先が、いつも画面の中にあること。小さすぎる画面でも落ちないこと。
func TestRenderStaysInScreen(t *testing.T) {
	move := regexp.MustCompile("\x1b\\[(\\d+);(\\d+)H")
	now := time.Now()
	for _, size := range [][2]int{{1, 1}, {39, 30}, {40, 14}, {80, 24}, {81, 25}, {133, 41}, {200, 60}} {
		for _, m := range []mode{focus, rest, watching} {
			s := newTestSession(now)
			s.cols, s.rows = size[0], size[1]
			s.watching = m == watching
			if m == rest {
				s.timer.mode = rest
			}
			s.relight()
			if m == watching { // 桁の多い結果も、画面に収まること
				s.timer.record = record{done: 100, worked: 100*time.Hour + 59*time.Minute, rested: time.Hour}
				s.resultUntil = now.Add(time.Hour)
			}
			for i := 0; i < 5; i++ {
				s.update(now)
				for _, at := range move.FindAllStringSubmatch(s.render(now), -1) {
					row, _ := strconv.Atoi(at[1])
					col, _ := strconv.Atoi(at[2])
					if row < 1 || row > size[1] || col < 1 || col > size[0] {
						t.Fatalf("%v: 画面の外へ動いた: %d 行 %d 列", size, row, col)
					}
				}
			}
		}
	}
}

// 大きさが落ち着いてから作り直し、炎とタイマーは続きのままになること。
func TestResize(t *testing.T) {
	now := time.Now()
	s := newTestSession(now)
	for i := 0; i < 60; i++ {
		s.update(now)
	}
	left := s.timer.clock(now)
	s.resize(120, 40, now)
	if s.cols != 80 {
		t.Error("引っぱっている途中で作り直した")
	}
	s.resize(120, 40, now.Add(200*time.Millisecond))
	if s.cols != 120 || s.fire.lay != layoutOf(focus, 120, 40) {
		t.Error("大きさが変わらない")
	}
	hot := 0.0
	for _, row := range s.fire.heat {
		for _, v := range row {
			hot = max(hot, v)
		}
	}
	if hot < 0.5 || s.timer.clock(now) != left {
		t.Errorf("続きになっていない: 炎=%v タイマー=%s", hot, s.timer.clock(now))
	}
}

// 変わらない絵は描き直さず、変わったマスだけを描くこと。
func TestPainterDrawsOnlyChanges(t *testing.T) {
	canvas := make([][]rgb, 4)
	for y := range canvas {
		canvas[y] = make([]rgb, 10)
	}
	var p painter
	if p.render(canvas, nil, 1, 1) == "" {
		t.Error("最初に描かれない")
	}
	if got := p.render(canvas, nil, 1, 1); got != "" {
		t.Errorf("変わらないのに描いた: %q", got)
	}
	canvas[2][3] = rgb{200, 100, 0}
	if got, want := p.render(canvas, nil, 5, 11), "\x1b[6;14H\x1b[38;2;200;100;0m\x1b[48;2;0;0;0m▀"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	p.forget()
	if p.render(canvas, nil, 1, 1) == "" {
		t.Error("画面を消したあとに描かれない")
	}
}

// 見出しは行の全体を描き、「(paused)」が消えたあとに文字が残らないこと。
func TestTitleCoversRow(t *testing.T) {
	now := time.Now()
	lay := layoutOf(focus, 80, 24)
	title := regexp.MustCompile("^\x1b\\[\\d+;1H[^#]*Work #1[^\x1b]*")
	for _, paused := range []bool{true, false} {
		p := newPomodoro(now, focusTime, breakTime)
		if paused {
			p.pause(now)
		}
		line := title.FindString(lay.renderTimer(p, now, background(false)))
		line = regexp.MustCompile("\x1b\\[[0-9;]*[A-Za-z]").ReplaceAllString(line, "")
		if cells(line) != lay.cols {
			t.Errorf("停止=%v: 見出しの幅が %d: %q", paused, cells(line), line)
		}
	}
}
