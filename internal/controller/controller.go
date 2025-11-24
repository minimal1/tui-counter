package controller

import (
	"minimal.com/tui-counter/internal/io"
)

type Controller struct {
	terminal *io.Terminal
	service  Service
	view     View
}

type Service interface {
	CurrentCount() int
	UpCount() error
	DownCount() error
	ResetCount() error
}

type View interface {
	Render(value int) error
}

func NewController(t *io.Terminal, s Service, v View) *Controller {
	controller := Controller{terminal: t, service: s, view: v}

	return &controller
}

func (c *Controller) Init() {
	count := c.service.CurrentCount()
	c.view.Render(count)
}

func (c *Controller) Control(event io.KeyPressEvent) {
	if event.Rune != 0 {
		c.controlRune(event.Rune)
	}

	switch event.Key {
	case io.KeyPlus:
		c.plusCount()
	case io.KeyMinus:
		c.minusCount()
	}
}

func (c *Controller) controlRune(r rune) {
	switch r {
	case 'r':
		c.resetCount()
	}

}

func (c *Controller) plusCount() {
	c.service.UpCount()
	count := c.service.CurrentCount()
	c.view.Render(count)
}
func (c *Controller) minusCount() {
	c.service.DownCount()
	count := c.service.CurrentCount()
	c.view.Render(count)
}
func (c *Controller) resetCount() {
	c.service.ResetCount()
	count := c.service.CurrentCount()
	c.view.Render(count)
}
