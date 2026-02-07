package imgproc

import (
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
)

// Load reads an image file from the given path and returns it as an image.Image.
// Supports PNG and JPEG formats.
func Load(filepath string) (image.Image, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to open image file: %w", err)
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	return img, nil
}

// Resize resizes an image to the target dimensions.
// If maintainAspect is true, the aspect ratio is preserved and the image
// fits within the target dimensions.
// If width or height is 0, it's calculated based on the aspect ratio.
func Resize(img image.Image, targetWidth, targetHeight int, maintainAspect bool) image.Image {
	bounds := img.Bounds()
	srcWidth := bounds.Dx()
	srcHeight := bounds.Dy()

	// If no dimensions specified, return original
	if targetWidth == 0 && targetHeight == 0 {
		return img
	}

	// Calculate dimensions
	width := targetWidth
	height := targetHeight

	if maintainAspect {
		srcAspect := float64(srcWidth) / float64(srcHeight)

		if width == 0 && height > 0 {
			// Calculate width from height
			width = int(float64(height) * srcAspect)
		} else if height == 0 && width > 0 {
			// Calculate height from width
			height = int(float64(width) / srcAspect)
		} else if width > 0 && height > 0 {
			// Both specified, fit within bounds
			targetAspect := float64(width) / float64(height)
			if srcAspect > targetAspect {
				// Source is wider, constrain by width
				height = int(float64(width) / srcAspect)
			} else {
				// Source is taller, constrain by height
				width = int(float64(height) * srcAspect)
			}
		}
	} else {
		// Not maintaining aspect, use provided dimensions
		if width == 0 {
			width = srcWidth
		}
		if height == 0 {
			height = srcHeight
		}
	}

	// Ensure minimum size
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}

	// Create destination image
	dst := image.NewRGBA(image.Rect(0, 0, width, height))

	// Simple nearest-neighbor scaling
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			srcX := (x * srcWidth) / width
			srcY := (y * srcHeight) / height
			dst.Set(x, y, img.At(srcX, srcY))
		}
	}

	return dst
}

// ToGreyscale converts an image to greyscale.
func ToGreyscale(img image.Image) *image.Gray {
	bounds := img.Bounds()
	gray := image.NewGray(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			gray.Set(x, y, color.GrayModel.Convert(img.At(x, y)))
		}
	}
	return gray
}

// SavePNG saves an image as a PNG file.
func SavePNG(img image.Image, filepath string) error {
	file, err := os.Create(filepath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	if err := png.Encode(file, img); err != nil {
		return fmt.Errorf("failed to encode PNG: %w", err)
	}

	return nil
}

// SaveJPEG saves an image as a JPEG file with the given quality (1-100).
func SaveJPEG(img image.Image, filepath string, quality int) error {
	file, err := os.Create(filepath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	opts := &jpeg.Options{Quality: quality}
	if err := jpeg.Encode(file, img, opts); err != nil {
		return fmt.Errorf("failed to encode JPEG: %w", err)
	}

	return nil
}

// SaveImage saves an image to a file, determining the format from the extension.
// Defaults to PNG if the extension is not recognized.
func SaveImage(img image.Image, path string) error {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".jpg", ".jpeg":
		return SaveJPEG(img, path, 90)
	case ".png", "":
		return SavePNG(img, path)
	default:
		return SavePNG(img, path)
	}
}
