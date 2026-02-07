# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**bananascii** is a tool that generates images using the Gemini Nano Banana API and converts them to ASCII art representations.

The project consists of two main tools:
- `bananascii`: Generates images via Gemini, downloads them, and converts to ASCII
- `png2ascii`: Standalone tool to convert existing images to ASCII

### Key Requirements
- All errors/warnings/info go to stderr
- Only the ASCII image output goes to stdout
- Uses Google Cloud Vertex AI with Application Default Credentials (`gcloud auth application-default login`)
- Auto-detects GCP project from `gcloud config get-value project`
- Default output resolution bounded by terminal width/height (no stretching unless requested)
- ASCII character density: `' .:-=+*#%@'` (darkest to lightest)
- Default framing with box-drawing characters: `═ ║ ╔ ╗ ╚ ╝ ╠ ╣ ╦ ╩ ╬`

## Architecture

### DRY Principle - Shared Library
The image-to-ASCII conversion logic MUST be shared between `bananascii` and `png2ascii` via a common internal package. Main packages should be thin wrappers.

### Image Generation Workflow
1. Use Gemini to generate a 3-4 word image name (skip if CLI name provided)
2. Generate image via Gemini API
3. Download image using generated/provided name
4. Resize image to appropriate size (respecting terminal dimensions)
5. Convert to greyscale
6. Map pixel brightness to ASCII characters
7. Add frame if enabled
8. Output to stdout

### Expected Project Structure
```
bananascii/
├── cmd/
│   ├── bananascii/     # Main CLI tool (generate + convert)
│   └── png2ascii/      # Standalone converter
├── internal/
│   ├── ascii/          # Shared ASCII conversion logic
│   ├── gemini/         # Gemini API client
│   ├── imgproc/        # Image processing utilities
│   └── terminal/       # Terminal size detection
├── Makefile            # Build, test, and run commands
├── version.go          # SemVer version tracking
├── CHANGELOG.md        # Mandatory change log
└── README.md           # Project documentation
```

## Development Commands

### Building
```bash
make build          # Build both binaries
make clean          # Remove build artifacts
```

### Testing
```bash
make test           # Run all unit tests with -race flag
make test-func      # Run functional tests
```

### Running
```bash
make run            # Build and run bananascii
# Or directly:
bananascii "a cat on a keyboard"
png2ascii input.png
```

(note, bananascii should actually generate the ascii output by default as well)

### Code Quality
```bash
make lint           # Run linters (golangci-lint, go vet)
make fmt            # Format with gofmt/goimports
make tidy           # Run go mod tidy
```

### Version Management
```bash
make version        # Display current version
make increment      # increment the version patch version
```

## CLI Interface Design

### bananascii flags
- `--name <name>`: Override auto-generated image name
- `--width <n>`: Target width in characters
- `--height <n>`: Target height in characters
- `--no-frame`: Disable box-drawing frame
- `--invert`: Use traditional ASCII (@ = dark, space = light)
- `--output <path>`: explicitly specify image output filename, instead of attempting to create a summary name
- `--model <string>`: Image model: "pro" (default) or "fast"
- `--project <string>`: GCP project ID (default: gcloud config)
- `--location <string>`: Vertex AI location (default: us-central1)
- `--version` / `-v`: Display version

### png2ascii flags
- `--width <n>`: Target width in characters
- `--height <n>`: Target height in characters
- `--no-frame`: Disable box-drawing frame
- `--invert`: Use traditional ASCII (@ = dark, space = light)
- `--version` / `-v`: Display version

## Critical Development Rules

### CHANGELOG.md is Mandatory
**BEFORE** every commit, update `CHANGELOG.md` with all changes. This is non-negotiable.

### Version Management
- Every code change increments the patch version in `version.go`
- Use Semantic Versioning (MAJOR.MINOR.PATCH)
- Display version via `--version` flag

### Error Handling
- Never write errors/logs to stdout (corrupts ASCII output)
- All diagnostics go to stderr
- Handle Gemini API errors gracefully
- Validate authentication at startup

### Terminal Size Detection
- Detect current terminal dimensions
- Respect aspect ratio when resizing
- Default to terminal bounds if no dimensions specified

## API Integration

### Vertex AI (Gemini)
- Uses `google.golang.org/genai` SDK with `genai.BackendVertexAI`
- Authentication via Application Default Credentials (`gcloud auth application-default login`)
- Auto-detects GCP project from `gcloud config get-value project`
- Default location: `us-central1`
- Default image model: Gemini 3 Pro Image (`gemini-3-pro-image-preview`)
- Fast model: Gemini 2.5 Flash Image (`gemini-2.5-flash-image`)
- Text model (for naming): `gemini-2.5-flash`
- Used for two purposes:
  1. Generate image name (3-4 words) via text generation
  2. Generate the actual image via `ResponseModalities: []string{"IMAGE"}`
- Handle API rate limits and errors gracefully

## Testing Strategy

### Unit Tests
- Test ASCII conversion algorithm with known inputs
- Test greyscale conversion accuracy
- Test character density mapping
- Mock Gemini API calls

### Functional Tests
- End-to-end test with real/mock images
- Verify frame rendering
- Test dimension calculations
- Validate terminal size detection

## Go Language Guidelines

See `AGENTS.md` for comprehensive Go development standards including:
- Code style and formatting
- Error handling patterns
- Testing requirements
- Dependency management
- Package organization

Key points specific to this project:
- Use Go 1.21+ features
- Minimize external dependencies
- Prefer standard library (especially for image processing)
- Use `internal/` packages for shared code
- Keep `cmd/` packages minimal
