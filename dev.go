//go:build dev

package main

import (
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"strings"
)

// serveDev เปิดหน้าจอผ่าน http ธรรมดา ใช้ทดสอบเท่านั้น ไม่อยู่ในไฟล์ที่แจก
func serveDev(a *App, ui fs.FS) bool {
	addr := os.Getenv("ADMOVIO_DEV")
	if addr == "" {
		return false
	}
	files := http.FileServerFS(ui)
	fmt.Fprintln(os.Stderr, http.ListenAndServe(addr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			a.ServeHTTP(w, r)
			return
		}
		files.ServeHTTP(w, r)
	})))
	return true
}
