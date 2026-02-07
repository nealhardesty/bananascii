package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"bananascii/internal/ascii"
	"bananascii/internal/gemini"
	"bananascii/internal/imgproc"
	"bananascii/internal/terminal"
)

// Version is the current semantic version of the application
const Version = "0.1.0"

func main() {
	// Define flags
	name := flag.String("name", "", "Override auto-generated image name")
	width := flag.Int("width", 0, "Target width in characters (default: terminal width)")
	height := flag.Int("height", 0, "Target height in characters (default: terminal height)")
	noFrame := flag.Bool("no-frame", false, "Disable box-drawing frame")
	invert := flag.Bool("invert", false, "Use traditional ASCII (@ = dark)")
	output := flag.String("output", "", "Explicitly specify image output filename")
	model := flag.String("model", "fast", "Image model: 'fast' (default, gemini-2.5-flash-image) or 'pro' (gemini-3-pro-image-preview)")
	project := flag.String("project", "", "GCP project ID (default: gcloud config)")
	location := flag.String("location", "", "Vertex AI location (default: us-central1)")
	version := flag.Bool("version", false, "Display version")
	versionShort := flag.Bool("v", false, "Display version (shorthand)")

	flag.Parse()

	// Handle version flag
	if *version || *versionShort {
		fmt.Fprintf(os.Stderr, "bananascii v%s\n", Version)
		os.Exit(0)
	}

	// Check for prompt
	if flag.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "Error: prompt is required")
		fmt.Fprintln(os.Stderr, "Usage: bananascii [options] <prompt>")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Options:")
		flag.PrintDefaults()
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Prerequisites:")
		fmt.Fprintln(os.Stderr, "  gcloud auth application-default login")
		fmt.Fprintln(os.Stderr, "  gcloud config set project PROJECT_ID")
		os.Exit(1)
	}

	prompt := flag.Arg(0)

	// Run the generation
	if err := run(prompt, *name, *width, *height, *noFrame, *invert, *output, *model, *project, *location); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(prompt, imageName string, targetWidth, targetHeight int, noFrame, invert bool, outputPath, model, project, location string) error {
	ctx := context.Background()

	// Create Gemini client (uses Application Default Credentials)
	cfg := gemini.Config{
		ProjectID:  project,
		Location:   location,
		ImageModel: model,
	}
	client, err := gemini.NewClient(ctx, cfg)
	if err != nil {
		return fmt.Errorf("failed to create Gemini client: %w", err)
	}
	defer client.Close()

	// Generate image name if not provided
	if imageName == "" {
		fmt.Fprintf(os.Stderr, "Generating image name...\n")
		imageName, err = client.GenerateImageName(ctx, prompt)
		if err != nil {
			return fmt.Errorf("failed to generate image name: %w", err)
		}
		fmt.Fprintf(os.Stderr, "Image name: %s\n", imageName)
	}

	// Generate image
	fmt.Fprintf(os.Stderr, "Generating image...\n")
	imageReq := gemini.ImageRequest{
		Prompt:      prompt,
		AspectRatio: "1:1",
	}
	imageResp, err := client.GenerateImage(ctx, imageReq)
	if err != nil {
		return fmt.Errorf("failed to generate image: %w", err)
	}

	// Decode image from bytes
	img, err := png.Decode(bytes.NewReader(imageResp.ImageData))
	if err != nil {
		// Try as generic image if PNG decode fails
		img, _, err = image.Decode(bytes.NewReader(imageResp.ImageData))
		if err != nil {
			return fmt.Errorf("failed to decode image: %w", err)
		}
	}

	// Determine output filename
	var saveFilename string
	if outputPath != "" {
		saveFilename = outputPath
	} else {
		saveFilename = imageName + ".png"
	}

	// Save image to file
	if err := imgproc.SaveImage(img, saveFilename); err != nil {
		return fmt.Errorf("failed to save image: %w", err)
	}
	absPath, _ := filepath.Abs(saveFilename)
	fmt.Fprintf(os.Stderr, "Image saved to: %s\n", absPath)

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
	fmt.Fprintf(os.Stderr, "Converting to ASCII...\n")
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
