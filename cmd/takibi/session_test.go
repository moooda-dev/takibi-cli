package main

import (
	"strings"
	"testing"
	"time"
)

func newTestSession(now time.Time) *session {
	s := &session{timer: newPomodoro(now, focusTime, breakTime), usage: newMemory(), wood: "tipi", showApps: true, stars: true, cols: 80, rows: 24}
	s.relight()
	return s
}

// typeKeys は、文字列を1文字ずつ打つ。
func typeKeys(s *session, text string, now time.Time) {
	for i := 0; i < len(text); i++ {
		s.press(text[i], now)
	}
}

func TestCommands(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s := newTestSession(now)

	typeKeys(s, ":work 50\r", now)
	if got := s.timer.clock(now); got != "50:00" || s.prompt.failed {
		t.Errorf("集中が50分にならない: %s（%s）", got, s.prompt.message)
	}
	typeKeys(s, ":break 90s\r", now)
	if got := s.timer.clock(now); got != "50:00" {
		t.Errorf("休憩を変えたのに集中の残り時間が変わった: %s", got)
	}
	typeKeys(s, ":skip\r", now)
	if !s.timer.update(now) || s.timer.mode != rest || s.timer.clock(now) != "01:30" {
		t.Errorf("休憩へ進まない: %s", s.timer.clock(now))
	}
	for _, c := range []struct{ line, want string }{
		{"firewood", "yagura"}, {"firewood", "tipi"}, {"firewood yagura", "yagura"}, {"firewood tipi", "tipi"},
	} {
		if typeKeys(s, ":"+c.line+"\r", now); s.wood != c.want {
			t.Errorf("%s のあと: %s", c.line, s.wood)
		}
	}
	typeKeys(s, ":apps off\r", now)
	if s.showApps {
		t.Error("内訳が消えない")
	}
	typeKeys(s, ":quit\r", now)
	if !s.quit {
		t.Error("終わらない")
	}
}

// 間違ったコマンドはエラーを出し、何も変えないこと。
func TestBadCommands(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, line := range []string{"work abc", "focus abc", "break -1", "firewood log", "notify x", "stars x", "fire", "sound x", "transparent x", "volume 101", "volume", "memory x", "nothing"} {
		s := newTestSession(now)
		typeKeys(s, ":"+line+"\r", now)
		if !s.prompt.failed || s.prompt.message == "" {
			t.Errorf("%q がエラーにならない: %q", line, s.prompt.message)
		}
		if s.timer.clock(now) != "25:00" || s.wood != "tipi" || !s.showApps || s.quit {
			t.Errorf("%q で設定が変わった", line)
		}
	}
}

// 入力中は w や q もただの文字になり、Esc・Backspace・Ctrl+C が効くこと。
func TestPromptEditing(t *testing.T) {
	now := time.Now()
	s := newTestSession(now)

	typeKeys(s, ":wqm", now)
	if s.prompt.text != "wqm" || s.quit || s.wood != "tipi" {
		t.Errorf("入力中にキー操作が動いた: %q", s.prompt.text)
	}
	typeKeys(s, "\x7f\x7f", now)
	if s.prompt.text != "w" {
		t.Errorf("Backspace で消えない: %q", s.prompt.text)
	}
	typeKeys(s, "\x1b", now)
	if s.prompt.open {
		t.Error("Esc で閉じない")
	}
	typeKeys(s, ":abc\x03", now)
	if !s.quit {
		t.Error("入力中に Ctrl+C で終わらない")
	}
}

// 案内や長い入力も、画面の幅に収まること。
func TestPromptFitsScreen(t *testing.T) {
	now := time.Now()
	s := newTestSession(now)
	s.prompt.start()
	for i := 0; i < 200; i++ {
		s.press('a', now)
	}
	text, _, _ := s.prompt.line(now)
	questions := []string{timeQuestion("Work", 23*time.Hour+59*time.Minute+59*time.Second, nil).text}
	for _, line := range append(questions, keyHint, workHint, helpText, text) {
		if cells(line) > screenCols {
			t.Errorf("幅が %d: %s", cells(line), line)
		}
	}
	typeKeys(s, "\r", now) // 長いエラーも収まる
	if text, _, _ := s.prompt.line(now); cells(text) > screenCols {
		t.Errorf("エラーの幅が %d", cells(text))
	}
}

