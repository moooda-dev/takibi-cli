package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	keyHint  = ": コマンド入力   w 薪の切り替え   m 内訳の表示   q 終了"
	helpText = "focus 50 / break 10 / skip / firewood / volume 50 / memory off / quit"
)

// session は、動いているあいだに変わるものの全部。
type session struct {
	timer  *pomodoro
	fire   *scene
	usage  *memory
	sound  *sound
	prompt prompt

	wood      string // 薪の組み方の名前
	soundPath string // -sound で指定された音源
	apps      []app  // メモリを多く使っているアプリ
	showApps  bool
	quit      bool
}

// relight は、いまのモードの大きさで火をつけ直す。
func (s *session) relight() {
	s.fire = newScene(layoutOf(s.timer.mode), woodStyles[s.wood])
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
	if s.prompt.open {
		if line, done := s.prompt.press(key); done {
			s.enter(line, now)
		}
		return
	}
	switch key {
	case ':', '/':
		s.prompt.start()
	case 'w':
		s.setWood(nextWood(s.wood))
	case 'm':
		s.showApps = !s.showApps
	case 'q':
		s.quit = true
	}
}

// enter は、入力された1行を実行し、結果を表示する。
func (s *session) enter(line string, now time.Time) {
	if strings.TrimSpace(line) == "" {
		return
	}
	message, err := s.run(line, now)
	switch {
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
	case "focus", "f":
		return s.setTime(focus, "集中", arg, now)
	case "break", "b":
		return s.setTime(rest, "休憩", arg, now)
	case "skip", "s":
		s.timer.endsAt = now
		return "次へ進みました", nil
	case "firewood", "wood":
		next := nextWood(s.wood) // 名前がなければ、もう一方に入れ替える
		if arg != "" {
			var err error
			if next, err = findWood(arg); err != nil {
				return "", err
			}
		}
		s.setWood(next)
		return "薪を" + woodLabels[next] + "にしました", nil
	case "volume", "v":
		return s.setVolume(arg)
	case "memory", "m":
		switch arg {
		case "on":
			s.showApps = true
		case "off":
			s.showApps = false
		case "":
			s.showApps = !s.showApps
		default:
			return "", errors.New("memory on か memory off と入力してください")
		}
		if s.showApps {
			return "メモリの内訳を表示します", nil
		}
		return "メモリの内訳を隠します", nil
	case "help", "h", "?":
		return helpText, nil
	case "quit", "q", "exit":
		s.quit = true
		return "", nil
	}
	return "", fmt.Errorf("%s というコマンドはありません（help で一覧）", name)
}

// setTime は、集中か休憩の長さを変える。いまそのモードなら、新しい長さで数え直す。
func (s *session) setTime(m mode, label, arg string, now time.Time) (string, error) {
	d, err := parseTime(arg)
	if err != nil {
		return "", err
	}
	if s.timer.setLength(m, d, now) {
		return fmt.Sprintf("%sを %s にして、数え直します", label, s.timer.clock(now)), nil
	}
	return fmt.Sprintf("次の%sから変わります", label), nil
}

// setVolume は、音量を変える。まだ音を流していなければ、ここで流し始める。
func (s *session) setVolume(arg string) (string, error) {
	v, err := strconv.Atoi(arg)
	if err != nil || v < 0 || v > 100 {
		return "", errors.New("音量は 0 から 100 で指定してください")
	}
	level := float64(v) / 100
	if s.sound == nil && v > 0 {
		if s.sound, err = openSound(s.soundPath, level); err != nil {
			return "", fmt.Errorf("音を流せません: %w", err)
		}
		if s.sound == nil {
			return "", errors.New("音源がありません（~/.config/takibi/fire.mp3 に置いてください）")
		}
	}
	if s.sound != nil {
		s.sound.master = level
	}
	return fmt.Sprintf("音量を %d にしました", v), nil
}

// render は、画面全体を1フレーム分の文字列にする。
func (s *session) render(now time.Time) string {
	lay := s.fire.lay
	out := render(s.fire.paint(s.usage.redness()), lay.row, lay.col) + renderTimer(s.timer, now)

	// 入力欄や結果があるときは、一番下の行をゆずる
	if text, color, ok := s.prompt.line(now); ok {
		return out + bottomLine(text, color)
	}
	if s.timer.mode == focus {
		apps := s.apps
		if !s.showApps {
			apps = nil
		}
		out += renderStatus(s.usage, apps)
	}
	return out
}
