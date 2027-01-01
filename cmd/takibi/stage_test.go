package main

import "testing"

// run は、焚き火を seconds 秒ぶん進める。
func run(s *scene, seconds float64) {
	for i := 0; i < int(seconds*fps); i++ {
		s.update(0.7)
	}
}

// heatOf は、炎の熱の合計。
func heatOf(s *scene) float64 {
	sum := 0.0
	for _, row := range s.heat {
		for _, v := range row {
			sum += v
		}
	}
	return sum
}

// 消すと、炎が消えて煙が上がり、薪が崩れて灰だけが残ること。どの組み方と大きさでも同じ。
func TestExtinguish(t *testing.T) {
	for name, logs := range woodStyles {
		for _, lay := range []layout{
			layoutOf(watching, 80, 24), layoutOf(watching, minCols, minRows), layoutOf(watching, 200, 60),
		} {
			s := newScene(lay, logs)
			run(s, 3)
			s.extinguish()
			run(s, fireOut+4)
			if got := heatOf(s); got > 0 {
				t.Errorf("%s %d×%d: 炎が残っている: %v", name, lay.cols, lay.rows, got)
			}
			smoke := 0.0
			for _, row := range s.smoke {
				for _, v := range row {
					smoke += v
				}
			}
			if smoke < 1 {
				t.Errorf("%s %d×%d: 煙が上がらない: %v", name, lay.cols, lay.rows, smoke)
			}

			run(s, 8)
			count := 0
			for y, row := range s.wood {
				for x, p := range row {
					if !p.covered {
						continue
					}
					count++
					if p.ash < 1 || float64(lay.boxH-1-y) > lay.woodSize*0.4 {
						t.Fatalf("%s %d×%d: (%d, %d) に薪が残っている", name, lay.cols, lay.rows, x, y)
					}
				}
			}
			if count == 0 {
				t.Errorf("%s %d×%d: 灰がない", name, lay.cols, lay.rows)
			}
			for _, row := range s.paint(0, false) {
				for _, c := range row {
					for _, v := range []float64{c.r, c.g, c.b} {
						if !(v >= 0 && v <= 255) {
							t.Fatalf("色が範囲外: %v", c)
						}
					}
				}
			}
		}
	}
}

// 崩れても、元の組み方は変わらないこと。薪は、全部が1回ずつ地面に落ちること。
func TestCollapse(t *testing.T) {
	for name, logs := range woodStyles {
		first := logs[0]
		count := 0
		for i := 0; i < 15*fps; i++ {
			now := float64(i) / fps
			collapse(logs, now)
			count += landed(logs, now, now+1.0/fps)
		}
		if logs[0] != first {
			t.Errorf("%s: 元の組み方が変わった", name)
		}
		if count != len(logs) {
			t.Errorf("%s: 落ちた薪が %d 本（%d 本のはず）", name, count, len(logs))
		}
		for i, l := range collapse(logs, ashDone) {
			if max(l.footY, l.tipY) > 0.35 {
				t.Errorf("%s: %d 本目が倒れていない: %+v", name, i, l)
			}
		}
	}
}

// 薪を積み終わると元の組み方になり、火がついて、いつもの大きさまで燃え広がること。
func TestKindle(t *testing.T) {
	for name, logs := range woodStyles {
		for _, lay := range []layout{layoutOf(watching, 80, 24), layoutOf(watching, minCols, minRows)} {
			s := newScene(lay, logs)
			run(s, 3)
			s.extinguish()
			run(s, 15)
			if !s.kindle() {
				t.Errorf("%s: 灰になったのに、組み直さない", name)
			}
			s.setWood(logs)
			run(s, 0.3)
			for _, l := range pile(logs, s.stage.time, 2) {
				if l.bottom() < 1 {
					t.Errorf("%s: 始まる前から薪がある", name)
				}
			}
			for s.stage.stacking() {
				if heatOf(s) > 0 {
					t.Fatalf("%s: 組み終わる前に燃えた", name)
				}
				s.update(0.7)
			}
			for i, l := range pile(logs, s.stage.litAt-0.5, 2) {
				if l != logs[i] {
					t.Errorf("%s: %d 本目が元の場所にない", name, i)
				}
			}
			run(s, 1)
			small := heatOf(s)
			run(s, charTime)
			if small <= 0 || heatOf(s) < small*1.5 {
				t.Errorf("%s: 燃え広がらない: %v→%v", name, small, heatOf(s))
			}
			if s.stage.phase != burning {
				t.Errorf("%s: いつもの焚き火に戻らない", name)
			}
		}
	}
}

// 薪が崩れる前なら、組み直さずに火が戻ること。途中で切り替えても、火の強さが飛ばないこと。
func TestKindleBeforeCollapse(t *testing.T) {
	s := newScene(layoutOf(watching, 80, 24), woodStyles["tipi"])
	run(s, 1)
	s.extinguish()
	run(s, 1.5)
	before := s.stage.levels()
	if s.kindle() {
		t.Error("崩れる前なのに組み直した")
	}
	if now := s.stage.levels(); now != before {
		t.Errorf("火をつけたときに様子が飛んだ: %+v→%+v", before, now)
	}
	run(s, 1)
	before = s.stage.levels()
	s.extinguish()
	if now := s.stage.levels(); now.power != before.power || now.ember != before.ember {
		t.Errorf("消したときに様子が飛んだ: %+v→%+v", before, now)
	}
}