// 鑑賞モードで p を押し、質問に答えると、その長さでポモドーロが始まること。
func TestPomodoroQuestions(t *testing.T) {
	now := time.Now()
	for _, c := range []struct {
		keys        string
		watching    bool
		focus, rest time.Duration
	}{
		{"p\r\r", false, focusTime, breakTime}, // Enter だけなら、もとの長さ
		{"p50\r10\r", false, 50 * time.Minute, 10 * time.Minute},
		{"pabc\r0\r90s\r\r", false, 90 * time.Second, breakTime}, // 間違えたら聞き直す
		{"p\x1b", true, focusTime, breakTime},
		{"p50\r\x1b", true, focusTime, breakTime}, // 途中でやめたら、何も変えない
	} {
		s := newTestSession(now)
		s.watching = true
		typeKeys(s, c.keys, now)
		if s.watching != c.watching || s.timer.focusFor != c.focus || s.timer.restFor != c.rest || s.prompt.open {
			t.Errorf("%q: 鑑賞=%v 集中=%v 休憩=%v 入力欄=%v", c.keys, s.watching, s.timer.focusFor, s.timer.restFor, s.prompt.open)
		}
	}
}

// CPU とメモリの使用率は、集中中と鑑賞モードで見え、休憩中は見えないこと。m で内訳だけ消えること。
func TestMemoryIsShown(t *testing.T) {
	now := time.Now()
	s := newTestSession(now)
	s.usage.set(72)
	s.cpu.set(23.4)
	s.apps = breakdown{cpu: []app{{"Example", "12%"}}, memory: []app{{"Example", "2.0GB"}}}
	check := func(when string, usage, apps bool) {
		t.Helper()
		out := s.render(now)
		if strings.Contains(out, "CPU     23%") != usage || strings.Contains(out, "Memory  72%") != usage || strings.Contains(out, "Example 12%") != apps || strings.Contains(out, "Example 2.0GB") != apps {
			t.Errorf("%s: 使用率は %v、内訳は %v のはず", when, usage, apps)
		}
	}
	check("集中中", true, true)
	s.watching = true
	s.relight()
	check("鑑賞モード", true, true)
	typeKeys(s, "m", now)
	check("鑑賞モードで m", true, false)
	s.prompt.start()
	if out := s.render(now); !strings.Contains(out, "CPU 23%  Memory 72%") {
		t.Error("入力中に使用率が見えない")
	}
	s.prompt.open = false
	s.watching, s.showApps = false, true
	s.timer.mode = rest
	s.relight()
	check("休憩中", false, false)
}

// 鑑賞中はタイマーが進まず、ポモドーロに戻すと最初から数えること。
func TestSwitchModes(t *testing.T) {
	now := time.Now()
	s := newTestSession(now)
	typeKeys(s, "p", now)
	if s.mode() != watching || s.fire.lay != layoutOf(watching, 80, 24) {
		t.Fatal("鑑賞モードにならない")
	}
	later := now.Add(2 * focusTime)
	s.update(later)
	if s.timer.mode != focus {
		t.Error("鑑賞中にタイマーが進んだ")
	}
	typeKeys(s, ":skip\r", later)
	if !s.prompt.failed {
		t.Error("鑑賞中の skip がエラーにならない")
	}
	typeKeys(s, "p30\r\r", later) // 答えた時刻から、ちょうど30分を数える
	if got := s.timer.clock(later); got != "30:00" {
		t.Errorf("始まりの残り時間: %s", got)
	}
	if s.mode() != focus || s.timer.focusFor != 30*time.Minute || s.fire.lay != layoutOf(focus, 80, 24) {
		t.Error("ポモドーロが始まらない")
	}
	typeKeys(s, ":focus\r45\r", now) // 長さを書かなければ質問する
	if s.timer.focusFor != 45*time.Minute {
		t.Errorf("質問で長さが変わらない: %v", s.timer.focusFor)
	}
	typeKeys(s, ":watch\r", now)
	if !s.watching {
		t.Error("watch で鑑賞モードにならない")
	}
}

