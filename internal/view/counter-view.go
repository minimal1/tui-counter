package view

import (
	"fmt"

	"minimal.com/tui-counter/internal/io"
)

type CounterView struct {
	terminal *io.Terminal
}

func NewCounterView(t *io.Terminal) *CounterView {
	return &CounterView{
		terminal: t,
	}
}

func (cv *CounterView) Render(value int) error {
	err := cv.terminal.ClearScreen()

	if err != nil {
		return err
	}

	return cv.terminal.WriteColoredAt(1, 1, fmt.Sprintf("- [%d] +", value), io.ColorRed)
}
