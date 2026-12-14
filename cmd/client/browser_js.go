package main

import "syscall/js"

func options() (string, string) {
	return js.Global().Get("location").Get("origin").String(), ""
}
