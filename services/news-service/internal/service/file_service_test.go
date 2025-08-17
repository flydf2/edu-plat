package service

import (
	"testing"
)

func TestGenerateFileURL(t *testing.T) {
	tests := []struct {
		name     string
		domain   string
		filePath string
		expected string
	}{
		{
			name:     "标准路径",
			domain:   "http://localhost:8088",
			filePath: "/uploads/123e4567-e89b-12d3-a456-426614174000.jpg",
			expected: "http://localhost:8088/uploads/123e4567-e89b-12d3-a456-426614174000.jpg",
		},
		{
			name:     "域名带斜杠",
			domain:   "http://localhost:8088/",
			filePath: "/uploads/test.txt",
			expected: "http://localhost:8088/uploads/test.txt",
		},
		{
			name:     "生产域名",
			domain:   "https://files.example.com",
			filePath: "/uploads/document.pdf",
			expected: "https://files.example.com/uploads/document.pdf",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &fileService{
				domain:     tt.domain,
				storageDir: "/uploads",
			}

			result := service.GenerateFileURL(tt.filePath)
			if result != tt.expected {
				t.Errorf("GenerateFileURL() = %v, want %v", result, tt.expected)
			}
		})
	}
}