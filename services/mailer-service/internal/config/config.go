package config

import "xyliving-be/shared/env"

type Config struct {
	MqUrl		string
}

func Load() *Config {
	return &Config{
		MqUrl: env.GetString("RABBITMQ_URL", "rbtmq"),
	}
}


