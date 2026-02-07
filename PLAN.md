# bananascii Implementation Plan

## Overview
Implementation plan for bananascii - a tool that generates images using Google Gemini 3 Pro Image API and converts them to ASCII art.

## Project Components

### 1. Project Structure
```
bananascii/
├── cmd/
│   ├── bananascii/
│   │   └── main.go              # Main CLI tool (generate + convert)
│   └── png2ascii/
│       └── main.go              # Standalone image-to-ASCII converter
├── internal/
│   ├── ascii/
│   │   ├── converter.go         # Core ASCII conversion logic
│   │   ├── converter_test.go
│   │   └── frame.go             # Frame rendering logic
│   ├── gemini/
│   │   ├── client.go            # Gemini API client
│   │   ├── client_test.go
│   │   ├── image.go             # Image generation
│   │   └── naming.go            # Image naming via text generation
│   ├── imgproc/
│   │   ├── process.go           # Image processing (resize, greyscale)
│   │   ├── process_test.go
│   │   └── loader.go            # Image loading utilities
│   └── terminal/
│       ├── size.go              # Terminal dimension detection
│       └── size_test.go
├── Makefile
├── go.mod
├── go.sum
├── version.go
├── CHANGELOG.md
├── README.md
├── CLAUDE.md                    # Already exists
└── AGENTS.md                    # Already exists
```

### 2. Core Package Specifications

#### internal/ascii/
**Purpose:** Shared ASCII conversion logic (DRY principle)

**Key Types:**
```go
type Config struct {
    Width      int
    Height     int
    Invert     bool  // true = traditional (@ is dark), false = inverse (@ is light)
    AddFrame   bool
}

type Converter struct {
    config Config
}
```

**Key Functions:**
- `NewConverter(config Config) *Converter`
- `Convert(img image.Image) (string, error)` - Main conversion function
- `imageToGreyscale(img image.Image) *image.Gray`
- `pixelToChar(brightness uint8, invert bool) rune`
- Character density: `' .:-=+*#%@'`
  - Default (invert=false): ' ' = dark, '@' = light
  - Inverted (invert=true): ' ' = light, '@' = dark

**Frame Logic:**
- Frame characters: `═ ║ ╔ ╗ ╚ ╝`
- Calculate frame around ASCII content
- Return complete framed output as string

#### internal/gemini/
**Purpose:** Gemini API integration

**Configuration:**
- API Key from `GEMINI_API_KEY` environment variable
- Base URL: `https://generativelanguage.googleapis.com/v1beta`

**Models:**
- Image generation: `gemini-3-pro-image-preview` (default)
- Image generation (fast): `gemini-2.5-flash-image` (CLI override)
- Text generation (naming): `gemini-2.0-flash`

**Key Types:**
```go
type Client struct {
    apiKey     string
    httpClient *http.Client
    imageModel string  // Configurable image model
}

type ImageRequest struct {
    Prompt     string
    AspectRatio string  // "1:1", "16:9", "9:16", "4:3", "3:4"
}

type ImageResponse struct {
    ImageData []byte  // PNG image data
    MimeType  string
}
```

**Key Functions:**
- `NewClient(apiKey string, imageModel string) (*Client, error)`
- `GenerateImageName(prompt string) (string, error)` - Generate 3-4 word name
- `GenerateImage(req ImageRequest) (*ImageResponse, error)` - Generate image
- Error handling for API rate limits, invalid keys, etc.

**API Endpoints:**
- Text: `POST /models/{model}:generateContent`
- Image: `POST /models/{model}:generateContent` with generation config

#### internal/imgproc/
**Purpose:** Image processing utilities

**Key Functions:**
- `Load(filepath string) (image.Image, error)` - Load PNG/JPEG
- `Resize(img image.Image, width, height int, maintainAspect bool) image.Image`
  - Use standard library `image/draw` or `golang.org/x/image/draw`
  - Maintain aspect ratio by default
