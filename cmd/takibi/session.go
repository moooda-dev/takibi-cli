package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	keyHint  = "<:> command  <p> pomodoro  <w> wood  <n> stars  <s> sound  <f> fire  <q> quit"
	workHint = "<:> command  <space> pause  <p> stop  <w> wood  <s> sound  <t> clear  <q> quit"
	helpText = "pomodoro work break pause skip stop wood stars sound volume clear notify fire"
)

const resultTime = 12 * time.Second // ポモドーロの結果を出しておく長さ

// session は、動いているあいだに変わるものの全部。
type session struct {
	timer  *pomodoro
	fire   *scene
	usage  *memory
	cpu    cpu
	sound  *sound
	prompt prompt
	screen painter

	cols, rows int       // 画面の大きさ（文字）
	resizing   [2]int    // 変わりつつある新しい大きさ
	resizedAt  time.Time // その大きさになった時刻

	watching bool      // 鑑賞モードなら true。タイマーは止まっている
	question *question // 答えを待っている質問。なければ nil
	cleared  bool      // 画面を消してから描くべきなら true

	resultUntil time.Time // ポモドーロの結果を、この時刻まで出す。出していなければ、ゼロ値

	wood      string    // 薪の組み方の名前
	soundPath string    // -sound で指定された音源
	apps      breakdown // CPU とメモリを多く使っているアプリ
	showApps  bool      // 内訳を出すなら true
	quit      bool

	notify    func(title, body string) // 通知を出す関数
	notifying bool                     // 切り替わりを通知するなら true
	skipped   bool                     // skip で切り替えるところなら true

	transparent bool // 背景を塗らないなら true
	stars       bool // 鑑賞モードで星空を出すなら true
}

// mode は、いまのモードを返す。
func (s *session) mode() mode {
	if s.watching {
		return watching
	}
	return s.timer.mode
}

// relight は、いまのモードの大きさで火をつけ直す。
func (s *session) relight() {
	s.fire = newScene(layoutOf(s.mode(), s.cols, s.rows), woodStyles[s.wood])
	s.raiseSky()
	s.cleared = true // 前のモードの表示が残らないようにする
}

// resize は、画面の大きさが変わっていたら、それに合わせて作り直す。
// ウィンドウの端を引っぱっている途中に何度も作り直さないよう、落ち着くまで少し待つ。
func (s *session) resize(cols, rows int, now time.Time) {
	size := [2]int{cols, rows}
	if size != s.resizing {
		s.resizing, s.resizedAt = size, now
	}
	if size == [2]int{s.cols, s.rows} || now.Sub(s.resizedAt) < 150*time.Millisecond {
		return
	}
	s.cols, s.rows = cols, rows
	old := s.fire
	s.relight()
	s.fire.inherit(old)
}

// raiseSky は、鑑賞モードなら星空を出す。
func (s *session) raiseSky() {
	s.fire.sky = nil
	if s.watching && s.stars {
		s.fire.sky = newSky(s.fire.lay.width, s.fire.lay.height)
	}
}

// setStars は、星空を出すかどうかを変える。arg が空なら、いまと逆にする。
func (s *session) setStars(arg string) (string, error) {
	switch arg {
	case "":
		s.stars = !s.stars
	case "on":
		s.stars = true
	case "off":
		s.stars = false
	default:
		return "", errors.New("Use stars on or stars off")
	}
	s.raiseSky()
	switch {
	case !s.stars:
		return "Stars off", nil
	case !s.watching:
		return "Stars will show in watch mode", nil
	}
	return "Stars on", nil
}

// setFire は、鑑賞モードの焚き火を消したり、つけたりする。arg が空なら、いまと逆にする。
func (s *session) setFire(arg string) (string, error) {
	if !s.watching {
		return "", errors.New("Only available in watch mode")
	}
	lit := s.fire.stage.phase != dying
	on := !lit
	switch arg {
	case "":
	case "on":
		on = true
	case "off":
		on = false
	default:
		return "", errors.New("Use fire on or fire off")
	}
	switch {
	case on == lit && on:
		return "The fire is already burning", nil
	case on == lit:
		return "The fire is already out", nil
	case on:
		if s.fire.kindle() {
			return "Stacking the firewood", nil
		}
		return "Fire on", nil
	case s.fire.stage.stacking():
		return "", errors.New("Wait until the fire is lit")
	}
	s.fire.extinguish()
	return "Putting the fire out (f to light it again)", nil
}

