package main

import (
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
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
	got := top(map[string]float64{"a": 1, "b": 5, "c": 3, "d": 5, "e": 0.4}, 3, 0.5, percentText)
	if want := []app{{"b", "5%"}, {"d", "5%"}, {"c", "3%"}}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := top(map[string]float64{"a": 0.4}, 3, 0.5, percentText); len(got) != 0 {
		t.Errorf("0%% になるアプリが載っている: %v", got)
	}
}

func TestBytesText(t *testing.T) {
	for bytes, want := range map[float64]string{2 << 30: "2.0GB", 500 << 20: "500MB", 1023.9 * (1 << 20): "1023MB"} {
		if got := bytesText(bytes); got != want {
			t.Errorf("got %s, want %s", got, want)
		}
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
	bytes, err := processMemory(int32(os.Getpid()))
	if err != nil || bytes < 1<<20 || bytes > 1<<34 {
		t.Errorf("自分のメモリがおかしい: %d %v", bytes, err)
	}
}

// CPU 時間を正しく読めること。OS の別の機能で測った、自分の CPU 時間と比べる。
func TestProcessCPUTime(t *testing.T) {
	self := func() time.Duration {
		var r syscall.Rusage
		if err := syscall.Getrusage(syscall.RUSAGE_SELF, &r); err != nil {
			t.Fatal(err)
		}
		return time.Duration(r.Utime.Nano() + r.Stime.Nano())
	}
	for start := time.Now(); time.Since(start) < 300*time.Millisecond; { // CPU を使う
	}
	want := self()
	times, err := cpuTimes()
	got := times[int32(os.Getpid())].spent
	if err != nil || (got-want).Abs() > 100*time.Millisecond {
		t.Errorf("got %v, want %v（%v）", got, want, err)
	}
}

func TestParsePS(t *testing.T) {
	got := parsePS("    1  12:34.56 /sbin/launchd\n 4321 1:02:03 /Applications/My App.app/Contents/MacOS/My App\n   77   0:00.10 -zsh\nbroken line\n")
	want := map[int32]cpuTime{
		1:    {"/sbin/launchd", 12*time.Minute + 34560*time.Millisecond},
		4321: {"/Applications/My App.app/Contents/MacOS/My App", time.Hour + 2*time.Minute + 3*time.Second},
		77:   {"zsh", 100 * time.Millisecond},
	}
	if !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// 1回目は CPU の内訳が空で、2回目からは、忙しいアプリが載ること。
func TestAppMeter(t *testing.T) {
	var m appMeter
	first, err := m.read()
	if err != nil || len(first.cpu) != 0 || len(first.memory) == 0 {
		t.Fatalf("1回目: %v %v", first, err)
	}
	for start := time.Now(); time.Since(start) < 300*time.Millisecond; {
	}
	second, err := m.read()
	if err != nil || len(second.cpu) == 0 || len(second.cpu) > topApps {
		t.Errorf("2回目: %v %v", second, err)
	}
}

// 使用率の2行は、どんな内訳でもちょうど画面の幅になり、左端がそろうこと。
func TestStatusFitsScreen(t *testing.T) {
	escape := regexp.MustCompile("\x1b\\[[0-9;]*[A-Za-z]")
	long := []app{{"とても長い名前のアプリケーション", "123.0GB"}, {"Another Very Long Application", "45.0GB"}, {"Third Long Application Name", "6.0GB"}}
	short := []app{{"One", "2.0GB"}, {"Two", "500MB"}}

	for _, usage := range []float64{5, 72, 100} {
		c := &cpu{}
		c.set(usage)
		for _, apps := range []breakdown{{}, {memory: short}, {cpu: long}, {short, long}, {long, short}} {
			m := newMemory()
			m.set(usage)
			text := escape.ReplaceAllString(layoutOf(focus, 80, 24).renderStatus(c, m, apps, background(false)), "")
			if cells(text) != 2*80 {
				t.Fatalf("幅が %d: %q", cells(text), text)
			}
			if upper, _, _ := strings.Cut(text, "Memory"); (cells(upper) - 80) != strings.Index(text, "CPU") {
				t.Errorf("左端がそろっていない: %q", text)
			}
			for _, list := range [][]app{apps.cpu, apps.memory} {
				if len(list) > 0 && !strings.Contains(text, list[0].label()) {
					t.Errorf("1位のアプリが出ていない: %q", text)
				}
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
	if text := lay.renderStatus(c, m, breakdown{}, background(false)); !strings.Contains(text, "CPU    100%") || !strings.Contains(text, "Memory 100% (low)") {
		t.Errorf("途中で切れている: %q", text)
	}
	if text := lay.renderBrief(c, m, background(false)); !strings.Contains(text, "CPU 100%  Memory 100% (low)") {
		t.Errorf("途中で切れている: %q", text)
	}
}
