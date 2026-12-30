package main

import "testing"

// どの組み方も、両モードの画面からはみ出さないこと。
func TestWoodFits(t *testing.T) {
	for name, logs := range woodStyles {
		for _, lay := range []layout{focusLayout, restLayout} {
			count := 0
			for y, row := range newWood(logs, lay.width, lay.height, lay.woodSize) {
				for x, p := range row {
					if !p.covered {
						continue
					}
					count++
					if y == 0 || x == 0 || x == lay.width-1 {
						t.Errorf("%s: 薪が画面の端に届いている (%d, %d)", name, x, y)
					}
				}
			}
			if count == 0 {
				t.Errorf("%s: 薪が描かれていない", name)
			}
		}
	}
}

// 薪は炎の裏にある。明るい炎のところでは、木肌より炎の色が勝つこと。
func TestFlameCoversWood(t *testing.T) {
	p := woodPixel{covered: true, tone: 1}
	fire := colorOf(0.6)
	if got := p.cover(fire, 1); got.r < fire.r*0.7 || got.g < fire.g*0.7 {
		t.Errorf("炎が薪に隠れている: got %v, 炎 %v", got, fire)
	}
	if got := p.cover(rgb{}, 1); got != bark {
		t.Errorf("炎のないところで薪が見えない: %v", got)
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