// update は、1コマ進める。
func (s *session) update(now time.Time) {
	if !s.watching && s.timer.update(now) {
		if s.timer.mode == rest && !s.skipped { // 飛ばした集中は数えない
			s.timer.done++
		}
		s.relight()
		s.announce(now)
	}
	if !s.resultUntil.IsZero() && !now.Before(s.resultUntil) {
		s.closeResult()
	}
	s.usage.update()
	s.cpu.update()
	s.fire.busy = s.cpu.busy()
	s.fire.update(s.usage.level())
	s.sound.update(s.mode(), s.usage.level(), s.fire.stage.levels().power)
}

// announce は、集中と休憩が切り替わったことを知らせる。
func (s *session) announce(now time.Time) {
	skipped := s.skipped
	s.skipped = false
	if skipped { // 自分で切り替えたのだから、知らせなくてよい
		return
	}
	title, body := "Work finished", "Take a break for "+spell(s.timer.restFor)
	if s.timer.mode == focus {
		title, body = "Break finished", "Work for "+spell(s.timer.focusFor)
	}
	if !s.prompt.open { // 入力の途中なら、じゃまをしない
		s.prompt.say(title+". "+body, false, now, 2*messageTime)
	}
	if s.notifying && s.notify != nil {
		s.notify("takibi | "+title, body)
	}
}

// setNotify は、通知を出すかどうかを変える。arg が空なら、いまと逆にする。
func (s *session) setNotify(arg string) (string, error) {
	switch arg {
	case "":
		s.notifying = !s.notifying
	case "on":
		s.notifying = true
	case "off":
		s.notifying = false
	default:
		return "", errors.New("Use notify on or notify off")
	}
	if s.notifying {
		return "Notifications on", nil
	}
	return "Notifications off", nil
}

// hint は、いまのモードで使えるキーの案内を返す。
func (s *session) hint() string {
	if s.watching {
		return keyHint
	}
	return workHint
}

// togglePause は、ポモドーロの一時停止と再開を切り替える。
func (s *session) togglePause(now time.Time) (string, error) {
	if s.watching {
		return "", errors.New("Not available in watch mode (start with pomodoro)")
	}
	if s.timer.paused() {
		s.timer.resume(now)
		return "Resumed", nil
	}
	s.timer.pause(now)
	return "Paused (space to resume)", nil
}

// closeResult は、ポモドーロの結果を消す。
func (s *session) closeResult() {
	s.resultUntil = time.Time{}
	s.screen.forget() // 結果に隠れていた炎や星を、描き直してもらう
}

// watch は、鑑賞モードにする。ポモドーロをやめたのなら、結果を出す。
func (s *session) watch(now time.Time) {
	if !s.watching {
		s.timer.count(now)
		if s.timer.worthShowing() {
			s.resultUntil = now.Add(resultTime)
		}
		s.watching = true
		s.relight()
	}
	s.prompt.say(s.hint(), false, now, 2*messageTime)
}

// startPomodoro は、集中からポモドーロを始める。
func (s *session) startPomodoro(focusFor, restFor time.Duration, now time.Time) {
	s.watching = false
	record := s.timer.record // 始め直しても、記録は引き継ぐ
	s.timer = newPomodoro(now, focusFor, restFor)
	s.timer.record = record
	s.relight()
	s.prompt.say(s.hint(), false, now, 2*messageTime)
}

// setWood は、薪の組み方を変える。
func (s *session) setWood(name string) {
	s.wood = name
	s.fire.setWood(woodStyles[name])
}

// press は、押されたキーに応じて動く。
func (s *session) press(key byte, now time.Time) {
	if key == ctrlC { // raw モードでは、Ctrl+C もただの文字として届く
		s.quit = true
		return
	}
	if !s.resultUntil.IsZero() { // どのキーでも結果を消す。キーの動作は、いつもどおり
		s.closeResult()
	}
	if s.prompt.open {
		s.edit(key, now)
		return
	}
	switch key {
	case ':', '/':
		s.prompt.start()
	case 'p':
		if s.watching {
			s.askTimes()
		} else {
			s.watch(now)
		}
	case ' ':
		s.enter("pause", now)
	case 'w':
		s.setWood(nextWood(s.wood))
	case 's':
		s.enter("sound", now)
	case 'n':
		s.enter("stars", now)
	case 't':
		s.enter("transparent", now)
	case 'f':
		s.enter("fire", now)
	case 'm':
		s.showApps = !s.showApps
	case 'q':
		s.quit = true
	}
}

