# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]
### Changed
- **Switched from Google AI Studio API to Vertex AI:**
  - Uses `google.golang.org/genai` SDK (replaces deprecated `cloud.google.com/go/vertexai/genai`)
  - Authentication via Application Default Credentials (`gcloud auth application-default login`)
  - Auto-detects GCP project from `gcloud config get-value project`
  - No API key or environment variables needed for auth
  - Added `--project` and `--location` CLI flags for override
  - Default location: `us-central1`
- Updated README.md with Vertex AI authentication setup (replaced API key instructions)
- Removed `GEMINI_API_KEY` dependency entirely

## [0.1.0] - 2026-02-07
### Added
- Initial project structure and foundation
- Go module initialization with dependencies (golang.org/x/term)
- Version tracking (version.go with v0.1.0)
- Project planning documentation (PLAN.md)
- Development guidelines (CLAUDE.md, AGENTS.md)
- Complete internal packages:
  - `internal/terminal`: Terminal size detection with environment variable fallback
  - `internal/imgproc`: Image loading, resizing, greyscale conversion, and saving
  - `internal/ascii`: ASCII art conversion with configurable character mapping and box-drawing frames
  - `internal/gemini`: Gemini API client for image generation and naming
- CLI tools:
  - `bananascii`: Generate images via Gemini 3 Pro Image/2.5 Flash Image and convert to ASCII
  - `png2ascii`: Convert existing images to ASCII art
- CLI features:
  - Terminal dimension auto-detection
  - Customizable width and height
  - Two ASCII modes: default (inverse) and traditional (--invert flag)
  - Optional box-drawing frames (--no-frame to disable)
  - Model selection (--model pro/fast) with Gemini 3 Pro Image as default
  - Custom image naming (--name flag)
  - Custom output paths (--output flag)
  - Version display (--version/-v flags)
- Comprehensive test suite:
  - Unit tests for all internal packages
  - Race detection enabled
  - Table-driven test patterns
  - Mock HTTP server for Gemini API tests
- Build infrastructure:
  - Makefile with targets: build, test, test-func, run, clean, lint, fmt, tidy, version, increment, install
  - Test image generation utility
  - Binary output to bin/ directory
- Documentation:
  - Comprehensive README.md with installation, usage, and examples
  - CHANGELOG.md for version tracking
  - Detailed architecture documentation
  - API integration guides
