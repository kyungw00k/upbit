// Package config loads runtime configuration.
// API keys are read from environment variables only and are never stored on disk.
package config

import "os"

// Config 애플리케이션 설정
type Config struct {
	AccessKey string
	SecretKey string
}

// Load 환경변수에서 설정 로드
func Load() (*Config, error) {
	return &Config{
		AccessKey: os.Getenv("UPBIT_ACCESS_KEY"),
		SecretKey: os.Getenv("UPBIT_SECRET_KEY"),
	}, nil
}
