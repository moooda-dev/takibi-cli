//go:build !windows

package main

import "os/exec"

// eofStopsKeys は、入力の終わり（EOF）が届いたら、キーを待つのをやめるか。
const eofStopsKeys = true

// prepareScreen は、画面を使う準備をする。Windows 以外では、何もしなくてよい。
func prepareScreen() (restore func(), err error) { return func() {}, nil }

// hideWindow は、Windows だけで必要な処理。
func hideWindow(*exec.Cmd) {}
