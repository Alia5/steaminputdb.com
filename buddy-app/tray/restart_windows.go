package tray

import (
	"sync"
	_ "unsafe"
)

//go:linkname quitOnce fyne.io/systray.quitOnce
var quitOnce sync.Once

func resetQuit() {
	quitOnce = sync.Once{}
}
