package main

import "testing"

func TestMemoryLevel(t *testing.T) {
	cases := []struct {
		usage, level, redness float64
		warning               bool
	}{
		{10, 0, 0, false},
		{30, 0, 0, false},
		{60, 0.5, 0, false},
		{89, 59.0 / 60, 0.8, false},
		{90, 1, 1, true},
		{100, 1, 1, true},
	}
	for _, c := range cases {
		m := newMemory()
		m.set(c.usage)
		if m.level() != c.level || m.redness() != c.redness || m.warning() != c.warning {
			t.Errorf("%v%%: level=%v redness=%v warning=%v", c.usage, m.level(), m.redness(), m.warning())
		}
	}
}

func TestMemorySmoothing(t *testing.T) {
	m := newMemory()
	m.set(30)
	m.set(90)

	m.update()
	if m.smooth <= 30 || m.smooth > 35 {
		t.Fatalf("1コマで急に変わった: %v", m.smooth)
	}
	for i := 0; i < fps*10; i++ {
		m.update()
	}
	if m.smooth < 89 {
		t.Fatalf("10秒たっても追いつかない: %v", m.smooth)
	}
}
