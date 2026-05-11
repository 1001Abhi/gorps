// Package gui is the gorps desktop UI built on Fyne.
package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
)

const (
	appID    = "in.sfdcpathshala.gorps"
	appTitle = "gorps"

	defaultBestOf = 3

	windowWidth  float32 = 460
	windowHeight float32 = 320
)

type App struct {
	fyneApp fyne.App
	window  fyne.Window
	state   *matchState
}

func New() *App {
	fyneApp := app.NewWithID(appID)
	window := fyneApp.NewWindow(appTitle)
	window.Resize(fyne.NewSize(windowWidth, windowHeight))
	window.SetFixedSize(true)
	window.CenterOnScreen()

	return &App{
		fyneApp: fyneApp,
		window:  window,
		state:   newMatchState(defaultBestOf),
	}
}

// Run shows the window and blocks until the user closes it.
func (a *App) Run() {
	a.window.SetContent(a.buildContent())
	a.registerMatchOverDialog()
	a.window.ShowAndRun()
}

func (a *App) buildContent() fyne.CanvasObject {
	body := container.NewVBox(
		a.buildScoreboard(),
		a.buildMovePad(),
		a.buildLastRoundLine(),
	)
	return container.NewBorder(a.buildTopBar(), nil, nil, nil, container.NewPadded(body))
}