// edit は、入力欄を開いているときのキーを処理する。
func (s *session) edit(key byte, now time.Time) {
	line, done := s.prompt.press(key)
	switch {
	case done && s.question != nil:
		s.reply(line, now)
	case done:
		s.enter(line, now)
	case !s.prompt.open: // Esc で取り消した
		s.question = nil
		s.prompt.say(s.hint(), false, now, messageTime)
	}
}

// enter は、入力された1行を実行し、結果を表示する。
func (s *session) enter(line string, now time.Time) {
	if strings.TrimSpace(line) == "" {
		return
	}
	message, err := s.run(line, now)
	switch {
	case err == nil && message == "": // 質問や案内が、もう出ている
	case err != nil:
		s.prompt.say(shorten(err.Error(), screenCols), true, now, messageTime)
	case message == helpText:
		s.prompt.say(message, false, now, 3*messageTime) // 読む時間を長めにとる
	default:
		s.prompt.say(shorten(message, screenCols), false, now, messageTime)
	}
}

// run は、コマンドを1つ実行する。
func (s *session) run(line string, now time.Time) (string, error) {
	name, arg, _ := strings.Cut(strings.TrimSpace(line), " ")
	arg = strings.TrimSpace(arg)

	switch strings.ToLower(name) {
	case "work", "focus", "f": // focus は v0.1.0 での名前
		return s.setTime(focus, "Work", s.timer.focusFor, arg, now)
	case "break", "b":
		return s.setTime(rest, "Break", s.timer.restFor, arg, now)
	case "watch", "w":
		s.watch(now)
		return "", nil
	case "pomodoro", "p":
		s.askTimes()
		return "", nil
	case "skip", "s":
		if s.watching {
			return "", errors.New("Not available in watch mode (start with pomodoro)")
		}
		s.timer.skip(now)
		s.skipped = true
		return "Skipped", nil
	case "pause":
		return s.togglePause(now)
	case "stop":
		if s.watching {
			return "", errors.New("Pomodoro is not running")
		}
		s.watch(now)
		return "", nil
	case "firewood", "wood":
		next := nextWood(s.wood) // 名前がなければ、もう一方に入れ替える
		if arg != "" {
			var err error
			if next, err = findWood(arg); err != nil {
				return "", err
			}
		}
		s.setWood(next)
		return "Firewood: " + next, nil
	case "sound":
		return s.setSound(arg)
	case "volume", "v":
		return s.setVolume(arg)
	case "stars", "star", "sky":
		return s.setStars(arg)
	case "fire":
		return s.setFire(arg)
	case "notify":
		return s.setNotify(arg)
	case "transparent", "clear", "t": // clear は、キーの案内での呼び方
		return s.setTransparent(arg)
	case "apps", "memory", "m": // memory は、メモリの内訳だけだったころの名前
		switch arg {
		case "on":
			s.showApps = true
		case "off":
			s.showApps = false
		case "":
			s.showApps = !s.showApps
		default:
			return "", errors.New("Use apps on or apps off")
		}
		if s.showApps {
			return "App breakdown on", nil
		}
		return "App breakdown off", nil
	case "help", "h", "?":
		return helpText, nil
	case "quit", "q", "exit":
		s.quit = true
		return "", nil
	}
	return "", fmt.Errorf("Unknown command %s (type help for the list)", name)
}

// setTime は、集中か休憩の長さを変える。いまそのモードなら、新しい長さで数え直す。
// 長さが書かれていなければ、質問して聞く。
func (s *session) setTime(m mode, label string, current time.Duration, arg string, now time.Time) (string, error) {
	if arg == "" {
		s.ask(timeQuestion(label, current, func(d time.Duration, now time.Time) {
			message, _ := s.setTime(m, label, current, d.String(), now)
			s.prompt.say(message, false, now, messageTime)
		}))
		return "", nil
	}
	d, err := parseTime(arg)
	if err != nil {
		return "", err
	}
	if s.timer.setLength(m, d, now) && !s.watching {
		return fmt.Sprintf("%s set to %s, timer restarted", label, spell(d)), nil
	}
	return fmt.Sprintf("Next %s will be %s", strings.ToLower(label), spell(d)), nil
}

