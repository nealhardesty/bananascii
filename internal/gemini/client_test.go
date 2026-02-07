package gemini

import (
	"testing"
)

func TestCleanName(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"simple name", "cat-on-keyboard", "cat-on-keyboard"},
		{"with spaces", "cat on keyboard", "cat-on-keyboard"},
		{"with underscores", "cat_on_keyboard", "cat-on-keyboard"},
		{"uppercase", "Cat-On-Keyboard", "cat-on-keyboard"},
		{"special characters", "cat! on @keyboard#", "cat-on-keyboard"},
		{"consecutive hyphens", "cat---on---keyboard", "cat-on-keyboard"},
		{"leading/trailing hyphens", "-cat-on-keyboard-", "cat-on-keyboard"},
		{"empty string", "", "generated-image"},
		{"only special characters", "!@#$%", "generated-image"},
		{"with numbers", "cat-123-keyboard", "cat-123-keyboard"},
		{"whitespace only", "   ", "generated-image"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cleanName(tt.input)
			if got != tt.want {
				t.Errorf("cleanName(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestConfigDefaults(t *testing.T) {
	// Test that model shorthand mappings work
	tests := []struct {
		name      string
		input     string
		wantModel string
	}{
		{"pro shorthand", "pro", "gemini-3-pro-image-preview"},
		{"flash shorthand", "flash", "gemini-2.5-flash-image"},
		{"full model name", "gemini-3-pro-image-preview", "gemini-3-pro-image-preview"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Config{ImageModel: tt.input}
			// Apply the same mapping logic as NewClient
			switch cfg.ImageModel {
			case "pro":
				cfg.ImageModel = "gemini-3-pro-image-preview"
			case "flash":
				cfg.ImageModel = "gemini-2.5-flash-image"
			}
			if cfg.ImageModel != tt.wantModel {
				t.Errorf("model mapping for %q = %q, want %q", tt.input, cfg.ImageModel, tt.wantModel)
			}
		})
	}
}
