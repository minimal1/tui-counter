package controller

import (
	"fmt"

	"minimal.com/tui-counter/internal/io"
)

type Controller struct {
	service Service
	view    View
}

type Service interface {
	CurrentCount() (int, error)
	UpCount() error
	DownCount() error
	ResetCount() error
}

type View interface {
	Render(value int) error
	RenderError(err error)
}

func NewController(s Service, v View) *Controller {
	controller := Controller{service: s, view: v}

	return &controller
}

func (c *Controller) Init() error {
	count, err := c.service.CurrentCount()
	if err != nil {
		return err
	}

	return c.view.Render(count)
}

func (c *Controller) Control(event io.KeyPressEvent) {
	var err error = nil

	if event.Rune != 0 {
		err = c.controlRune(event.Rune)
	}

	switch event.Key {
	case io.KeyPlus:
		err = c.plusCount()
	case io.KeyMinus:
		err = c.minusCount()
	}

	if err != nil {
		c.view.RenderError(err)
	}
}

func (c *Controller) controlRune(r rune) error {
	switch r {
	case 'r':
		return c.resetCount()
	}

	return fmt.Errorf("Input not supported key: %c", r)
}

func (c *Controller) plusCount() error {
	err := c.service.UpCount()
	if err != nil {
		return err
	}
	count, err := c.service.CurrentCount()
	if err != nil {
		return err
	}
	return c.view.Render(count)
}
func (c *Controller) minusCount() error {
	err := c.service.DownCount()

	if err != nil {
		return err
	}

	count, err := c.service.CurrentCount()

	if err != nil {
		return err
	}

	return c.view.Render(count)
}
func (c *Controller) resetCount() error {
	err := c.service.ResetCount()
	if err != nil {
		return err
	}

	count, err := c.service.CurrentCount()
	if err != nil {
		return err
	}

	return c.view.Render(count)
}