// loadSound は、まだ音を流していなければ、流し始める。
func (s *session) loadSound(level float64) error {
	if s.sound != nil {
		return nil
	}
	opened, err := openSound(s.soundPath, level)
	if err != nil {
		return fmt.Errorf("Cannot play sound: %w", err)
	}
	if opened == nil {
		return errors.New("No sound file (put one at ~/.config/takibi/fire.mp3)")
	}
	s.sound = opened
	return nil
}

// setVolume は、音量を変える。オフにしていても、音量を指定したらオンに戻す。
func (s *session) setVolume(arg string) (string, error) {
	v, err := strconv.Atoi(arg)
	if err != nil || v < 0 || v > 100 {
		return "", errors.New("Use a volume from 0 to 100")
	}
	level := float64(v) / 100
	if v > 0 {
		if err := s.loadSound(level); err != nil {
			return "", err
		}
	}
	if s.sound != nil {
		s.sound.master, s.sound.muted = level, false
	}
	return fmt.Sprintf("Volume set to %d", v), nil
}

// setSound は、音をオンかオフにする。arg が空なら、いまと逆にする。
func (s *session) setSound(arg string) (string, error) {
	on := !s.sound.on()
	switch arg {
	case "":
	case "on":
		on = true
	case "off":
		on = false
	default:
		return "", errors.New("Use sound on or sound off")
	}

	if !on {
		if s.sound != nil {
			s.sound.muted = true
		}
		return "Sound off", nil
	}
	if err := s.loadSound(1); err != nil {
		return "", err
	}
	s.sound.muted = false
	if s.sound.master == 0 { // 音量が 0 のままだと、オンにしても聞こえない
		s.sound.master = 1
	}
	return "Sound on", nil
}

// setTransparent は、背景の透過を切り替える。arg が空なら、いまと逆にする。
func (s *session) setTransparent(arg string) (string, error) {
	switch arg {
	case "":
		s.transparent = !s.transparent
	case "on":
		s.transparent = true
	case "off":
		s.transparent = false
	default:
		return "", errors.New("Use transparent on or transparent off")
	}
	s.cleared = true // 前の背景が残らないようにする
	if s.transparent {
		return "Background transparent", nil
	}
	return "Background black", nil
}

// render は、画面全体を1フレーム分の文字列にする。
// 前後の「?2026」は、対応するターミナルで、描き終わるまで表示を待ってもらう合図。
func (s *session) render(now time.Time) string {
	return "\x1b[?2026h" + s.frame(now) + "\x1b[?2026l"
}

func (s *session) frame(now time.Time) string {
	lay := s.fire.lay
	out, bg := "", background(s.transparent)
	if s.cleared {
		out = bg + "\x1b[2J"
		s.cleared = false
		s.screen.forget()
	}
	if s.cols < minCols || s.rows < minRows {
		message := fmt.Sprintf("Enlarge to %d×%d or more", minCols, minRows)
		return out + bg + "\x1b[1;1H\x1b[38;2;255;200;130m" + shorten(message, max(s.cols, 1))
	}
	canvas := s.fire.paint(s.usage.redness(), s.transparent)
	out += s.screen.render(canvas, s.fire.marks(), lay.row, lay.col)
	if !s.watching {
		out += lay.renderTimer(s.timer, now, bg)
	}
	if !s.resultUntil.IsZero() {
		out += lay.renderResult(s.timer.record, bg)
	}

	// 入力欄や結果があるときは、一番下の行をゆずる
	if text, color, ok := s.prompt.line(now); ok {
		if s.prompt.open {
			text = tail(text, lay.cols) // 打っているところが見えるようにする
		}
		if s.mode() != rest { // 使用率は、1行にまとめて上に残す
			out += lay.renderBrief(&s.cpu, s.usage, bg)
		}
		return out + lay.bottomLine(text, color, bg)
	}
	if s.mode() != rest { // 休憩中は、一番下の行に残り時間が出ている
		apps := s.apps
		if !s.showApps {
			apps = breakdown{}
		}
		out += lay.renderStatus(&s.cpu, s.usage, apps, bg)
	}
	return out
}
