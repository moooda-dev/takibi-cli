package main

import (
	"bytes"
	"encoding/binary"
	"io"
	"path/filepath"
	"testing"
)

// tone は、同じ値が続く音を作る。
func tone(samples int, value func(i int) int16) []byte {
	data := make([]byte, samples*frameBytes)
	for i := 0; i < samples*2; i++ {
		binary.LittleEndian.PutUint16(data[i*2:], uint16(value(i/2)))
	}
	return data
}

func readLoop(t *testing.T, data []byte, fade, samples int) []int16 {
	t.Helper()
	l := newLoop(bytes.NewReader(data), bytes.NewReader(data), int64(len(data)), int64(fade*frameBytes))
	out := make([]byte, samples*frameBytes)
	// 中途半端な大きさで読んでも、つながること
	if _, err := io.CopyBuffer(struct{ io.Writer }{&sliceWriter{out, 0}},
		struct{ io.Reader }{io.LimitReader(l, int64(len(out)))}, make([]byte, 52)); err != nil {
		t.Fatal(err)
	}
	left := make([]int16, samples)
	for i := range left {
		left[i] = int16(binary.LittleEndian.Uint16(out[i*frameBytes:]))
	}
	return left
}

type sliceWriter struct {
	buf []byte
	n   int
}

func (w *sliceWriter) Write(p []byte) (int, error) {
	n := copy(w.buf[w.n:], p)
	w.n += n
	return n, nil
}

// 何周しても音が途切れず、重なるところで小さくならないこと。
func TestLoopHasNoGap(t *testing.T) {
	data := tone(1000, func(int) int16 { return 1000 })
	for i, v := range readLoop(t, data, 100, 5000) {
		if v < 990 || v > 1500 {
			t.Fatalf("%d サンプル目の音量がおかしい: %d", i, v)
		}
	}
}

// 重なりが終わったら、音源の始まりの続きから流れること。
func TestLoopContinuesAfterFade(t *testing.T) {
	data := tone(1000, func(i int) int16 { return int16(i) })
	got := readLoop(t, data, 100, 2500)
	for _, c := range []struct{ at, want int }{{0, 0}, {899, 899}, {1000, 100}, {1799, 899}, {1900, 100}} {
		if int(got[c.at]) != c.want {
			t.Errorf("%d サンプル目: got %d, want %d", c.at, got[c.at], c.want)
		}
	}
}

func TestOpenSoundWithoutFile(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	s, err := openSound("", 1)
	if s != nil || err != nil {
		t.Errorf("音源がなければ無音で動くはず: %v %v", s, err)
	}
	s.update(focus, 1, 1) // 無音でも落ちないこと

	if _, err := openSound(filepath.Join(t.TempDir(), "none.mp3"), 1); err == nil {
		t.Error("指定したファイルがないのにエラーにならない")
	}
}