- `ToGreyscale(img image.Image) *image.Gray`
- `SavePNG(img image.Image, filepath string) error`

**Resize Logic:**
- Calculate target dimensions respecting aspect ratio
- If only width specified, calculate height
- If only height specified, calculate width
- If both specified and maintainAspect=false, use exact dimensions

#### internal/terminal/
**Purpose:** Terminal dimension detection

**Key Functions:**
- `GetSize() (width, height int, err error)`
  - Use `golang.org/x/term` or `golang.org/x/sys/unix`
  - Detect current terminal dimensions
  - Return error if not a TTY
- `IsTTY() bool` - Check if stdout is a terminal

**Fallback:**
- Default to 80x24 if detection fails
- Allow environment variables: `COLUMNS`, `LINES`

### 3. CLI Specifications

#### cmd/bananascii/main.go

**Flags:**
```
--name <string>         Override auto-generated image name
--width <int>           Target width in characters (default: terminal width)
--height <int>          Target height in characters (default: terminal height)
--no-frame              Disable box-drawing frame
--invert                Use traditional ASCII (@ = dark)
--output <path>         Save generated image file to path
--model <string>        Image model: "pro" (default) or "flash"
--version, -v           Display version
--help, -h              Display help
```

**Positional Arguments:**
```
bananascii <prompt>     Prompt for image generation (required)
```

**Workflow:**
1. Parse CLI flags
2. Validate GEMINI_API_KEY environment variable
3. Determine image model (pro or flash)
4. Create Gemini client
5. Generate image name (if --name not provided)
   - Use Gemini text API to create 3-4 word name
   - Sanitize for filesystem (replace spaces, special chars)
6. Generate image via Gemini
7. If --output specified, save image to that path, else save to `<name>.png`
8. Load generated image
9. Get terminal dimensions (if width/height not specified)
10. Resize image to target dimensions
11. Convert to ASCII with frame (unless --no-frame)
12. Output ASCII to stdout

**Error Handling:**
- All errors/warnings/info to stderr
- Only ASCII output to stdout
- Exit codes: 0 = success, 1 = error

**Example Usage:**
```bash
bananascii "a cat on a keyboard"
bananascii "sunset over mountains" --width 100 --invert
bananascii "robot playing chess" --name robot-chess --no-frame
bananascii "abstract art" --model flash --output myart.png
```

#### cmd/png2ascii/main.go

**Flags:**
```
--width <int>           Target width in characters (default: terminal width)
--height <int>          Target height in characters (default: terminal height)
--no-frame              Disable box-drawing frame
--invert                Use traditional ASCII (@ = dark)
--version, -v           Display version
--help, -h              Display help
```

**Positional Arguments:**
```
png2ascii <image-file>  Path to image file (required)
```

**Workflow:**
1. Parse CLI flags
2. Validate input file exists
3. Load image from file
4. Get terminal dimensions (if width/height not specified)
5. Resize image to target dimensions
6. Convert to ASCII with frame (unless --no-frame)
7. Output ASCII to stdout

**Error Handling:**
- All errors/warnings/info to stderr
- Only ASCII output to stdout
- Exit codes: 0 = success, 1 = error

**Example Usage:**
```bash
png2ascii image.png
png2ascii photo.jpg --width 80 --height 60 --invert
png2ascii art.png --no-frame
```

### 4. Implementation Order

**Phase 1: Foundation**
1. Create project structure (directories)
2. Initialize `go.mod`
3. Create `version.go` with version "0.1.0"
4. Create initial `CHANGELOG.md`

**Phase 2: Core Packages (DRY - implement once)**
5. Implement `internal/terminal/` - Terminal size detection
6. Implement `internal/imgproc/` - Image processing
7. Implement `internal/ascii/` - ASCII conversion with frame
8. Write unit tests for core packages

**Phase 3: Gemini Integration**
9. Implement `internal/gemini/` - Gemini API client
10. Test with real API (or mock for unit tests)

