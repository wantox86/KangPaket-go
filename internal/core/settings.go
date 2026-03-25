// Package core berisi business logic utama: HTTP client, profile manager, settings, dan runner.
package core

import (
	"encoding/json"
	"kangpaket/internal/config"
	"os"
)

// Settings menyimpan pengaturan global aplikasi.
type Settings struct {
	DefaultTimeout    float64 `json:"default_timeout"`
	FollowRedirects   bool    `json:"follow_redirects"`
	VerifySSL         bool    `json:"verify_ssl"`
	MaxResponseSizeMB int     `json:"max_response_size_mb"`
	Theme             string  `json:"theme"`
	FontSize          int     `json:"font_size"`
	DefaultCollection string  `json:"default_collection"`
	ProxyEnabled      bool    `json:"proxy_enabled"`
	ProxyHTTP         string  `json:"proxy_http"`
	ProxyHTTPS        string  `json:"proxy_https"`
}

// LoadSettings membaca settings dari path. Jika file tidak ada, kembalikan defaults.
func LoadSettings(path string) (*Settings, error) {
	s := &Settings{}
	s.ResetToDefaults()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return s, err
	}

	if err := json.Unmarshal(data, s); err != nil {
		return s, err
	}
	return s, nil
}

// Save menulis settings ke path dalam format JSON.
func (s *Settings) Save(path string) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// ResetToDefaults mengatur semua field ke nilai default.
func (s *Settings) ResetToDefaults() {
	s.DefaultTimeout = config.DefaultTimeout
	s.FollowRedirects = true
	s.VerifySSL = true
	s.MaxResponseSizeMB = config.DefaultMaxResponseMB
	s.Theme = config.DefaultTheme
	s.FontSize = config.DefaultFontSize
	s.DefaultCollection = config.DefaultCollection
	s.ProxyEnabled = false
	s.ProxyHTTP = ""
	s.ProxyHTTPS = ""
}
