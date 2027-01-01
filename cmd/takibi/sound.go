package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/ebitengine/oto/v3"
	"github.com/hajimehoshi/go-mp3"
)

const (
	frameBytes  = 4               // 1サンプルのバイト数（16ビット × 左右2つ）
	crossfade   = 4 * time.Second // 終わりと始まりを重ねる長さ
	focusVolume = 0.6             // 集中中の音量。休憩中を 1 とした割合
)

// sound は、流れ続ける焚き火の音。
type sound struct {
	player *oto.Player
	master float64 // 利用者が決めた音量（0〜1）
	muted  bool    // オフなら true。master は覚えたままにする
	volume float64 // いまの音量。急に変わらないよう、少しずつ目標へ近づける
}

// defaultSoundPath は、音源の置き場所（~/.config/takibi/fire.mp3）を返す。
func defaultSoundPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "takibi", "fire.mp3")
}

// openSound は、音を流し始める。path が空なら決まった置き場所を探し、なければ無音にする。
// 無音のときは nil を返す。nil のまま update を呼んでもよい。
func openSound(path string, master float64) (*sound, error) {
	if master <= 0 {
		return nil, nil
	}
	optional := path == ""
	if optional {
		path = defaultSoundPath()
	}
	data, err := os.ReadFile(path)
	if optional && errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	// 重ねて鳴らすので、同じ音源を2つ開く
	first, err := mp3.NewDecoder(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	second, err := mp3.NewDecoder(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	rate := first.SampleRate()
	fade := int64(crossfade.Seconds()*float64(rate)) * frameBytes

	device, ready, err := oto.NewContext(&oto.NewContextOptions{
		SampleRate:   rate,
		ChannelCount: 2,
		Format:       oto.FormatSignedInt16LE,
		BufferSize:   100 * time.Millisecond,
	})
	if err != nil {
		return nil, err
	}
	<-ready // 音を出す準備ができるまで待つ

	s := &sound{player: device.NewPlayer(newLoop(first, second, first.Length(), fade)), master: master}
	s.player.SetVolume(0) // 無音から始めて、だんだん大きくする
	s.player.Play()
	return s, nil
}

// update は、音量を1コマぶん目標へ近づける。level は炎の大きさ、power は火の強さ（どちらも 0〜1）。
// 火が消えると、音も消える。
func (s *sound) update(m mode, level, power float64) {
	if s == nil {
		return
	}
	s.volume += (s.target(m, level)*power - s.volume) * 0.04
	s.player.SetVolume(s.volume)
}

// target は、目標の音量を返す。
func (s *sound) target(m mode, level float64) float64 {
	if s.muted {
		return 0
	}
	v := s.master * (0.6 + 0.4*level) // 炎が大きいほど大きな音
	if m == focus {
		v *= focusVolume
	}
	return v
}

// on は、音が鳴る状態なら true を返す。
func (s *sound) on() bool {
	return s != nil && !s.muted && s.master > 0
}

// loop は、音源を継ぎ目なく繰り返す io.Reader。
//
// 終わりの fade バイトに、次の回の始まりを重ねる。
type loop struct {
	now, next io.ReadSeeker
	pos       int64 // now の読んだ位置（バイト）
	length    int64 // 音源の長さ（バイト）
	fade      int64 // 重ねる長さ（バイト）
	buf       []byte
}

func newLoop(now, next io.ReadSeeker, length, fade int64) *loop {
	length -= length % frameBytes
	// 短い音源では、重ねる長さも短くする
	fade = min(fade, length/4)
	fade -= fade % frameBytes
	return &loop{now: now, next: next, length: length, fade: fade}
}

// Read は、p に音を詰める。oto が、音が足りなくなるたびに呼ぶ。
func (l *loop) Read(p []byte) (int, error) {
	n := int64(len(p) - len(p)%frameBytes)
	if n == 0 || l.length == 0 {
		return 0, nil
	}

	// 重なる前：そのまま流す
	if start := l.length - l.fade; l.pos < start {
		n = min(n, start-l.pos)
		if err := fill(l.now, p[:n]); err != nil {
			return 0, err
		}
		l.pos += n
		return int(n), nil
	}

	// 重なるところ：終わりを小さくしながら、始まりを大きくする
	n = min(n, l.length-l.pos)
	if int64(len(l.buf)) < n {
		l.buf = make([]byte, n)
	}
	if err := fill(l.now, p[:n]); err != nil {
		return 0, err
	}
	if err := fill(l.next, l.buf[:n]); err != nil {
		return 0, err
	}
	for i := int64(0); i < n; i += 2 {
		done := float64(l.pos+i-(l.length-l.fade)) / float64(l.fade)
		// sin と cos で混ぜると、途中で音が小さくならない
		fadeIn, fadeOut := math.Sincos(done * math.Pi / 2)
		a := float64(int16(binary.LittleEndian.Uint16(p[i:])))
		b := float64(int16(binary.LittleEndian.Uint16(l.buf[i:])))
		v := min(max(a*fadeOut+b*fadeIn, math.MinInt16), math.MaxInt16)
		binary.LittleEndian.PutUint16(p[i:], uint16(int16(v)))
	}
	l.pos += n

	if l.pos >= l.length {
		// 次の回へ。始まりの fade バイトは、もう流し終えている
		if _, err := l.now.Seek(0, io.SeekStart); err != nil {
			return 0, err
		}
		l.now, l.next = l.next, l.now
		l.pos = l.fade
	}
	return int(n), nil
}

// fill は、p がいっぱいになるまで読む。音源が先に終わったら、残りは無音にする。
func fill(r io.Reader, p []byte) error {
	n, err := io.ReadFull(r, p)
	if err == io.EOF || err == io.ErrUnexpectedEOF {
		clear(p[n:])
		return nil
	}
	return err
}
