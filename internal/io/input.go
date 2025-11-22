package terminal

import (
	"fmt"
	"unicode/utf8"
)

type Key int

const (
	KeyUnknown Key = iota

	KeyEnter
	KeyEsc

	KeyPlus
	KeyMinus

	KeyCtrlC
	KeyCtrlD
)

type EventType int

const (
	KeyPress EventType = iota
)

type KeyPressEvent struct {
	Key  Key
	Rune rune
}

type Event interface {
	EventType() EventType
}

func (e KeyPressEvent) EventType() EventType {
	return KeyPress
}

func parseInputData(data []byte) (Event, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("Empty Input")
	}

	if len(data) == 1 {
		switch data[0] {
		case 13, 10: // Enter
			return KeyPressEvent{Key: KeyEnter}, nil
		case 27: // ESC
			return KeyPressEvent{Key: KeyEsc}, nil
		case 43: // Plus
			return KeyPressEvent{Key: KeyPlus}, nil
		case 45: // Minus
			return KeyPressEvent{Key: KeyMinus}, nil
		case 3: // Ctrl + C
			return KeyPressEvent{Key: KeyCtrlC}, nil
		case 4: // Ctrl + D
			return KeyPressEvent{Key: KeyCtrlD}, nil
		}
	}

	r, size := utf8.DecodeRune(data)

	if r == utf8.RuneError && size == 1 {
		return nil, fmt.Errorf("Invalid UTF8")
	}

	return KeyPressEvent{Rune: r}, nil
}

func (t *Terminal) ReadEvent() (Event, error) {
	buffer := make([]byte, 64)
	n, err := t.in.Read(buffer)

	if err != nil {
		return nil, err
	}

	return parseInputData(buffer[:n])
}
