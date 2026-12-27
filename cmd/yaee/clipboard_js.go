package main

import (
	"sync"
	"syscall/js"
)

// clipboard passes text between the browser events and the game loop
var clipboard struct {
	sync.Mutex
	copyText string // what the copy shortcut returns
	pasted   string
	notice   string
}

const (
	copyFailed  = "Could not copy. Use Ctrl+C or Cmd+C"
	pasteFailed = "Could not paste. Use Ctrl+V or Cmd+V"
)

func init() {
	window := js.Global()
	listen := func(event string, capture bool, f func(e js.Value)) {
		window.Call("addEventListener", event, js.FuncOf(func(_ js.Value, args []js.Value) any {
			f(args[0])
			return nil
		}), capture)
	}
	// Ebitengine cancels every key event. Shortcuts like paste and reload only
	// work if it does not see them.
	listen("keydown", true, func(e js.Value) {
		if e.Get("ctrlKey").Bool() || e.Get("metaKey").Bool() {
			e.Call("stopImmediatePropagation")
		}
	})
	listen("paste", false, func(e js.Value) {
		received(e.Get("clipboardData").Call("getData", "text/plain").String(), "")
		e.Call("preventDefault")
	})
	listen("copy", false, func(e js.Value) {
		clipboard.Lock()
		s := clipboard.copyText
		clipboard.Unlock()
		if s == "" {
			return
		}
		e.Get("clipboardData").Call("setData", "text/plain", s)
		e.Call("preventDefault")
		received("", "Output copied")
	})
}

func received(text, notice string) {
	clipboard.Lock()
	defer clipboard.Unlock()
	clipboard.pasted += text
	if notice != "" {
		clipboard.notice = notice
	}
}

func takeClipboard() (text, notice string) {
	clipboard.Lock()
	defer clipboard.Unlock()
	text, notice = clipboard.pasted, clipboard.notice
	clipboard.pasted, clipboard.notice = "", ""
	return text, notice
}

func setCopyText(s string) {
	clipboard.Lock()
	clipboard.copyText = s
	clipboard.Unlock()
}

func requestCopy(s string) {
	call("writeText", copyFailed, func(js.Value) { received("", "Output copied") }, s)
}

func requestPaste() {
	call("readText", pasteFailed, func(v js.Value) { received(v.String(), "") })
}

// call runs a method of the clipboard API, which is missing on pages that are
// not served securely and which the user or the browser can refuse
func call(method, failed string, done func(js.Value), args ...any) {
	api := js.Global().Get("navigator").Get("clipboard")
	if !api.Truthy() || !api.Get(method).Truthy() {
		received("", failed)
		return
	}
	var ok, fail js.Func
	release := func() { ok.Release(); fail.Release() }
	ok = js.FuncOf(func(_ js.Value, a []js.Value) any {
		defer release()
		done(a[0])
		return nil
	})
	fail = js.FuncOf(func(js.Value, []js.Value) any {
		defer release()
		received("", failed)
		return nil
	})
	api.Call(method, args...).Call("then", ok, fail)
}