**Phase 4: CLI Tools (thin wrappers)**
11. Implement `cmd/png2ascii/` - Standalone converter
12. Test png2ascii with sample images
13. Implement `cmd/bananascii/` - Main tool
14. Test bananascii end-to-end

**Phase 5: Build Infrastructure**
15. Create `Makefile` with all targets
16. Add functional tests
17. Create `README.md`

**Phase 6: Polish**
18. Run `go fmt`, `go vet`, linters
19. Update `CHANGELOG.md`
20. Final testing

### 5. Testing Strategy

#### Unit Tests
- `internal/ascii/converter_test.go`
  - Test character mapping (inverted and normal)
  - Test frame rendering
  - Test greyscale conversion
  - Table-driven tests with known inputs/outputs

- `internal/imgproc/process_test.go`
  - Test resize with aspect ratio
  - Test greyscale conversion
  - Test image loading

- `internal/terminal/size_test.go`
  - Test terminal detection (mock TTY)
  - Test fallback behavior

- `internal/gemini/client_test.go`
  - Mock HTTP responses
  - Test error handling
  - Test image name generation
  - Test image generation

#### Functional Tests
- Create `test/` directory with sample images
- End-to-end test: generate image → convert → verify output
- Test with various dimensions
- Test frame rendering
- Test invert mode

#### Test Coverage Goal
- Aim for >80% coverage on core packages
- Run with `-race` flag to detect race conditions

### 6. Makefile Targets

```makefile
.PHONY: help build test test-func run clean lint fmt tidy version increment install

# Default target
help:                  # Show this help
build:                 # Build both binaries
test:                  # Run unit tests with -race
test-func:             # Run functional tests
run:                   # Build and run bananascii (requires PROMPT var)
clean:                 # Remove build artifacts
lint:                  # Run golangci-lint and go vet
fmt:                   # Format code with gofmt/goimports
tidy:                  # Run go mod tidy
version:               # Display current version
increment:             # Increment patch version in version.go
install:               # Install binaries to $GOPATH/bin
```

**Build Targets:**
```makefile
build:
	go build -o bin/bananascii ./cmd/bananascii
	go build -o bin/png2ascii ./cmd/png2ascii
```

### 7. Dependencies

**Standard Library (preferred):**
- `image` - Image manipulation
- `image/color` - Color operations
- `image/draw` - Drawing operations
- `image/png` - PNG encoding/decoding
- `image/jpeg` - JPEG decoding
- `net/http` - HTTP client
- `encoding/json` - JSON parsing
- `flag` - CLI flag parsing
- `os` - File operations, environment variables
- `fmt` - Formatting, errors
- `io` - I/O operations

**Third-party (minimal):**
- `golang.org/x/term` - Terminal dimension detection
- `golang.org/x/image/draw` - Better image resizing (if needed)

**Optional (for testing):**
- `github.com/stretchr/testify` - Assertions (if it improves readability)

### 8. Configuration & Environment

**Required Environment Variables:**
- `GEMINI_API_KEY` - Google Gemini API key (required for bananascii)

**Optional Environment Variables:**
- `COLUMNS` - Override terminal width detection
- `LINES` - Override terminal height detection

### 9. Character Density Mapping

**Character Set:** `' .:-=+*#%@'` (11 characters, indices 0-10)

**Mapping Logic:**
```go
const chars = " .:-=+*#%@"

func pixelToChar(brightness uint8, invert bool) rune {
    // brightness: 0 (black) to 255 (white)
    // Map to char index: 0-10

    index := int(brightness) * len(chars) / 256
    if index >= len(chars) {
        index = len(chars) - 1
    }

    if invert {
        // Traditional: bright = space, dark = @
        index = len(chars) - 1 - index
    }
    // else: Default: bright = @, dark = space

    return rune(chars[index])
}
```

### 10. Frame Rendering

**Frame Characters:**
- Top-left: `╔`
- Top-right: `╗`
- Bottom-left: `╚`
- Bottom-right: `╝`
- Horizontal: `═`
- Vertical: `║`

