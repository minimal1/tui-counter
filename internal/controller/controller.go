package controller

import (
	"minimal.com/tui-counter/internal/io"
)

type Controller struct {
	terminal *io.Terminal
}

func NewController(t *io.Terminal) *Controller {
	controller := Controller{terminal: t}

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
	c.write("Not Implemented: will plus count")
}
func (c *Controller) minusCount() {
	c.write("Not Implemented: will minus count")
}
func (c *Controller) resetCount() {
	c.write("Not Implemented: will reset count")
}
func (c *Controller) write(text string) {
	c.terminal.ClearScreen()
	c.terminal.WriteColoredAt(1, 1, text, io.ColorRed)
}