// 音を切って戻すと、もとの音量に戻ること。
func TestSoundToggle(t *testing.T) {
	now := time.Now()
	s := newTestSession(now)
	s.sound = &sound{master: 0.5}

	for _, c := range []struct {
		keys string
		on   bool
	}{
		{"s", false}, {"s", true}, {":sound off\r", false}, {":sound off\r", false},
		{":sound on\r", true}, {":sound\r", false}, {":volume 50\r", true},
	} {
		typeKeys(s, c.keys, now)
		if s.sound.on() != c.on || s.sound.master != 0.5 || s.prompt.failed {
			t.Errorf("%q: オン=%v 音量=%v（%s）", c.keys, s.sound.on(), s.sound.master, s.prompt.message)
		}
		if loud := s.sound.target(rest, 1) > 0; loud != c.on {
			t.Errorf("%q: 音が出る=%v", c.keys, loud)
		}
	}

	typeKeys(s, ":volume 0\rs", now) // 音量 0 からオンにしたら、聞こえる音量にする
	if !s.sound.on() || s.sound.master != 1 {
		t.Errorf("音量 0 からオンにならない: %v", s.sound.master)
	}
}

// 音源がないときは、落ちずに案内を出すこと。
func TestSoundToggleWithoutFile(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	now := time.Now()
	s := newTestSession(now)
	typeKeys(s, "s", now)
	if s.sound != nil || !s.prompt.failed {
		t.Errorf("案内が出ない: %q", s.prompt.message)
	}
	if text, _, _ := s.prompt.line(now); cells(text) > screenCols {
		t.Errorf("案内の幅が %d", cells(text))
	}
}

// 透過のときは、画面のどこにも黒の背景を指定しないこと。t で戻せること。
func TestTransparentToggle(t *testing.T) {
	now := time.Now()
	black := background(false)
	s := newTestSession(now)
	for i, want := range []bool{true, false, true} {
		typeKeys(s, "t", now)
		for _, watching := range []bool{true, false} {
			s.watching = watching
			s.relight()
			if got := !strings.Contains(s.render(now), black); got != want {
				t.Errorf("%d 回目、鑑賞=%v: 透過=%v、want %v", i+1, watching, got, want)
			}
		}
	}
}

// やり終えた集中だけを数え、鑑賞モードをはさんでも、始め直しても、回数が残ること。
func TestPomodoroCount(t *testing.T) {
	now := time.Now()
	s := newTestSession(now)
	check := func(when, want string) {
		t.Helper()
		if out := s.render(now); !strings.Contains(out, want) {
			t.Errorf("%s: %q が出ていない（終わった回数 %d）", when, want, s.timer.done)
		}
	}
	next := func() { // いまの集中か休憩を、最後まで進める
		now = s.timer.endsAt
		s.update(now)
		s.prompt.message = "" // 案内が消えたあとの表示を見る
	}
	check("始まり", "Work #1")
	next()
	check("1回目の休憩", "Break 05:00 | 1 done")
	next()
	check("2回目", "Work #2")

	typeKeys(s, ":skip\r", now)
	next()
	check("2回目を飛ばした休憩", "| 1 done")
	next()
	check("飛ばしたあと", "Work #2")
	next()
	typeKeys(s, ":skip\r", now) // 休憩を飛ばしても、終わった回数は変わらない
	next()
	check("休憩を飛ばしたあと", "Work #3")

	typeKeys(s, ":work 50\r", now)
	check("長さを変えたあと", "Work #3")
	typeKeys(s, "pp\r\r", now)
	check("鑑賞モードから戻ったあと", "Work #3")
}

