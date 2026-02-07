//go:build ignore
// +build ignore

package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
)

func main() {
	// Create a simple gradient test image
	width := 100
	height := 100
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// Fill with gradient
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			brightness := uint8((x + y) * 255 / (width + height - 2))
			img.Set(x, y, color.RGBA{brightness, brightness, brightness, 255})
		}
	}

	// Save to file
	file, err := os.Create("test/test.png")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	if err := png.Encode(file, img); err != nil {
		panic(err)
	}
}
