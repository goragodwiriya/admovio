package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

// ผู้ช่วย AI เช่น Kit เปิด admovio mcp โดยส่งตัวแปรสภาพแวดล้อมมาเท่าที่จำเป็น มักไม่มี DISPLAY
// ตัววาดเป็นหน้าต่างที่ซ่อนไว้ จึงเปิดไม่ได้ถ้าไม่รู้ว่าจอของผู้ใช้อยู่ไหน

var screenVars = []string{"DISPLAY", "WAYLAND_DISPLAY", "XAUTHORITY"}

func getVar(env []string, k string) string {
	for _, v := range slices.Backward(env) {
		if n, s, ok := strings.Cut(v, "="); ok && n == k {
			return s
		}
	}
	return ""
}

func hasScreen(env []string) bool {
	return getVar(env, "DISPLAY") != "" || getVar(env, "WAYLAND_DISPLAY") != ""
}

// screenEnv เติมตัวแปรของจอที่ผู้ใช้กำลังใช้อยู่ ถ้ามีอยู่แล้วคืนค่าเดิม
func screenEnv(env []string, session func([]string) []string, x11 string) []string {
	if hasScreen(env) {
		return env
	}
	env = slices.Clone(env)
	run := getVar(env, "XDG_RUNTIME_DIR")
	if run == "" {
		run = fmt.Sprintf("/run/user/%d", os.Getuid())
		env = append(env, "XDG_RUNTIME_DIR="+run)
	}
	// เดสก์ท็อปบอกค่าเหล่านี้ให้ systemd ของผู้ใช้ไว้ตอนเข้าระบบ
	s := session(env)
	for _, k := range screenVars {
		if v := getVar(s, k); v != "" && getVar(env, k) == "" {
			env = append(env, k+"="+v)
		}
	}
	if hasScreen(env) {
		return env
	}
	// ไม่มี systemd ดูจากซ็อกเก็ตที่เปิดอยู่ เอาเฉพาะที่เป็นของผู้ใช้คนนี้หรือของระบบ
	if l, _ := filepath.Glob(filepath.Join(run, "wayland-*")); len(l) > 0 {
		for _, f := range l {
			if !strings.HasSuffix(f, ".lock") {
				return append(env, "WAYLAND_DISPLAY="+filepath.Base(f))
			}
		}
	}
	if l, _ := filepath.Glob(filepath.Join(x11, "X*")); len(l) > 0 {
		env = append(env, "DISPLAY=:"+strings.TrimPrefix(filepath.Base(l[0]), "X"))
	}
	return env
}

func userSession(env []string) []string {
	ctx, done := context.WithTimeout(context.Background(), 3*time.Second)
	defer done()
	c := exec.CommandContext(ctx, "systemctl", "--user", "show-environment")
	c.Env = env
	b, err := c.Output()
	if err != nil {
		return nil
	}
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}

// hidden เตรียมคำสั่งเปิดโปรแกรมแบบซ่อนหน้าต่าง virtual คือใช้จอจำลองของ xvfb คืน nil ถ้าทำแบบนั้นไม่ได้
func hidden(virtual bool, exe string, args ...string) *exec.Cmd {
	if runtime.GOOS != "linux" {
		if virtual {
			return nil
		}
		return exec.Command(exe, args...)
	}
	if virtual {
		x, err := exec.LookPath("xvfb-run")
		if err != nil {
			return nil
		}
		return exec.Command(x, append([]string{"-a", exe}, args...)...)
	}
	c := exec.Command(exe, args...)
	c.Env = screenEnv(os.Environ(), userSession, "/tmp/.X11-unix")
	return c
}

var errNoScreen = errors.New("Admovio draws in a hidden window and found no screen to use. Ask the user to log in to the desktop, or install xvfb (sudo apt install xvfb) on a computer without one")

// runError บอกสาเหตุที่แก้ได้ แทนการส่งข้อความ panic ของไลบรารีหน้าต่างกลับไป
func runError(stderr []byte) error {
	if bytes.Contains(stderr, []byte("init GTK")) || bytes.Contains(stderr, []byte("annot open display")) {
		return errNoScreen
	}
	return errors.New("Admovio could not run: " + tail(stderr))
}
