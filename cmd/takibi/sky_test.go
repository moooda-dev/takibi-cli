package main

import (
	"testing"
	"time"
)

// 星は鑑賞モードだけに出て、炎や薪には重ならないこと。
func TestStarsOnlyInWatchMode(t *testing.T) {
	now := time.Now()
	s := newTestSession(now)
	if s.fire.sky != nil {
		t.Error("集中中に星が出ている")
	}
	s.watching = true
	s.relight()
	for i := 0; i < 300; i++ {
		s.fire.update(1)
		s.fire.paint(0, i%2 == 0)
		marks := s.fire.marks()
		if len(marks) < 20 {
			t.Fatalf("星が少なすぎる: %d", len(marks))
		}
		for at, g := range marks {
			y, x := at[0]*2, at[1]
			if s.fire.wood[y][x].covered && s.fire.wood[y+1][x].covered {
				t.Fatalf("星が薪に重なっている: %v", at)
			}
			if g.mark != bigStar && (g.mark <= braille || g.mark > braille+0xff) || cells(string(g.mark)) != 1 {
				t.Fatalf("星の文字がおかしい: %U", g.mark)
			}
		}
	}
	s.watching = false
	s.relight()
	if s.fire.sky != nil {
		t.Error("ポモドーロに戻しても星が残っている")
	}
}

// 流れ星は、空いているところに見え、やがて消えること。
func TestMeteor(t *testing.T) {
	for try := 0; try < 200; try++ {
		s := newSky(80, 46)
		s.launch()
		lit := false
		for i := 0; i < meteorLife; i++ {
			canvas := make([][]rgb, 46)
			for y := range canvas {
				canvas[y] = make([]rgb, 80)
			}
			s.drawMeteor(canvas)
			for _, row := range canvas {
				for _, c := range row {
					if c.r > 255 || c.g > 255 || c.b > 255 {
						t.Fatalf("色が範囲外: %v", c)
					}
					lit = lit || c != rgb{}
				}
			}
			s.update()
		}
		if !lit || s.meteor.life != 0 {
			t.Fatalf("見えた=%v 残り=%d", lit, s.meteor.life)
		}
	}
}

// 空がどれだけ回っても、星が途切れないこと。
func TestSkyTurns(t *testing.T) {
	s := newSky(80, 46)
	for i := 0; i < 24; i++ {
		s.time = turnTime * float64(i) / 24
		s.shine()
		if n := len(s.glyphs()); n < 40 || n > 600 {
			t.Errorf("%d/24 回ったところで、星が %d 個", i, n)
		}
	}
}

// n で星空を消したり出したりでき、消したままモードを行き来しても出てこないこと。
func TestStarsToggle(t *testing.T) {
	now := time.Now()
	s := newTestSession(now)
	typeKeys(s, "p", now) // 鑑賞モードへ
	if s.fire.sky == nil {
		t.Fatal("星空が出ない")
	}
	typeKeys(s, "n", now)
	if s.fire.sky != nil {
		t.Error("星空が消えない")
	}
	typeKeys(s, "p\r\rp", now)
	if !s.watching || s.fire.sky != nil {
		t.Error("モードを行き来したら星空が出てきた")
	}
	typeKeys(s, ":stars on\r", now)
	if s.fire.sky == nil {
		t.Error("stars on で出ない")
	}
}
