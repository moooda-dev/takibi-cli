package main

import "testing"

// どの組み方も、両モードの画面からはみ出さないこと。
func TestWoodFits(t *testing.T) {
	for name, logs := range woodStyles {
		for _, lay := range []layout{
			layoutOf(focus, 80, 24), layoutOf(rest, 80, 24), layoutOf(focus, 200, 60), layoutOf(rest, 200, 60),
			layoutOf(focus, minCols, minRows), layoutOf(rest, minCols, minRows),
		} {
			count := 0
			for y, row := range newWood(logs, lay.boxW, lay.boxH, lay.woodSize) {
				for x, p := range row {
					if !p.covered {
						continue
					}
					count++
					if y == 0 || x == 0 || x == lay.boxW-1 {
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
	if got := p.cover(fire, 1, 0); got.r < fire.r*0.7 || got.g < fire.g*0.7 {
		t.Errorf("炎が薪に隠れている: got %v, 炎 %v", got, fire)
	}
	if got := p.cover(rgb{}, 1, 0); got != bark {
		t.Errorf("炎のないところで薪が見えない: %v", got)
	}
}

// 焦げると暗くなり、割れ目は熾火が強いほど赤く光ること。
func TestWoodCharAndCrack(t *testing.T) {
	plain := woodPixel{covered: true, tone: 1}
	burnt := woodPixel{covered: true, tone: 1, char: 1}
	if p, b := plain.cover(rgb{}, 1, 0), burnt.cover(rgb{}, 1, 0); b.r >= p.r {
		t.Errorf("焦げが木肌より明るい: 焦げ=%v 木肌=%v", b, p)
	}
	burnt.crack = 1
	if dim, hot := burnt.cover(rgb{}, 1, 0.1), burnt.cover(rgb{}, 1, 1); hot.r <= dim.r {
		t.Errorf("割れ目が光らない: 弱=%v 強=%v", dim, hot)
	}
}

func TestFindWood(t *testing.T) {
	for name := range woodStyles {
		if got, err := findWood(name); err != nil || got != name || woodLabels[name] == "" {
			t.Errorf("%s: got %q %v", name, got, err)
		}
	}
	if got, _ := findWood("Tipy"); got != "tipi" {
		t.Errorf("書き間違いを拾えない: %q", got)
	}
	if _, err := findWood("unknown"); err == nil {
		t.Error("知らない名前なのにエラーにならない")
	}
}

// 切り替えを続けると、全部の組み方を通って元に戻ること。
func TestNextWood(t *testing.T) {
	name, seen := "tipi", map[string]bool{}
	for range woodStyles {
		seen[name] = true
		name = nextWood(name)
	}
	if name != "tipi" || len(seen) != len(woodStyles) {
		t.Errorf("一周しない: %v、最後は %s", seen, name)
	}
}
