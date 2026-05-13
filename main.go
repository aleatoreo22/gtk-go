package main

import (
	"log"
	"os"
	"os/exec"

	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
)

var app *gtk.Application

func main() {
	app = gtk.NewApplication("com.github.diamondburned.gotk4-examples.gtk4.builder",
		gio.ApplicationFlagsNone)
	app.ConnectActivate(func() { activate() })

	if code := app.Run(os.Args); code > 0 {
		os.Exit(code)
	}
}

func activate() {
	var oldWindow *gtk.Window
	if len(app.Windows()) > 0 {
		oldWindow = app.Windows()[0]
	}

	cmd := exec.Command("blueprint-compiler", "compile", "main.blp")

	out, err := cmd.Output()
	if err != nil {
		log.Fatalf("Command failed: %s", err)
	}

	builder := gtk.NewBuilderFromString(string(out))

	window := builder.GetObject("main").Cast().(*gtk.Window)
	button := builder.GetObject("mainbutton").Cast().(*gtk.Button)
	checkbutton := builder.GetObject("maincheckbutton").
		Cast().(*gtk.CheckButton)

	button.ConnectClicked(func() {
		activate()
	})

	checkbutton.ConnectToggled(func() {
		println(checkbutton.Active())
	})

	if oldWindow == nil {
		app.AddWindow(window)
		window.Present()
		return
	}
	widgetsetter := window.Child()

	window.SetChild(nil)
	window.Destroy()

	oldWindow.SetChild(widgetsetter)
}
