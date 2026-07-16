package api

import (
	"testing"
)

func TestClient_BaseUrl(t *testing.T) {
	tests := []struct {
		name     string
		config   *Config
		expected string
	}{
		{
			name: "default base url",
			config: &Config{
				ApiKey:    "key",
				ApiSecret: "secret",
				DnsZone:   "example.com",
				ServiceId: "123",
			},
			expected: "https://rest.websupport.se",
		},
		{
			name: "custom base url",
			config: &Config{
				ApiKey:    "key",
				ApiSecret: "secret",
				DnsZone:   "example.com",
				ServiceId: "123",
				BaseUrl:   "https://api.example.com",
			},
			expected: "https://api.example.com",
		},
		{
			name: "custom base url with trailing slash",
			config: &Config{
				ApiKey:    "key",
				ApiSecret: "secret",
				DnsZone:   "example.com",
				ServiceId: "123",
				BaseUrl:   "https://api.example.com/",
			},
			expected: "https://api.example.com",
		},
        {
            name: "custom base url with whitespace",
            config: &Config{
                ApiKey:    "key",
                ApiSecret: "secret",
                DnsZone:   "example.com",
                ServiceId: "123",
                BaseUrl:   " https://api.example.com/\n",
            },
            expected: "https://api.example.com",
        },
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewClient(tt.config)
			if got := c.BaseUrl(); got != tt.expected {
				t.Errorf("Client.BaseUrl() = %v, want %v", got, tt.expected)
			}
		})
	}
}
