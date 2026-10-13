package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"

	"anemonas.preview-gtk.com/src/package/models/gtkui"
	"github.com/diamondburned/gotk4/pkg/gdk/v4"
	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/fsnotify/fsnotify"
)

var app *gtk.Application
var watcher *fsnotify.Watcher
var autoRefresh = true
var enableStyle = true
var currentGtkCssProvider *gtk.CSSProvider

func main() {
	app = gtk.NewApplication("com.github.diamondburned.gotk4-examples.gtk4.builder",
		gio.ApplicationFlagsNone)
	app.ConnectActivate(func() {
		activate()
	})

	var err error
	watcher, err = startWatcher()
	if err != nil {
		panic(err)
	}
	defer watcher.Close()

	if code := app.Run(os.Args); code > 0 {
		os.Exit(code)
	}
}

func startWatcher() (*fsnotify.Watcher, error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	go func() {
		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				if !autoRefresh || !event.Has(fsnotify.Write) {
					continue
				}
				activate()
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				log.Println("error:", err)
			}
		}
	}()

	err = watcher.Add("src/package/ui/mainwindow/mainwindow.blp")
	err = watcher.Add("styles/style.scss")

	if err != nil {
		return nil, err
	}

	return watcher, nil
}

func runCommand(command string, args ...string) ([]byte, error) {
	cmd := exec.Command(command, args...)
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	return out, nil
}

func compileUI(filepath string) ([]byte, error) {
	return runCommand("blueprint-compiler", "compile", filepath)
}

func getCurrentWindow() *gtk.Window {
	if len(app.Windows()) == 0 {
		return nil
	}
	return app.Windows()[0]
}

func activate() {

	unloadCSS()
	if enableStyle {
		loadCSS()
	}

	ui, err := compileUI("src/package/ui/mainwindow/mainwindow.blp")
	if err != nil {
		log.Println(err)
		return
	}

	var gtkui gtkui.GtkUI
	if err := gtkui.Unmarshal(ui); err != nil {
		log.Println("unmarshal error:", err)
		return
	}

	a, _ := gtkui.Marshal()

	os.WriteFile("out.ui", a, 0644)

	builder := gtk.NewBuilderFromString(string(a))
	window := builder.GetObject("main").Cast().(*gtk.Window)

	btnRefresh := builder.GetObject("btnRefresh").Cast().(*gtk.Button)
	chbAutoRefresh := builder.GetObject("chbAutoRefresh").
		Cast().(*gtk.CheckButton)
	chbEnableStyle := builder.GetObject("chbEnableStyle").
		Cast().(*gtk.CheckButton)

	btnRefresh.SetFocusable(true)
	btnRefresh.ConnectClicked(func() {
		activate()
	})

	chbAutoRefresh.SetActive(autoRefresh)
	chbAutoRefresh.ConnectToggled(func() {
		autoRefresh = chbAutoRefresh.Active()
	})

	chbEnableStyle.SetActive(enableStyle)
	chbEnableStyle.ConnectToggled(func() {
		enableStyle = chbEnableStyle.Active()
		activate()
	})

	var currentwindow = getCurrentWindow()
	if currentwindow != nil {
		swapWindowChild(currentwindow, window)
		return
	}

	app.AddWindow(window)
	window.Present()

	setDarkMode()
}

func setDarkMode() {
	settings := gtk.SettingsGetDefault()
	settings.SetObjectProperty("gtk-application-prefer-dark-theme", true)
}

func swapWindowChild(towindow *gtk.Window, fromwindow *gtk.Window) {
	widgetsetter := fromwindow.Child()
	fromwindow.SetChild(nil)
	fromwindow.Destroy()
	towindow.SetChild(widgetsetter)
}

func compileCSS(file string) ([]byte, error) {
	return runCommand("sassc", file)
}

func getCurrentDisplay() (*gdk.Display, error) {
	display := gdk.DisplayGetDefault()
	if display == nil {
		return nil, fmt.Errorf("display is nil")
	}
	return display, nil
}

func unloadCSS() {
	display, err := getCurrentDisplay()
	if err != nil {
		log.Println("failed to get current display:", err)
		return
	}
	if currentGtkCssProvider != nil {
		gtk.StyleContextRemoveProviderForDisplay(display, currentGtkCssProvider)
	}
}

func loadCSS() {
	cssData, err := compileCSS("styles/macos-gtk-theme.scss")
	if err != nil {
		log.Println("failed to read main.scss:", err)
		return
	}

	cssProvider := gtk.NewCSSProvider()
	cssProvider.LoadFromString(string(cssData))
	currentGtkCssProvider = cssProvider

	display, err := getCurrentDisplay()
	if err != nil {
		log.Println("failed to get current display:", err)
		return
	}

	gtk.StyleContextAddProviderForDisplay(display,
		currentGtkCssProvider,
		gtk.STYLE_PROVIDER_PRIORITY_APPLICATION)
}
