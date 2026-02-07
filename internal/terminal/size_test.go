package terminal

import (
	"os"
	"testing"
)

func TestGetSize(t *testing.T) {
	tests := []struct {
		name        string
		envCols     string
		envLines    string
		wantMinW    int
		wantMinH    int
		expectError bool
	}{
		{
			name:     "default fallback",
			envCols:  "",
			envLines: "",
			wantMinW: 80,
			wantMinH: 24,
		},
		{
			name:     "environment variables set",
			envCols:  "100",
			envLines: "50",
			wantMinW: 100,
			wantMinH: 50,
		},
		{
			name:     "partial environment variables",
			envCols:  "120",
			envLines: "",
			wantMinW: 120,
			wantMinH: 24,
		},
		{
			name:     "invalid environment variables ignored",
			envCols:  "invalid",
			envLines: "-10",
			wantMinW: 80,
			wantMinH: 24,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set environment variables
			if tt.envCols != "" {
				os.Setenv("COLUMNS", tt.envCols)
				defer os.Unsetenv("COLUMNS")
			}
			if tt.envLines != "" {
				os.Setenv("LINES", tt.envLines)
				defer os.Unsetenv("LINES")
			}

			width, height, err := GetSize()

			if tt.expectError && err == nil {
				t.Errorf("GetSize() expected error, got nil")
			}
			if !tt.expectError && err != nil {
				t.Errorf("GetSize() unexpected error: %v", err)
			}

			// Check minimum dimensions (may be larger if actual terminal is larger)
			if width < tt.wantMinW {
				t.Errorf("GetSize() width = %d, want at least %d", width, tt.wantMinW)
			}
			if height < tt.wantMinH {
				t.Errorf("GetSize() height = %d, want at least %d", height, tt.wantMinH)
			}

			// Dimensions should be positive
			if width <= 0 {
				t.Errorf("GetSize() width = %d, want > 0", width)
			}
			if height <= 0 {
				t.Errorf("GetSize() height = %d, want > 0", height)
			}
		})
	}
}

func TestIsTTY(t *testing.T) {
	// Just test that it doesn't crash
	// Actual result depends on how tests are run
	result := IsTTY()
	t.Logf("IsTTY() = %v", result)
}
