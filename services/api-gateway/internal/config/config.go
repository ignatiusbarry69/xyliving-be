package config

import "xyliving-be/shared/env"

type Config struct {
	AppPort     string
	AuthGRPCURL string
	JWTSecret   string
	RedisAddr   string
}

func Load() *Config {
	return &Config{
		AppPort:     env.GetString("APP_PORT", ":8081"),
		AuthGRPCURL: env.GetString("AUTH_GRPC_URL", "auth-service:9093"),
		JWTSecret:   env.GetString("JWT_SECRET", "rahasia"),
		RedisAddr:   env.GetString("REDIS_ADDR", "localhost:6379"),
	}
}
