// Admovio: โปรแกรมทำวิดีโอโปรโมตแอป สำหรับ Windows และ Linux
package main

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

var version = "0.16.0"

//go:embed all:ui
var embedded embed.FS

//go:embed ui/icon.png
var iconPNG []byte

func main() {
	app, err := newApp()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	args := os.Args[1:]
	if len(args) > 0 {
		switch args[0] {
		case "--version", "-v":
			fmt.Println("admovio", version)
			return
		case "mcp":
			if err := serveMCP(app, os.Stdin, os.Stdout); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		case "--job":
			if len(args) < 2 {
				os.Exit(2)
			}
			if err := app.readJob(args[1]); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(2)
			}
		case "--export":
			// admovio --export งาน.admovio ออก.mp4 [h|v|p|s] : เปิด เรนเดอร์ แล้วปิดเอง
			if len(args) < 3 {
				fmt.Fprintln(os.Stderr, tr("ใช้: admovio --export งาน.admovio ออก.mp4 [h|v|p|s]"))
				os.Exit(2)
			}
			app.job = &job{In: args[1], Out: args[2]}
			if len(args) > 3 {
				app.job.Dir = args[3]
			}
		default:
			if p, err := filepath.Abs(args[0]); err == nil {
				app.initial = p
			}
		}
	}
	ui, err := fs.Sub(embedded, "ui")
	if err != nil {
		panic(err)
	}
	if serveDev(app, ui) {
		return
	}
	var single *options.SingleInstanceLock
	if app.job == nil {
		single = &options.SingleInstanceLock{UniqueId: "com.goragod.admovio", OnSecondInstanceLaunch: app.second}
	}
	err = wails.Run(&options.App{
		SingleInstanceLock: single,
		Title:              "Admovio", StartHidden: app.job != nil, Width: 1360, Height: 860, MinWidth: 760, MinHeight: 560,
		AssetServer:      &assetserver.Options{Assets: ui, Handler: app},
		BackgroundColour: &options.RGBA{R: 255, G: 255, B: 255, A: 255},
		OnStartup:        func(ctx context.Context) { app.ctx = ctx },
		OnBeforeClose:    app.keepOpen,
		OnShutdown: func(context.Context) {
			app.enc.cancel()
			app.kb.close()
			app.rec.mu.Lock()
			app.rec.kill()
			app.rec.mu.Unlock()
		},
		Linux:   &linux.Options{Icon: iconPNG, ProgramName: "admovio"},
		Windows: &windows.Options{WebviewUserDataPath: app.dir("webview")},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(app.exit)
}