**Frame Logic:**
```
╔═══════════╗
║ ASCII ART ║
║   HERE    ║
╚═══════════╝
```

**Implementation:**
- Add 2 characters to width (left + right borders)
- Add 2 lines to height (top + bottom borders)
- Build frame around existing ASCII content

### 11. Error Messages & Logging

**All output to stderr except final ASCII:**
- Progress messages: "Generating image name..." (optional, for UX)
- Errors: "Error: failed to generate image: ..."
- Warnings: "Warning: terminal size detection failed, using default 80x24"
- Info: "Image saved to: cat-keyboard.png"

**Only stdout:**
- Final ASCII art output (no prefixes, no newlines before/after)

### 12. Version Management

**version.go:**
```go
package main

// Version is the current semantic version of the application
const Version = "0.1.0"
```

**Update Strategy:**
- Patch version incremented with every code change
- Minor version for new features
- Major version for breaking changes

**Display:**
```bash
$ bananascii --version
bananascii v0.1.0
$ png2ascii --version
png2ascii v0.1.0
```

### 13. Documentation Requirements

**README.md must include:**
- Project description
- Installation instructions
- Usage examples for both tools
- CLI flag documentation
- Environment variable requirements
- ASCII art examples (screenshots as comments)
- Gemini API setup instructions
- Contributing guidelines
- License

**CHANGELOG.md format:**
```markdown
# Changelog

## [0.1.0] - 2026-02-07
### Added
- Initial implementation of bananascii tool
- Initial implementation of png2ascii tool
- Gemini 3 Pro Image integration
- ASCII conversion with configurable invert mode
- Box-drawing frame support
- Terminal size auto-detection
```

### 14. API Integration Details

**Gemini 3 Pro Image API:**
- Endpoint: `POST https://generativelanguage.googleapis.com/v1beta/models/gemini-3-pro-image-preview:generateContent`
- Authentication: `x-goog-api-key: <API_KEY>` header
- Request body:
```json
{
  "contents": [{
    "parts": [{
      "text": "prompt here"
    }]
  }],
  "generationConfig": {
    "responseModalities": ["image"],
    "aspectRatio": "1:1"
  }
}
```
- Response contains base64-encoded image data

**Gemini Text API (for naming):**
- Endpoint: `POST https://generativelanguage.googleapis.com/v1beta/models/gemini-2.0-flash:generateContent`
- Prompt: "Generate a 3-4 word descriptive name for an image with this prompt: {prompt}. Return only the name, no punctuation."

### 15. Success Criteria

**Project is complete when:**
- ✅ Both CLI tools compile and run
- ✅ All unit tests pass with `-race` flag
- ✅ Functional tests pass
- ✅ Makefile has all required targets
- ✅ CHANGELOG.md is updated
- ✅ README.md is comprehensive
- ✅ Code passes `go fmt` and `go vet`
- ✅ DRY principle maintained (no duplicated logic)
- ✅ All errors go to stderr, only ASCII to stdout
- ✅ Terminal size detection works
- ✅ Frame rendering works correctly
- ✅ Both normal and inverted modes work
- ✅ Gemini API integration works
- ✅ Version display works

### 16. Notes & Considerations

**Image Caching:**
- Generated images are saved to disk by default
- Filename based on generated/provided name
- No explicit cache management needed for v0.1.0

**Aspect Ratio:**
- Default to square (1:1) for simplicity
- Could add `--aspect-ratio` flag in future versions

**Color:**
- ASCII output is monochrome only
- Future: could support ANSI color codes

**Performance:**
- Image generation is the bottleneck (API call)
- ASCII conversion should be fast (<1s for typical images)
- No optimization needed for v0.1.0

**Security:**
- API key from environment (never hardcoded)
- Validate/sanitize user input for filenames
- No shell command execution

**Cross-platform:**
- Should work on Linux, macOS, Windows
- Terminal detection may need platform-specific code
- Use `filepath.Join()` for path construction
