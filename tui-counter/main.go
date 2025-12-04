package main

import (
	"fmt"
	"os"

	"minimal.com/tui-counter/internal/controller"
	"minimal.com/tui-counter/internal/io"
	"minimal.com/tui-counter/internal/model"
	"minimal.com/tui-counter/internal/view"
)

type Application struct {
	controller *controller.Controller
	terminal   *io.Terminal
	running    bool
}

func NewApplication() (*Application, error) {
	term, termErr := io.NewTerminal()

	if termErr != nil {
		return nil, termErr

	}

	repository := model.NewMemoryRepository()
	service := model.NewCountService(repository)
	view := view.NewCounterView(term)
	controller := controller.NewController(service, view)

	return &Application{
		controller: controller,
		terminal:   term,
		running:    false,
	}, nil
}

func (app *Application) Run() error {
	if err := app.terminal.EnableRawMode(); err != nil {
		return err
	}

	if err := app.terminal.EnterAltScreen(); err != nil {
		return err
	}

	if err := app.terminal.ClearScreen(); err != nil {
		return err
	}
	if err := app.terminal.HideCursor(); err != nil {
		return err
	}

	if err := app.controller.Init(); err != nil {
		return err
	}

	app.running = true

	for app.running {
		event, err := app.terminal.ReadEvent()

		if err != nil {
			return err
		}

		switch v := event.(type) {
		case io.KeyPressEvent:
			app.handleEvent(v)
		default:
			return fmt.Errorf("Not supported event triggered")
		}
	}

	return nil
}

func (app *Application) Cleanup() {
	if app.terminal != nil {
		app.terminal.Cleanup()
	}
}

func (app *Application) handleEvent(event io.KeyPressEvent) {
	switch event.Key {
	case io.KeyEsc, io.KeyCtrlC:
		app.running = false
		return
	}

	app.controller.Control(event)
}

func main() {
	app, err := NewApplication()

	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize app: %v\n", err)
		os.Exit(1)
	}

	defer app.Cleanup()

	err = app.Run()

	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to run app: %v\n", err)
		os.Exit(1)
	}
}
