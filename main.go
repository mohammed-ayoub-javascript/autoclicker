package main

import (
	"syscall"
	"time"
)

var (
	user32          = syscall.NewLazyDLL("user32.dll")
	procMouseButton = user32.NewProc("mouse_event")
)

const (
	MOUSEEVENTF_LEFTDOWN = 0x0002
	MOUSEEVENTF_LEFTUP   = 0x0004
)

func click() {
	procMouseButton.Call(MOUSEEVENTF_LEFTDOWN, 0, 0, 0, 0)
	procMouseButton.Call(MOUSEEVENTF_LEFTUP, 0, 0, 0, 0)
}

func main() {
	for {
		click()
		time.Sleep(10 * time.Millisecond)
	}
}
