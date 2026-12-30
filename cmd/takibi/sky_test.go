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
		canvas := s.fire.paint(0, i%2 == 0)
		marks := s.fire.marks(canvas)
		if len(marks) < 5 {
			t.Fatalf("星が少なすぎる: %d", len(marks))
		}
		for at := range marks {
			y, x := at[0]*2, at[1]
			if s.fire.wood[y][x].covered || seen(canvas[y][x]) <= 0 || seen(canvas[y+1][x]) <= 0 {
				t.Fatalf("星が炎か薪に重なっている: %v", at)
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
