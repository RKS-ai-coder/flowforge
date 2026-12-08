package config

import (
	"testing"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name        string
		port        string
		environment string
		wantPort    string
		wantEnv     string
		wantErr     bool
	}{
		{
			name:     "default configuration",
			wantPort: ":8080",
			wantEnv:  "development",
		},
		{
			name:        "custom configuration",
			port:        "9000",
			environment: "production",
			wantPort:    ":9000",
			wantEnv:     "production",
		},
		{
			name:    "invalid port",
			port:    "hello",
			wantErr: true,
		},
		{
			name:    "port out of range",
			port:    "70000",
			wantErr: true,
		},
		{
			name:    "zero port",
			port:    "0",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("PORT", tt.port)
			t.Setenv("APP_ENV", tt.environment)

			got, err := Load()

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got.Port != tt.wantPort {
				t.Errorf("Port = %q, want %q", got.Port, tt.wantPort)
			}

			if got.Environment != tt.wantEnv {
				t.Errorf("Environment = %q, want %q",
					got.Environment, tt.wantEnv)
			}
		})
	}
}
