package ascii

import (
	"image"
	"image/color"
	"strings"
)

// Character density from darkest to lightest
const chars = " .:-=+*#%@"

// Config holds configuration for ASCII conversion
type Config struct {
	Width    int  // Target width in characters
	Height   int  // Target height in characters
	Invert   bool // If true, @ = dark (traditional), if false, @ = light (inverse)
	AddFrame bool // If true, add box-drawing frame around output
}

// Converter handles image to ASCII conversion
type Converter struct {
	config Config
}

// NewConverter creates a new ASCII converter with the given configuration
func NewConverter(config Config) *Converter {
	return &Converter{config: config}
}

// Convert converts an image to ASCII art
func (c *Converter) Convert(img image.Image) string {
	// Convert to greyscale
	gray := imageToGreyscale(img)

	// Build ASCII representation
	var result strings.Builder
	bounds := gray.Bounds()
	height := bounds.Dy()
	width := bounds.Dx()

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			grayColor := gray.GrayAt(x, y)
			brightness := grayColor.Y
			ch := pixelToChar(brightness, c.config.Invert)
			result.WriteRune(ch)
		}
		if y < height-1 {
			result.WriteRune('\n')
		}
	}

	asciiArt := result.String()

	// Add frame if requested
	if c.config.AddFrame {
		asciiArt = addFrame(asciiArt)
	}

	return asciiArt
}

// imageToGreyscale converts an image to greyscale
func imageToGreyscale(img image.Image) *image.Gray {
	bounds := img.Bounds()
	gray := image.NewGray(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			gray.Set(x, y, color.GrayModel.Convert(img.At(x, y)))
		}
	}
	return gray
}

// pixelToChar maps a brightness value (0-255) to an ASCII character
// brightness: 0 = black, 255 = white
// invert: if false (default), ' ' = dark, '@' = light (inverse style)
//
//	if true, ' ' = light, '@' = dark (traditional ASCII art)
func pixelToChar(brightness uint8, invert bool) rune {
	// Map brightness (0-255) to character index (0-10)
	index := int(brightness) * len(chars) / 256
	if index >= len(chars) {
		index = len(chars) - 1
	}

	if invert {
		// Traditional: bright pixels = space, dark pixels = @
		index = len(chars) - 1 - index
	}
	// else: Default (inverse): bright pixels = @, dark pixels = space

	return rune(chars[index])
}

// addFrame adds a box-drawing frame around ASCII art
func addFrame(art string) string {
	lines := strings.Split(art, "\n")
	if len(lines) == 0 {
		return art
	}

	// Find the maximum line width
	maxWidth := 0
	for _, line := range lines {
		if len([]rune(line)) > maxWidth {
			maxWidth = len([]rune(line))
		}
	}

	var result strings.Builder

	// Top border
	result.WriteRune('╔')
	for i := 0; i < maxWidth; i++ {
		result.WriteRune('═')
	}
	result.WriteRune('╗')
	result.WriteRune('\n')

	// Content with side borders
	for _, line := range lines {
		result.WriteRune('║')
		result.WriteString(line)
		// Pad line to maxWidth if needed
		lineWidth := len([]rune(line))
		for i := lineWidth; i < maxWidth; i++ {
			result.WriteRune(' ')
		}
		result.WriteRune('║')
		result.WriteRune('\n')
	}

	// Bottom border
	result.WriteRune('╚')
	for i := 0; i < maxWidth; i++ {
		result.WriteRune('═')
	}
	result.WriteRune('╝')

	return result.String()
}
