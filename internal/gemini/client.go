// Package gemini provides the Vertex AI Gemini client for image generation.
package gemini

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"google.golang.org/genai"
)

const (
	// DefaultLocation is the default Vertex AI location.
	DefaultLocation = "us-central1"
	// DefaultTextModel is the model used for text generation (image naming).
	DefaultTextModel = "gemini-2.5-flash"
	// DefaultImageModel is the default model for image generation.
	DefaultImageModel = "gemini-2.5-flash-image"
)

// Config holds configuration for the Gemini client.
type Config struct {
	ProjectID  string
	Location   string
	ImageModel string
}

// Client handles interactions with the Vertex AI Gemini API.
type Client struct {
	client     *genai.Client
	imageModel string
}

// ImageRequest contains parameters for image generation.
type ImageRequest struct {
	Prompt      string
	AspectRatio string // "1:1", "16:9", "9:16", "4:3", "3:4"
}

// ImageResponse contains the generated image data.
type ImageResponse struct {
	ImageData []byte
	MimeType  string
}

// NewClient creates a new Vertex AI Gemini client.
// Authentication is handled via Application Default Credentials
// (run: gcloud auth application-default login).
func NewClient(ctx context.Context, cfg Config) (*Client, error) {
	if cfg.ProjectID == "" {
		projectID, err := getDefaultProject()
		if err != nil {
			return nil, fmt.Errorf("no project ID specified and failed to get default: %w", err)
		}
		cfg.ProjectID = projectID
	}

	if cfg.Location == "" {
		cfg.Location = DefaultLocation
	}

	if cfg.ImageModel == "" {
		cfg.ImageModel = DefaultImageModel
	}

	// Map shorthand names to full model names
	switch cfg.ImageModel {
	case "pro":
		cfg.ImageModel = "gemini-3-pro-image-preview"
	case "fast", "flash", "default":
		cfg.ImageModel = "gemini-2.5-flash-image"
	}

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		Project:  cfg.ProjectID,
		Location: cfg.Location,
		Backend:  genai.BackendVertexAI,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}

	return &Client{
		client:     client,
		imageModel: cfg.ImageModel,
	}, nil
}

// Close is a no-op for the genai client (no explicit close needed).
func (c *Client) Close() error {
	return nil
}

// GenerateImageName generates a 3-4 word descriptive name for an image based on the prompt.
func (c *Client) GenerateImageName(ctx context.Context, prompt string) (string, error) {
	namePrompt := fmt.Sprintf("Generate a 3-4 word descriptive filename (no spaces, use hyphens) for an image with this prompt: %s. Return only the filename, no extension, no punctuation.", prompt)

	resp, err := c.client.Models.GenerateContent(ctx, DefaultTextModel,
		[]*genai.Content{{Role: "user", Parts: []*genai.Part{{Text: namePrompt}}}},
		nil,
	)
	if err != nil {
		return "", fmt.Errorf("failed to generate image name: %w", err)
	}

	text, err := extractText(resp)
	if err != nil {
		return "", fmt.Errorf("failed to extract name from response: %w", err)
	}

	return cleanName(text), nil
}

// GenerateImage generates an image using the Gemini API.
func (c *Client) GenerateImage(ctx context.Context, req ImageRequest) (*ImageResponse, error) {
	if req.Prompt == "" {
		return nil, fmt.Errorf("prompt is required")
	}

	config := &genai.GenerateContentConfig{
		ResponseModalities: []string{"IMAGE"},
	}

	resp, err := c.client.Models.GenerateContent(ctx, c.imageModel,
		[]*genai.Content{{Role: "user", Parts: []*genai.Part{{Text: req.Prompt}}}},
		config,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to generate image: %w", err)
	}

	imageData, mimeType, err := extractImage(resp)
	if err != nil {
		return nil, fmt.Errorf("failed to extract image from response: %w", err)
	}

	return &ImageResponse{
		ImageData: imageData,
		MimeType:  mimeType,
	}, nil
}

// extractText extracts text content from a Gemini API response.
func extractText(resp *genai.GenerateContentResponse) (string, error) {
	if resp == nil || len(resp.Candidates) == 0 {
		return "", fmt.Errorf("no candidates in response")
	}

	candidate := resp.Candidates[0]
	if candidate.Content == nil || len(candidate.Content.Parts) == 0 {
		return "", fmt.Errorf("no parts in response")
	}

	for _, part := range candidate.Content.Parts {
		if part.Text != "" {
			return part.Text, nil
		}
	}

	return "", fmt.Errorf("no text found in response")
}

// extractImage extracts image data from a Gemini API response.
func extractImage(resp *genai.GenerateContentResponse) ([]byte, string, error) {
	if resp == nil || len(resp.Candidates) == 0 {
		return nil, "", fmt.Errorf("no candidates in response")
	}

	candidate := resp.Candidates[0]
	if candidate.Content == nil || len(candidate.Content.Parts) == 0 {
		return nil, "", fmt.Errorf("no parts in response")
	}

	for _, part := range candidate.Content.Parts {
		if part.InlineData != nil {
			return part.InlineData.Data, part.InlineData.MIMEType, nil
		}
	}

	return nil, "", fmt.Errorf("no image data found in response")
}

// cleanName sanitizes a generated name for use as a filename.
func cleanName(text string) string {
	name := strings.TrimSpace(text)
	name = strings.ReplaceAll(name, " ", "-")
	name = strings.ReplaceAll(name, "_", "-")
	name = strings.ToLower(name)

	// Remove any non-alphanumeric characters except hyphens
	var cleaned strings.Builder
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			cleaned.WriteRune(r)
		}
	}
	name = cleaned.String()

	// Remove consecutive hyphens
	for strings.Contains(name, "--") {
		name = strings.ReplaceAll(name, "--", "-")
	}

	// Trim hyphens from start and end
	name = strings.Trim(name, "-")

	if name == "" {
		name = "generated-image"
	}

	return name
}

// getDefaultProject gets the default GCP project from gcloud config.
func getDefaultProject() (string, error) {
	cmd := exec.Command("gcloud", "config", "get-value", "project")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get default project: %w (ensure gcloud is installed and configured)", err)
	}

	project := strings.TrimSpace(string(output))
	if project == "" {
		return "", fmt.Errorf("no default project set (run: gcloud config set project PROJECT_ID)")
	}

	return project, nil
}
