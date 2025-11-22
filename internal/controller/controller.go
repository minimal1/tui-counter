package controller

import (
	"fmt"

	"minimal.com/tui-counter/internal/io"
)

type Controller struct {
	terminal *io.Terminal
	service  Service
}

type Service interface {
	CurrentCount() int
	UpCount() error
	DownCount() error
	ResetCount() error
}

func NewController(t *io.Terminal, s Service) *Controller {
	controller := Controller{terminal: t, service: s}

	return &controller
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
	c.write(fmt.Sprintf("Count: %d", count))
}
func (c *Controller) minusCount() {
	c.service.DownCount()
	count := c.service.CurrentCount()
	c.write(fmt.Sprintf("Count: %d", count))
}
func (c *Controller) resetCount() {
	c.service.ResetCount()
	count := c.service.CurrentCount()
	c.write(fmt.Sprintf("Count: %d", count))
}
func (c *Controller) write(text string) {
	c.terminal.ClearScreen()
	c.terminal.WriteColoredAt(1, 1, text, io.ColorRed)
}