// 止めているあいだは残り時間が減らず、再開すると続きから進むこと。
func TestPause(t *testing.T) {
	now := time.Now()
	for _, m := range []mode{focus, rest} {
		s := newTestSession(now)
		if m == rest {
			typeKeys(s, ":skip\r", now)
			s.update(now)
		}
		later := now.Add(time.Minute)
		left := s.timer.clock(later)
		typeKeys(s, " ", later)
		s.prompt.message = ""
		later = later.Add(3 * time.Hour)
		s.update(later)
		if s.timer.mode != m || s.timer.clock(later) != left || !strings.Contains(s.render(later), "(paused)") {
			t.Errorf("モード %v: 止まっていない: %s（%s のはず）", m, s.timer.clock(later), left)
		}
		typeKeys(s, ":pause\r", later)
		if s.timer.paused() || s.timer.clock(later) != left {
			t.Errorf("モード %v: 続きから再開しない: %s（%s のはず）", m, s.timer.clock(later), left)
		}
		if s.update(s.timer.endsAt); s.timer.mode == m {
			t.Errorf("モード %v: 再開したあと、次へ進まない", m)
		}
	}
}

// 止めたまま長さを変えると、止まったままになること。skip すると、次が動き出すこと。
func TestPauseThenChange(t *testing.T) {
	now := time.Now()
	s := newTestSession(now)
	typeKeys(s, " ", now.Add(time.Minute))
	later := now.Add(time.Hour)
	typeKeys(s, ":work 50\r", later)
	later = later.Add(time.Hour)
	if got := s.timer.clock(later); got != "50:00" || !s.timer.paused() {
		t.Errorf("長さを変えたあと: %s 停止=%v", got, s.timer.paused())
	}
	typeKeys(s, ":skip\r", later)
	s.update(later)
	if s.timer.mode != rest || s.timer.paused() || s.timer.clock(later.Add(time.Second)) != "04:59" {
		t.Errorf("skip のあと、休憩が動き出さない: %s", s.timer.clock(later))
	}
}

// stop でポモドーロをやめること。鑑賞モードでは、pause も stop もエラーになること。
func TestStop(t *testing.T) {
	now := time.Now()
	s := newTestSession(now)
	typeKeys(s, " :stop\r", now)
	if !s.watching {
		t.Error("鑑賞モードに戻らない")
	}
	for _, keys := range []string{" ", ":stop\r"} {
		s.prompt.failed = false
		if typeKeys(s, keys, now); !s.prompt.failed || !s.watching {
			t.Errorf("鑑賞モードの %q がエラーにならない", keys)
		}
	}
	typeKeys(s, "p\r\r", now) // 止めたままやめても、次は動いた状態で始まる
	if s.watching || s.timer.paused() {
		t.Error("止まったまま始まった")
	}
}

// 作業と休憩の時間を、途中でやめた分まで数えること。止めていたあいだと、
// 終わる時刻を過ぎたあとは数えないこと。始め直しても、合計が続くこと。
func TestRecord(t *testing.T) {
	start := time.Now()
	s := newTestSession(start)
	at := func(d time.Duration) time.Time { return start.Add(d) }

	typeKeys(s, " ", at(10*time.Minute))
	typeKeys(s, " ", at(70*time.Minute)) // 1時間止めた。残りは15分
	s.update(at(85 * time.Minute))       // 休憩へ
	s.update(at(5 * time.Hour))          // スリープから戻ると、休憩が終わっている
	typeKeys(s, ":work 50\r", at(5*time.Hour+3*time.Minute))
	typeKeys(s, ":stop\r", at(5*time.Hour+10*time.Minute))
	if want := (record{done: 1, worked: 35 * time.Minute, rested: breakTime}); s.timer.record != want {
		t.Errorf("記録: got %+v, want %+v", s.timer.record, want)
	}

	typeKeys(s, "p\r\r", at(9*time.Hour)) // 鑑賞していた時間は数えない
	typeKeys(s, "p", at(9*time.Hour+40*time.Second))
	if want := 35*time.Minute + 40*time.Second; s.timer.worked != want || s.timer.done != 1 {
		t.Errorf("始め直したあと: got %+v, want 作業 %v", s.timer.record, want)
	}
}

