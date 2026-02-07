package main

import (
	"flag"
	"fmt"
	"os"

	"bananascii/internal/ascii"
	"bananascii/internal/imgproc"
	"bananascii/internal/terminal"
)

// Version is the current semantic version of the application
const Version = "0.1.0"

func main() {
	// Define flags
	width := flag.Int("width", 0, "Target width in characters (default: terminal width)")
	height := flag.Int("height", 0, "Target height in characters (default: terminal height)")
	noFrame := flag.Bool("no-frame", false, "Disable box-drawing frame")
	invert := flag.Bool("invert", false, "Use traditional ASCII (@ = dark)")
	version := flag.Bool("version", false, "Display version")
	versionShort := flag.Bool("v", false, "Display version (shorthand)")

	flag.Parse()

	// Handle version flag
	if *version || *versionShort {
		fmt.Fprintf(os.Stderr, "png2ascii v%s\n", Version)
		os.Exit(0)
	}

	// Check for input file
	if flag.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "Error: image file path is required")
		fmt.Fprintln(os.Stderr, "Usage: png2ascii [options] <image-file>")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Options:")
		flag.PrintDefaults()
		os.Exit(1)
	}

	imagePath := flag.Arg(0)

	// Run the conversion
	if err := run(imagePath, *width, *height, *noFrame, *invert); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(imagePath string, targetWidth, targetHeight int, noFrame, invert bool) error {
	// Load image
	img, err := imgproc.Load(imagePath)
	if err != nil {
		return fmt.Errorf("failed to load image: %w", err)
	}

	// Get terminal dimensions if not specified
	if targetWidth == 0 || targetHeight == 0 {
		termWidth, termHeight, err := terminal.GetSize()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to detect terminal size, using defaults\n")
			termWidth = 80
			termHeight = 24
		}

		if targetWidth == 0 {
			targetWidth = termWidth
		}
		if targetHeight == 0 {
			targetHeight = termHeight
		}
	}

	// Resize image to target dimensions (maintaining aspect ratio)
	resized := imgproc.Resize(img, targetWidth, targetHeight, true)

	// Convert to ASCII
	config := ascii.Config{
		Width:    targetWidth,
		Height:   targetHeight,
		Invert:   invert,
		AddFrame: !noFrame,
	}
	converter := ascii.NewConverter(config)
	asciiArt := converter.Convert(resized)

	// Output to stdout (only the ASCII art)
	fmt.Print(asciiArt)

	return nil
}
