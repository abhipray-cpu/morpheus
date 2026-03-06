package database

import "time"

type Config struct {
	QueryTimeout       time.Duration
	DefaultQuery       string
	MaxConnections     int
	MaxIdleConnections int
	ConnectTimeout     time.Duration
}

func DefaultConfig() Config {
	return Config{
		QueryTimeout:       5 * time.Second,
		MaxConnections:     25,
		MaxIdleConnections: 5,
		ConnectTimeout:     3 * time.Second,
	}
}
