package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/yanyaoli/epassword/internal/uiapp"
)

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(uiapp.WindowOptions())
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
