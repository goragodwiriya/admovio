//go:build !windows

package main

import (
	"os/exec"
	"path/filepath"
)

func quiet(*exec.Cmd) {}
func reveal(p string) { exec.Command("xdg-open", filepath.Dir(p)).Start() }

// บน Linux ไฟล์ตั้งค่าอ่านได้เฉพาะบัญชีของผู้ใช้ (0600)
func protect(b []byte) ([]byte, error)   { return b, nil }
func unprotect(b []byte) ([]byte, error) { return b, nil }

// WebKitGTK ใช้ไมโครโฟนไม่ได้ จึงอัดผ่าน ffmpeg จาก PulseAudio หรือ PipeWire
func recCmd(out string) *exec.Cmd {
	return exec.Command("ffmpeg", "-v", "error", "-y", "-f", "pulse", "-i", "default", "-t", "60", "-ac", "1", "-ar", "48000", "-f", "wav", out)
}
