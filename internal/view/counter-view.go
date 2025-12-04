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
	if err := cv.clearLine(1, 1); err != nil {
		return err
	}

	return cv.terminal.WriteColoredAt(1, 1, fmt.Sprintf("- [%d] +", value), io.ColorWhite)
}

func (cv *CounterView) RenderError(err error) {
	cv.clearLine(3, 1)
	cv.terminal.WriteColoredAt(3, 1, fmt.Sprintf("[ERR] %v", err), io.ColorRed)
}

func (cv *CounterView) clearLine(row int, col int) error {
	err := cv.terminal.MoveCursorTo(row, col)

	if err != nil {
		return err
	}

	return cv.terminal.ClearLine()
}
