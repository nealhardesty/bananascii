package ascii

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

// createTestImage creates a simple test image with known brightness values
func createTestImage(width, height int) image.Image {
	img := image.NewGray(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			// Create a gradient from black to white
			brightness := uint8((x * 255) / (width - 1))
			img.SetGray(x, y, color.Gray{Y: brightness})
		}
	}
	return img
}

func TestPixelToChar(t *testing.T) {
	tests := []struct {
		name       string
		brightness uint8
		invert     bool
		wantChar   rune
	}{
		// Default mode (inverse): @ = light, space = dark
		{"black pixel (default)", 0, false, ' '},
		{"white pixel (default)", 255, false, '@'},
		{"mid brightness (default)", 127, false, '='},

		// Inverted mode (traditional): @ = dark, space = light
		{"black pixel (inverted)", 0, true, '@'},
		{"white pixel (inverted)", 255, true, ' '},
		{"mid brightness (inverted)", 127, true, '+'},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := pixelToChar(tt.brightness, tt.invert)
			if got != tt.wantChar {
				t.Errorf("pixelToChar(%d, %v) = %q, want %q", tt.brightness, tt.invert, got, tt.wantChar)
			}
		})
	}
}

func TestPixelToCharRange(t *testing.T) {
	// Test that all brightness values map to valid characters
	for brightness := 0; brightness <= 255; brightness++ {
		for _, invert := range []bool{false, true} {
			ch := pixelToChar(uint8(brightness), invert)
			if !strings.ContainsRune(chars, ch) {
				t.Errorf("pixelToChar(%d, %v) = %q, not in charset %q", brightness, invert, ch, chars)
			}
		}
	}
}

func TestConvert(t *testing.T) {
	tests := []struct {
		name     string
		width    int
		height   int
		invert   bool
		addFrame bool
	}{
		{"small image no frame", 10, 5, false, false},
		{"small image with frame", 10, 5, false, true},
		{"inverted no frame", 10, 5, true, false},
		{"inverted with frame", 10, 5, true, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img := createTestImage(tt.width, tt.height)
			config := Config{
				Width:    tt.width,
				Height:   tt.height,
				Invert:   tt.invert,
				AddFrame: tt.addFrame,
			}
			converter := NewConverter(config)
			result := converter.Convert(img)

			// Check that result is not empty
			if len(result) == 0 {
				t.Error("Convert() returned empty string")
			}

			// Count lines
			lines := strings.Split(result, "\n")
			expectedLines := tt.height
			if tt.addFrame {
				expectedLines += 2 // Top and bottom borders
			}

			if len(lines) != expectedLines {
				t.Errorf("Convert() returned %d lines, want %d", len(lines), expectedLines)
			}

			// If frame is enabled, check for frame characters
			if tt.addFrame {
				if !strings.HasPrefix(lines[0], "╔") {
					t.Error("Convert() with frame should start with ╔")
				}
				if !strings.HasPrefix(lines[len(lines)-1], "╚") {
					t.Error("Convert() with frame should end with ╚")
				}
				for i := 1; i < len(lines)-1; i++ {
					if !strings.HasPrefix(lines[i], "║") {
						t.Errorf("Convert() line %d should start with ║", i)
					}
					if !strings.HasSuffix(lines[i], "║") {
						t.Errorf("Convert() line %d should end with ║", i)
					}
				}
			}

			// Check that result contains characters from our charset
			for _, line := range lines {
				for _, ch := range line {
					// Skip frame characters and newlines
					if ch == '\n' || ch == '╔' || ch == '╗' || ch == '╚' || ch == '╝' || ch == '═' || ch == '║' {
						continue
					}
					if !strings.ContainsRune(chars, ch) {
						t.Errorf("Convert() contains invalid character %q", ch)
					}
				}
			}
		})
	}
}

func TestAddFrame(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string // Expected lines
	}{
		{
			name:  "single line",
			input: "Hello",
			want: []string{
				"╔═════╗",
				"║Hello║",
				"╚═════╝",
			},
		},
		{
			name:  "multiple lines same width",
			input: "AAA\nBBB\nCCC",
			want: []string{
				"╔═══╗",
				"║AAA║",
				"║BBB║",
				"║CCC║",
				"╚═══╝",
			},
		},
		{
			name:  "multiple lines different widths",
			input: "A\nBBB\nCC",
			want: []string{
				"╔═══╗",
				"║A  ║",
				"║BBB║",
				"║CC ║",
				"╚═══╝",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := addFrame(tt.input)
			gotLines := strings.Split(got, "\n")

			if len(gotLines) != len(tt.want) {
				t.Errorf("addFrame() returned %d lines, want %d", len(gotLines), len(tt.want))
				t.Logf("Got:\n%s", got)
				return
			}

			for i, wantLine := range tt.want {
				if gotLines[i] != wantLine {
					t.Errorf("addFrame() line %d = %q, want %q", i, gotLines[i], wantLine)
				}
			}
		})
	}
}

func TestImageToGreyscale(t *testing.T) {
	// Create a color image
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	img.Set(5, 5, color.RGBA{255, 0, 0, 255}) // Red pixel

	// Convert to greyscale
	gray := imageToGreyscale(img)

	// Check dimensions
	bounds := gray.Bounds()
	if bounds.Dx() != 10 || bounds.Dy() != 10 {
		t.Errorf("imageToGreyscale() changed dimensions: got %dx%d, want 10x10", bounds.Dx(), bounds.Dy())
	}

	// Check that it's greyscale
	c := gray.At(5, 5)
	if _, ok := c.(color.Gray); !ok {
		t.Errorf("imageToGreyscale() pixel is not color.Gray type")
	}
}
