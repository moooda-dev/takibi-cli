package main

import "testing"

// どの組み方も、両モードの画面からはみ出さず、手前と奥の両方の薪が見えること。
func TestWoodFits(t *testing.T) {
	for name, logs := range woodStyles {
		for _, lay := range []layout{focusLayout, restLayout} {
			front, back := 0, 0
			wood := newWood(logs, lay.width, lay.height, lay.woodSize)
			for y, row := range wood {
				for x, p := range row {
					if !p.covered {
						continue
					}
					if y == 0 || x == 0 || x == lay.width-1 {
						t.Errorf("%s: 薪が画面の端に届いている (%d, %d)", name, x, y)
					}
					if p.front {
						front++
					} else {
						back++
					}
				}
			}
			if front == 0 || back == 0 {
				t.Errorf("%s: 手前=%d 奥=%d", name, front, back)
			}
		}
	}
}

func TestFindWood(t *testing.T) {
	if _, err := findWood("tipi"); err != nil {
		t.Error(err)
	}
	if _, err := findWood("unknown"); err == nil {
		t.Error("知らない名前なのにエラーにならない")
	}
}
