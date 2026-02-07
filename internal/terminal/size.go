package terminal

import (
	"os"
	"strconv"

	"golang.org/x/term"
)

// GetSize returns the current terminal dimensions (width, height in characters).
// It attempts to detect terminal size, falling back to environment variables
// (COLUMNS, LINES) or defaults (80x24) if detection fails.
func GetSize() (width, height int, err error) {
	// Try environment variables first
	if colStr := os.Getenv("COLUMNS"); colStr != "" {
		if col, err := strconv.Atoi(colStr); err == nil && col > 0 {
			width = col
		}
	}
	if lineStr := os.Getenv("LINES"); lineStr != "" {
		if line, err := strconv.Atoi(lineStr); err == nil && line > 0 {
			height = line
		}
	}

	// If both were set via env vars, return them
	if width > 0 && height > 0 {
		return width, height, nil
	}

	// Try to detect terminal size
	fd := int(os.Stdout.Fd())
	termWidth, termHeight, err := term.GetSize(fd)
	if err == nil && termWidth > 0 && termHeight > 0 {
		if width == 0 {
			width = termWidth
		}
		if height == 0 {
			height = termHeight
		}
		return width, height, nil
	}

	// Fall back to defaults
	if width == 0 {
		width = 80
	}
	if height == 0 {
		height = 24
	}

	return width, height, nil
}

// IsTTY returns true if stdout is connected to a terminal.
func IsTTY() bool {
	return term.IsTerminal(int(os.Stdout.Fd()))
}
