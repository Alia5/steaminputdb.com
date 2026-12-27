package tray

import (
	"sync"
	_ "unsafe"
)

//go:linkname quitOnce fyne.io/systray.quitOnce
var quitOnce sync.Once

//go:linkname quitChan fyne.io/systray.quitChan
var quitChan chan struct{}

func resetQuit() {
	quitOnce = sync.Once{}
	quitChan = make(chan struct{})
}
