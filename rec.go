package main

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"
)

type recorder struct {
	mu   sync.Mutex
	cmd  *exec.Cmd
	in   io.WriteCloser
	done chan struct{}
}

func (r *recorder) start(file string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.kill()
	c := recCmd(file)
	if c == nil {
		return errors.New("no-rec")
	}
	os.Remove(file)
	in, err := c.StdinPipe()
	if err == nil {
		err = c.Start()
	}
	if err != nil {
		return errors.New("เปิดไมโครโฟนไม่ได้")
	}
	r.cmd, r.in, r.done = c, in, make(chan struct{})
	go func(d chan struct{}) { c.Wait(); close(d) }(r.done)
	select {
	case <-r.done:
		r.cmd = nil
		return errors.New("ไม่พบไมโครโฟน หรือโปรแกรมอื่นใช้อยู่")
	case <-time.After(400 * time.Millisecond):
	}
	return nil
}

// stop สั่ง q ให้ ffmpeg ปิดไฟล์ให้เรียบร้อย
func (r *recorder) stop(file string) ([]byte, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cmd == nil {
		return nil, errors.New("ไม่ได้อัดเสียงอยู่")
	}
	io.WriteString(r.in, "q\n")
	select {
	case <-r.done:
	case <-time.After(3 * time.Second):
		r.kill()
	}
	r.cmd = nil
	defer os.Remove(file)
	b, err := os.ReadFile(file)
	if err != nil || len(b) < 2000 {
		return nil, errors.New("ไม่ได้ยินเสียงจากไมโครโฟน")
	}
	return b, nil
}

func (r *recorder) kill() {
	if r.cmd != nil {
		r.cmd.Process.Kill()
		<-r.done
		r.cmd = nil
	}
}