// ポモドーロをやめると結果が出て、時間がたつか、キーを押すと消えること。
func TestResult(t *testing.T) {
	now := time.Now()
	s := newTestSession(now)
	shown := func(now time.Time) bool { return strings.Contains(s.render(now), "done\x1b") }

	typeKeys(s, "p", now.Add(50*time.Second))
	if shown(now) {
		t.Error("すぐにやめたのに結果が出た")
	}
	typeKeys(s, "p\r\r", now)
	now = s.timer.endsAt
	s.update(now)
	for _, keys := range []string{"p", ":stop\r", ":watch\r"} {
		typeKeys(s, keys, now)
		out := s.render(now)
		if !strings.Contains(out, "pomodoro done") || !strings.Contains(out, "Work   25 min") {
			t.Errorf("%q で結果が出ない", keys)
		}
		if s.update(now.Add(resultTime - time.Second)); !shown(now) {
			t.Errorf("%q: 早く消えた", keys)
		}
		if s.update(now.Add(resultTime)); shown(now) {
			t.Errorf("%q: 時間がたっても消えない", keys)
		}
		typeKeys(s, "p\r\r", now)
	}
	typeKeys(s, "p", now)
	if typeKeys(s, "w", now); shown(now) || s.wood != "yagura" {
		t.Error("キーを押しても消えない、またはキーが効かない")
	}
	if s.watch(now); !s.resultUntil.IsZero() {
		t.Error("もともと鑑賞モードなのに結果が出た")
	}
}

func TestSpellTotal(t *testing.T) {
	for d, want := range map[time.Duration]string{
		0: "0 min", 9500 * time.Millisecond: "9 sec", 25*time.Minute + 40*time.Second: "25 min",
		time.Hour: "1 h 0 min", 100 * time.Minute: "1 h 40 min", 26 * time.Hour: "26 h 0 min",
	} {
		if got := spellTotal(d); got != want {
			t.Errorf("%v: got %q, want %q", d, got, want)
		}
	}
}

// f と fire で消したりつけたりできること。画面の大きさが変わっても、消えたままなこと。
// ポモドーロ中は消せないこと。
func TestFireCommand(t *testing.T) {
	now := time.Now()
	s := newTestSession(now)
	typeKeys(s, "f", now)
	if !s.prompt.failed || s.fire.stage.phase != burning {
		t.Error("ポモドーロ中に消えた")
	}
	typeKeys(s, "p", now)
	for _, c := range []struct {
		keys string
		lit  bool
	}{{"f", false}, {"f", true}, {":fire off\r", false}, {":fire off\r", false}, {":fire on\r", true}, {":fire on\r", true}, {":fire\r", false}} {
		typeKeys(s, c.keys, now)
		if got := s.fire.stage.phase != dying; got != c.lit || s.prompt.failed {
			t.Errorf("%q: 燃えている=%v（%s）", c.keys, got, s.prompt.message)
		}
	}
	run(s.fire, 15)
	s.resize(100, 30, now)
	s.resize(100, 30, now.Add(time.Second))
	if s.cols != 100 || s.fire.stage.phase != dying || heatOf(s.fire) > 0 {
		t.Error("画面の大きさを変えたら、火がついた")
	}
	s.usage.set(72)
	s.prompt.message = ""
	if !strings.Contains(s.render(now), "Memory  72%") {
		t.Error("消えているあいだ、使用率が見えない")
	}
	typeKeys(s, "f", now) // 灰になったあとなら、薪を組むところから始まる
	typeKeys(s, "f", now)
	if !s.fire.stage.stacking() || !s.prompt.failed {
		t.Error("薪を組んでいる途中で消えた、または組み始めない")
	}
	typeKeys(s, "p\r\r", now) // ポモドーロは、いつも燃えている状態で始まる
	if s.fire.stage.phase != burning {
		t.Error("ポモドーロを始めても、火がつかない")
	}
}
