package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	procSendInput        = user32.NewProc("SendInput")
	procSetCursorPos     = user32.NewProc("SetCursorPos")
	procGetCursorPos     = user32.NewProc("GetCursorPos")
	procSetDpiAwareness  = user32.NewProc("SetProcessDpiAwarenessContext")
	procSetThreadExecSta = kernel32.NewProc("SetThreadExecutionState")
)

const (
	inputMouse         = 0
	mouseeventLeftDown = 0x0002
	mouseeventLeftUp   = 0x0004

	esContinuous      = 0x80000000
	esSystemRequired  = 0x00000001
	esDisplayRequired = 0x00000002
)

type mouseInput struct {
	dx, dy    int32
	mouseData uint32
	flags     uint32
	time      uint32
	extraInfo uintptr
}

// input は Win32 の INPUT 構造体 (共用体の最大メンバーが MOUSEINPUT)。
type input struct {
	kind uint32
	mi   mouseInput
}

// enableDPIAwareness は拡大表示の環境でも座標を物理ピクセルで扱えるようにする。
func enableDPIAwareness() {
	if procSetDpiAwareness.Find() == nil {
		const perMonitorAwareV2 = ^uintptr(3) // -4
		procSetDpiAwareness.Call(perMonitorAwareV2)
	}
}

// keepAwake は待機中のスリープと画面消灯を防ぐ。
// 設定は呼び出しスレッドに紐づくため、OS スレッドを固定してから呼ぶこと。
func keepAwake() {
	procSetThreadExecSta.Call(esContinuous | esSystemRequired | esDisplayRequired)
}

func cursorPos() (point, error) {
	var p point
	if r, _, err := procGetCursorPos.Call(uintptr(unsafe.Pointer(&p))); r == 0 {
		return p, fmt.Errorf("カーソル位置を取得できません: %w", err)
	}
	return p, nil
}

func moveCursor(p point) error {
	if r, _, err := procSetCursorPos.Call(uintptr(p.x), uintptr(p.y)); r == 0 {
		return fmt.Errorf("カーソルを移動できません: %w", err)
	}
	return nil
}

func leftClick() error {
	in := [2]input{
		{kind: inputMouse, mi: mouseInput{flags: mouseeventLeftDown}},
		{kind: inputMouse, mi: mouseInput{flags: mouseeventLeftUp}},
	}
	r, _, err := procSendInput.Call(uintptr(len(in)), uintptr(unsafe.Pointer(&in[0])), unsafe.Sizeof(in[0]))
	if r != uintptr(len(in)) {
		return fmt.Errorf("クリックを送信できません: %w", err)
	}
	return nil
}
