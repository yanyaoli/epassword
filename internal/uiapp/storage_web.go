//go:build js && wasm

package uiapp

import (
	"net/url"
	"strings"
	"syscall/js"
)

const saltStorageKey = "epassword-personal-salt"

type webStorage struct{}

func defaultStorage() Storage {
	return webStorage{}
}

func localStorage() (js.Value, bool) {
	ls := js.Global().Get("localStorage")
	if ls.IsUndefined() || ls.IsNull() {
		return js.Undefined(), false
	}
	return ls, true
}

func (webStorage) LoadSalt() string {
	ls, ok := localStorage()
	if !ok {
		return ""
	}
	val := ls.Call("getItem", saltStorageKey)
	if val.IsNull() || val.IsUndefined() {
		return ""
	}
	return strings.TrimSpace(val.String())
}

func (webStorage) SaveSalt(salt string) {
	ls, ok := localStorage()
	if !ok {
		return
	}
	trimmed := strings.TrimSpace(salt)
	if trimmed == "" {
		ls.Call("removeItem", saltStorageKey)
		return
	}
	ls.Call("setItem", saltStorageKey, trimmed)
}

func (webStorage) InitialRoute() string {
	loc := js.Global().Get("location")
	if loc.IsUndefined() || loc.IsNull() {
		return ""
	}
	rawPath := strings.Trim(loc.Get("pathname").String(), "/")
	if rawPath == "" || rawPath == "index.html" {
		return ""
	}
	decoded, err := url.PathUnescape(rawPath)
	if err != nil {
		return rawPath
	}
	return decoded
}
