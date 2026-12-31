package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestAppName(t *testing.T) {
	for path, want := range map[string]string{
		"/Applications/Example.app/Contents/MacOS/Example":                                             "Example",
		"/Applications/My Browser.app/Contents/Frameworks/Helper (Renderer).app/Contents/MacOS/Helper": "My Browser",
		"/usr/local/bin/tool": "tool",
	} {
		if got := appName(path); got != want {
			t.Errorf("%s: got %q, want %q", path, got, want)
		}
	}
}

func TestTop(t *testing.T) {
	got := top(map[string]uint64{"a": 1, "b": 5, "c": 3, "d": 5}, 3)
	if len(got) != 3 || got[0].name != "b" || got[1].name != "d" || got[2].name != "c" {
		t.Errorf("並びがおかしい: %v", got)
	}
}

func TestShorten(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"Short", "Short"},
		{"A Very Long Name", "A Very Lo…"},
		{"とても長い名前のアプリ", "とても長…"},
		{"bad\x1b[2Jname", "bad[2Jname"},
	} {
		if got := shorten(c.in, 10); got != c.want || cells(got) > 10 {
			t.Errorf("%q: got %q（幅 %d）, want %q", c.in, got, cells(got), c.want)
		}
	}
}

func TestProcessMemory(t *testing.T) {
	used, err := processMemory(int32(os.Getpid()))
	if err != nil || used < 1<<20 || used > 1<<34 {
		t.Errorf("自分のメモリがおかしい: %d %v", used, err)
	}
}

// 使用率の2行は、どんな内訳でもちょうど画面の幅になり、左端がそろうこと。
func TestStatusFitsScreen(t *testing.T) {
	escape := regexp.MustCompile("\x1b\\[[0-9;]*[A-Za-z]")
	long := []app{{"とても長い名前のアプリケーション", 123 << 30}, {"Another Very Long Application", 45 << 30}, {"Third Long Application Name", 6 << 30}}
	short := []app{{"One", 2 << 30}, {"Two", 500 << 20}}

	for _, usage := range []float64{5, 72, 100} {
		c := &cpu{}
		c.set(usage)
		for _, apps := range [][]app{nil, short, long} {
			m := newMemory()
			m.set(usage)
			text := escape.ReplaceAllString(layoutOf(focus, 80, 24).renderStatus(c, m, apps, background(false)), "")
			if cells(text) != 2*80 {
				t.Fatalf("幅が %d: %q", cells(text), text)
			}
			if strings.Index(text, "CPU") != strings.Index(text[80:], "Memory") {
				t.Errorf("左端がそろっていない: %q", text)
			}
			if len(apps) > 0 && !strings.Contains(text, apps[0].label()) {
				t.Errorf("1位のアプリが出ていない: %q", text)
			}
		}
	}
}

// いちばん狭い画面でも、使用率と警告が切れずに収まること。
func TestStatusFitsNarrowScreen(t *testing.T) {
	c, m := &cpu{}, newMemory()
	c.set(100)
	m.set(100)
	lay := layoutOf(focus, minCols, minRows)
	if text := lay.renderStatus(c, m, nil, background(false)); !strings.Contains(text, "CPU    100%") || !strings.Contains(text, "Memory 100% (low)") {
		t.Errorf("途中で切れている: %q", text)
	}
	if text := lay.renderBrief(c, m, background(false)); !strings.Contains(text, "CPU 100%  Memory 100% (low)") {
		t.Errorf("途中で切れている: %q", text)
	}
}
