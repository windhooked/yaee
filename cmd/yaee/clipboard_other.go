//go:build !js

package main

// The desktop build has no clipboard access: Go and Ebitengine do not offer it.
const noClipboard = "Only available in the browser version"

var notice string

func takeClipboard() (text, s string) {
	s, notice = notice, ""
	return "", s
}

func setCopyText(string) {}
func requestCopy(string) { notice = noClipboard }
func requestPaste()      { notice = noClipboard }
