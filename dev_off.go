//go:build !dev

package main

import "io/fs"

func serveDev(*App, fs.FS) bool { return false }
