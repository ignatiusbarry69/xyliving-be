package config

import "xyliving-be/shared/env"

type Config struct {
	DbUrl		string
	MqUrl		string
	JwtSecret	string
	RpcPort		string
}

func Load() *Config {
	return &Config{
		DbUrl:     env.GetString("DATABASE_URL", "set-db-url"),
		MqUrl:     env.GetString("RABBITMQ_URL", "set-mq-url"),
		JwtSecret: env.GetString("JWT_SECRET", "secret"),
		RpcPort: env.GetString("AUTH_GRPC_PORT", ":9093"),
	}
}

