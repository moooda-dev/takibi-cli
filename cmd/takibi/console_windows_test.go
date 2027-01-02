package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// selfCPU は、自分が使った CPU 時間を返す。
func selfCPU(t *testing.T) time.Duration {
	var created, exited, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(windows.CurrentProcess(), &created, &exited, &kernel, &user); err != nil {
		t.Fatal(err)
	}
	ticks := func(f windows.Filetime) int64 { return int64(f.HighDateTime)<<32 | int64(f.LowDateTime) }
	return time.Duration((ticks(kernel) + ticks(user)) * 100) // 100ナノ秒単位で届く
}

// 通知のスクリプトが、エラーなく動くこと。
func TestToast(t *testing.T) {
	command := notifyCommands("windows", "", "")[0]
	c := exec.Command(command[0], command[1:]...)
	c.Env = append(os.Environ(), `TAKIBI_TITLE=takibi | "Work" & <finished>`, "TAKIBI_BODY=Take a break for 5 min")
	hideWindow(c)
	if out, err := c.CombinedOutput(); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
}

// 本物のターミナルと同じ仕組み（疑似コンソール）の中で、起動・消火・終了ができること。
// TAKIBI_RECORD にファイル名を入れると、画面への出力をそこに残す。
func TestRunInConsole(t *testing.T) {
	exe := filepath.Join(t.TempDir(), "takibi.exe")
	if out, err := exec.Command("go", "build", "-o", exe, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	c := openConsole(t, exe+" -volume 0 -notify=false", 100, 30)

	c.waitFor("Memory")
	c.waitFor("\x1b[38;2;") // 24ビットカラーが通っている
	time.Sleep(4 * time.Second)
	c.press("\x1a") // Ctrl+Z のあとも、キーが効くこと
	time.Sleep(200 * time.Millisecond)
	c.press("f")
	c.waitFor("Putting the fire out")
	time.Sleep(3 * time.Second)
	c.press("q")

	if event, _ := windows.WaitForSingleObject(c.process, 10_000); event != windows.WAIT_OBJECT_0 {
		windows.TerminateProcess(c.process, 1)
		t.Fatal("q を押しても終わらない")
	}
	var code uint32
	if err := windows.GetExitCodeProcess(c.process, &code); err != nil || code != 0 {
		t.Errorf("終了コード %d %v", code, err)
	}
	if path := os.Getenv("TAKIBI_RECORD"); path != "" {
		if err := os.WriteFile(path, []byte(c.text()), 0o644); err != nil {
			t.Error(err)
		}
	}
}

// console は、疑似コンソールの中で動いているプログラム。
type console struct {
	t       *testing.T
	process windows.Handle
	in      *os.File

	mu  sync.Mutex
	out bytes.Buffer
}

func openConsole(t *testing.T, command string, cols, rows int16) *console {
	t.Helper()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	// 入力用と出力用の管を作り、片方の端を疑似コンソールにつなぐ
	var inRead, inWrite, outRead, outWrite, pty windows.Handle
	check(windows.CreatePipe(&inRead, &inWrite, nil, 0))
	check(windows.CreatePipe(&outRead, &outWrite, nil, 0))
	check(windows.CreatePseudoConsole(windows.Coord{X: cols, Y: rows}, inRead, outWrite, 0, &pty))
	windows.CloseHandle(inRead)
	windows.CloseHandle(outWrite)

	attributes, err := windows.NewProcThreadAttributeList(1)
	check(err)
	defer attributes.Delete()
	// この項目だけは、場所ではなく、疑似コンソールの番号そのものを渡す決まり
	check(attributes.Update(windows.PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE,
		*(*unsafe.Pointer)(unsafe.Pointer(&pty)), unsafe.Sizeof(pty)))

	start := windows.StartupInfoEx{ProcThreadAttributeList: attributes.List()}
	start.Cb = uint32(unsafe.Sizeof(start))
	start.Flags = windows.STARTF_USESTDHANDLES // テストの出力先を引き継がせない
	line, err := windows.UTF16PtrFromString(command)
	check(err)
	var info windows.ProcessInformation
	check(windows.CreateProcess(nil, line, nil, nil, false,
		windows.EXTENDED_STARTUPINFO_PRESENT, nil, nil, &start.StartupInfo, &info))
	windows.CloseHandle(info.Thread)

	c := &console{t: t, process: info.Process, in: os.NewFile(uintptr(inWrite), "in")}
	out := os.NewFile(uintptr(outRead), "out")
	go func() { // 読み続けないと、向こうの出力が詰まって止まる
		buf := make([]byte, 1<<16)
		for {
			n, err := out.Read(buf)
			c.mu.Lock()
			c.out.Write(buf[:n])
			c.mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	t.Cleanup(func() {
		windows.TerminateProcess(c.process, 1)
		windows.ClosePseudoConsole(pty)
		c.in.Close()
		windows.CloseHandle(c.process)
	})
	return c
}

func (c *console) text() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.out.String()
}

func (c *console) press(keys string) {
	c.t.Helper()
	if _, err := c.in.WriteString(keys); err != nil {
		c.t.Fatal(err)
	}
}

// waitFor は、text が画面に出るまで待つ。
func (c *console) waitFor(text string) {
	c.t.Helper()
	for range 150 {
		if bytes.Contains([]byte(c.text()), []byte(text)) {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	out := c.text()
	c.t.Fatalf("%q が出ない。最後の出力: %q", text, out[max(0, len(out)-500):])
}
