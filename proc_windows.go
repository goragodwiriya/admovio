package main

import (
	"errors"
	"os/exec"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// ไม่ให้หน้าต่างดำของ ffmpeg เด้งขึ้นมา
func quiet(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
func reveal(p string) { exec.Command("explorer", "/select,", p).Start() }

// protect เข้ารหัสด้วยบัญชี Windows ของผู้ใช้ คัดลอกไฟล์ไปเครื่องอื่นแล้วเปิดไม่ได้
func protect(b []byte) ([]byte, error)   { return dpapi(b, true) }
func unprotect(b []byte) ([]byte, error) { return dpapi(b, false) }

func dpapi(b []byte, seal bool) ([]byte, error) {
	if len(b) == 0 {
		return nil, errors.New("ว่าง")
	}
	in := windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}
	var out windows.DataBlob
	var err error
	if seal {
		err = windows.CryptProtectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	} else {
		err = windows.CryptUnprotectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	}
	if err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return append([]byte(nil), unsafe.Slice(out.Data, out.Size)...), nil
}

// บน Windows หน้าจออัดเสียงผ่าน WebView2 เอง
func recCmd(string) *exec.Cmd { return nil }
