# bananascii

A CLI tool that generates images using Google Gemini's "Nano Banana" image generation API and converts them to ASCII art.

## Features

- 🎨 **Image Generation**: Generate images from text prompts using Gemini 3 Pro Image or 2.5 Flash Image
- 🖼️ **ASCII Conversion**: Convert any image to ASCII art with customizable dimensions
- 🖥️ **Terminal-Aware**: Automatically detects terminal size for optimal output
- 🎭 **Dual Modes**: Traditional ASCII art (@ = dark) or inverse style (@ = light)
- 📦 **Frame Support**: Optional box-drawing frame around ASCII art
- 💾 **Image Storage**: Automatically saves generated images with smart naming

## Installation

### Prerequisites

- Go 1.21 or higher
- [Google Cloud SDK](https://cloud.google.com/sdk/docs/install) (`gcloud` CLI)
- A Google Cloud project with Vertex AI API enabled

### Build from Source

```bash
git clone <repository-url>
cd bananascii
make build
```

Binaries will be in the `./bin/` directory.

### Install to PATH

```bash
make install
```

This installs `bananascii` and `png2ascii` to `$GOPATH/bin`.

## Authentication Setup (Vertex AI)

This tool uses **Google Cloud Vertex AI** with Application Default Credentials. No API keys needed - just authenticate with `gcloud`.

### Step 1: Install Google Cloud SDK

If you don't have `gcloud` installed:

**Linux/WSL:**
```bash
curl https://sdk.cloud.google.com | bash
exec -l $SHELL
```

**macOS:**
```bash
brew install google-cloud-sdk
```

**Windows:**
Download the installer from [https://cloud.google.com/sdk/docs/install](https://cloud.google.com/sdk/docs/install)

### Step 2: Authenticate

```bash
gcloud auth application-default login
```

This opens a browser to sign in with your Google account. Credentials are stored locally at `~/.config/gcloud/application_default_credentials.json` and used automatically.

### Step 3: Set Your Project

```bash
gcloud config set project YOUR_PROJECT_ID
```

To find your project ID, visit [https://console.cloud.google.com/](https://console.cloud.google.com/) or run:
```bash
gcloud projects list
```

### Step 4: Enable the Vertex AI API

```bash
gcloud services enable aiplatform.googleapis.com
```

Or enable it via the Cloud Console at [https://console.cloud.google.com/apis/library/aiplatform.googleapis.com](https://console.cloud.google.com/apis/library/aiplatform.googleapis.com).

### Step 5: Verify Setup

```bash
# Check you're authenticated
gcloud auth application-default print-access-token > /dev/null && echo "Auth OK"

# Check your project is set
gcloud config get-value project
```

### Troubleshooting

**"no default project set":**
```bash
gcloud config set project YOUR_PROJECT_ID
```

**"failed to get default project":**
Ensure `gcloud` is installed and on your PATH:
```bash
which gcloud
gcloud --version
```

**"failed to create Gemini client":**
- Ensure you've run `gcloud auth application-default login`
- Ensure Vertex AI API is enabled: `gcloud services enable aiplatform.googleapis.com`
- Check your project has billing enabled

**Permission errors:**
- Ensure your Google account has the "Vertex AI User" role (or broader) on the project
- Grant it via: `gcloud projects add-iam-policy-binding PROJECT_ID --member=user:YOUR_EMAIL --role=roles/aiplatform.user`

## Usage

### bananascii - Generate and Convert

Generate an image from a prompt and convert it to ASCII:

```bash
bananascii "a cat on a keyboard"
```

#### Options

```
--name <string>         Override auto-generated image name
--width <int>           Target width in characters (default: terminal width)
--height <int>          Target height in characters (default: terminal height)
--no-frame              Disable box-drawing frame
--invert                Use traditional ASCII (@ = dark, space = light)
--output <path>         Explicitly specify image output filename
--model <string>        Image model: "pro" (default) or "fast"
--project <string>      GCP project ID (default: gcloud config)
--location <string>     Vertex AI location (default: us-central1)
--version, -v           Display version
--help, -h              Display help
```

#### Examples

```bash
# Basic usage
bananascii "sunset over mountains"

# Custom dimensions
bananascii "robot playing chess" --width 100 --height 50

# Save with specific filename
bananascii "abstract art" --output my-art.png

# Use fast model (cheaper, faster)
bananascii "quick sketch" --model fast

# Traditional ASCII art style
bananascii "landscape" --invert

# No frame
bananascii "minimalist design" --no-frame
```

### png2ascii - Convert Existing Images

Convert an existing image to ASCII:

```bash
png2ascii image.png
```

#### Options

```
--width <int>           Target width in characters (default: terminal width)
--height <int>          Target height in characters (default: terminal height)
--no-frame              Disable box-drawing frame
--invert                Use traditional ASCII (@ = dark, space = light)
--version, -v           Display version
--help, -h              Display help
```

#### Examples

```bash
# Basic usage
png2ascii photo.jpg

# Custom dimensions
png2ascii image.png --width 80 --height 60

# Traditional ASCII art
png2ascii picture.png --invert

# No frame
png2ascii art.png --no-frame
```

## Configuration

### Authentication

Uses Google Cloud Application Default Credentials. No environment variables needed for auth:
```bash
gcloud auth application-default login
gcloud config set project YOUR_PROJECT_ID
```

### Environment Variables

- `COLUMNS` - Override terminal width detection
- `LINES` - Override terminal height detection

### API Models

#### Gemini 3 Pro Image (default)
- Model: `gemini-3-pro-image-preview`
- Higher quality, better prompt following
- Cost: ~$0.13-$0.24 per image
- Use: `--model pro` or default

#### Gemini 2.5 Flash Image
- Model: `gemini-2.5-flash-image`
- Faster generation, lower cost
- Cost: ~$0.04 per image
- Use: `--model fast`

## ASCII Art Modes

### Default Mode (Inverse)
Character density: `' .:-=+*#%@'` where:
- Space ` ` = dark/black pixels
- `@` = bright/white pixels

This creates a "negative" or "inverse" effect.

### Inverted Mode (Traditional)
Use `--invert` flag for traditional ASCII art where:
- Space ` ` = bright/white pixels (background)
- `@` = dark/black pixels (foreground)

This is the conventional ASCII art style.

## Architecture

The project follows a clean architecture with shared internal packages:

```
bananascii/
├── cmd/
│   ├── bananascii/     # Main CLI tool
│   └── png2ascii/      # Standalone converter
├── internal/
│   ├── ascii/          # ASCII conversion logic (shared)
│   ├── gemini/         # Gemini API client
│   ├── imgproc/        # Image processing utilities
│   └── terminal/       # Terminal size detection
└── test/               # Test utilities and data
```

## Development

### Prerequisites

- Go 1.21+
- Make

### Building

```bash
make build          # Build both binaries
make test           # Run unit tests
make test-func      # Run functional tests
make lint           # Run linters
make fmt            # Format code
make tidy           # Clean up dependencies
```

### Testing

```bash
# Unit tests with race detection
make test

# Functional tests
make build
make test-func

# Test specific package
go test -v ./internal/ascii
```

### Version Management

```bash
# Display current version
make version

# Increment patch version
make increment
```

## Output Behavior

- **stdout**: ASCII art only (can be piped or redirected)
- **stderr**: All progress messages, errors, and warnings

This allows you to pipe the ASCII art to files or other commands:

```bash
bananascii "cat" > output.txt
bananascii "landscape" | less
```

## Troubleshooting

### Terminal Size Detection Fails

If terminal size detection fails, the tool falls back to 80x24. You can override with:

```bash
export COLUMNS=100
export LINES=50
bananascii "your prompt"
```

Or specify dimensions directly:

```bash
bananascii "your prompt" --width 100 --height 50
```

### Image Generation Fails

- Verify authentication: `gcloud auth application-default print-access-token > /dev/null && echo "Auth OK"`
- Check project is set: `gcloud config get-value project`
- Verify Vertex AI API is enabled: `gcloud services enable aiplatform.googleapis.com`
- Verify internet connection
- Try the fast model: `--model fast`

## Contributing

1. Read `AGENTS.md` for coding guidelines
2. Follow the DRY principle - shared logic goes in `internal/`
3. Write tests for new functionality
4. Update `CHANGELOG.md` before committing
5. Run `make fmt && make lint && make test` before submitting

## License

[Add your license here]

## Credits

- Built with Google Gemini API
- ASCII art conversion inspired by classic terminal art tools
- Part of the "Nano Banana" generation

## Changelog

See [CHANGELOG.md](CHANGELOG.md) for version history and changes.
