package mainwindow

import (
	"github.com/diamondburned/gotk4/pkg/gtk/v4"

	_ "embed"
)

//go:embed mainwindow.ui
var uiXML string

func Activate(app *gtk.Application) {
	builder := gtk.NewBuilderFromString(uiXML)

	window := builder.GetObject("main").Cast().(*gtk.Window)

	app.AddWindow(window)
	window.Present()
}
