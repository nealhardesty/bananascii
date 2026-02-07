package imgproc

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"
)

// createTestImage creates a simple test image
func createTestImage(width, height int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	// Fill with gradient
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			brightness := uint8((x + y) * 255 / (width + height))
			img.Set(x, y, color.RGBA{brightness, brightness, brightness, 255})
		}
	}
	return img
}

func TestResize(t *testing.T) {
	tests := []struct {
		name           string
		srcWidth       int
		srcHeight      int
		targetWidth    int
		targetHeight   int
		maintainAspect bool
		wantWidth      int
		wantHeight     int
	}{
		{
			name:           "resize with both dimensions",
			srcWidth:       100,
			srcHeight:      100,
			targetWidth:    50,
			targetHeight:   50,
			maintainAspect: false,
			wantWidth:      50,
			wantHeight:     50,
		},
		{
			name:           "resize maintaining aspect ratio (width specified)",
			srcWidth:       100,
			srcHeight:      50,
			targetWidth:    80,
			targetHeight:   0,
			maintainAspect: true,
			wantWidth:      80,
			wantHeight:     40,
		},
		{
			name:           "resize maintaining aspect ratio (height specified)",
			srcWidth:       100,
			srcHeight:      50,
			targetWidth:    0,
			targetHeight:   30,
			maintainAspect: true,
			wantWidth:      60,
			wantHeight:     30,
		},
		{
			name:           "resize maintaining aspect ratio (fit within bounds)",
			srcWidth:       200,
			srcHeight:      100,
			targetWidth:    80,
			targetHeight:   80,
			maintainAspect: true,
			wantWidth:      80,
			wantHeight:     40,
		},
		{
			name:           "no resize",
			srcWidth:       100,
			srcHeight:      50,
			targetWidth:    0,
			targetHeight:   0,
			maintainAspect: true,
			wantWidth:      100,
			wantHeight:     50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img := createTestImage(tt.srcWidth, tt.srcHeight)
			resized := Resize(img, tt.targetWidth, tt.targetHeight, tt.maintainAspect)
			bounds := resized.Bounds()
			gotWidth := bounds.Dx()
			gotHeight := bounds.Dy()

			if gotWidth != tt.wantWidth {
				t.Errorf("Resize() width = %d, want %d", gotWidth, tt.wantWidth)
			}
			if gotHeight != tt.wantHeight {
				t.Errorf("Resize() height = %d, want %d", gotHeight, tt.wantHeight)
			}
		})
	}
}

func TestToGreyscale(t *testing.T) {
	// Create a color image
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	img.Set(5, 5, color.RGBA{255, 0, 0, 255}) // Red pixel

	// Convert to greyscale
	gray := ToGreyscale(img)

	// Check that it's actually greyscale
	bounds := gray.Bounds()
	if bounds.Dx() != 10 || bounds.Dy() != 10 {
		t.Errorf("ToGreyscale() changed dimensions: got %dx%d, want 10x10", bounds.Dx(), bounds.Dy())
	}

	// Check that the image is greyscale
	c := gray.At(5, 5)
	if _, ok := c.(color.Gray); !ok {
		t.Errorf("ToGreyscale() pixel is not color.Gray type")
	}
}

func TestSaveAndLoad(t *testing.T) {
	// Create a temporary directory
	tmpDir := t.TempDir()

	tests := []struct {
		name     string
		filename string
	}{
		{"save PNG", "test.png"},
		{"save JPEG", "test.jpg"},
		{"save with no extension", "test"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img := createTestImage(50, 50)
			path := filepath.Join(tmpDir, tt.filename)

			// Save image
			if err := SaveImage(img, path); err != nil {
				t.Fatalf("SaveImage() error = %v", err)
			}

			// Check file exists
			if _, err := os.Stat(path); os.IsNotExist(err) {
				t.Fatalf("SaveImage() did not create file: %s", path)
			}

			// Load image back
			loaded, err := Load(path)
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}

			// Check dimensions
			bounds := loaded.Bounds()
			if bounds.Dx() != 50 || bounds.Dy() != 50 {
				t.Errorf("Load() loaded image has wrong dimensions: got %dx%d, want 50x50", bounds.Dx(), bounds.Dy())
			}
		})
	}
}

func TestLoadNonExistent(t *testing.T) {
	_, err := Load("/nonexistent/path/to/image.png")
	if err == nil {
		t.Error("Load() expected error for nonexistent file, got nil")
	}
}
