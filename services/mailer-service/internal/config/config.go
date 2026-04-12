package config

import "xyliving-be/shared/env"

type Config struct {
	MqUrl		string
	SmtpUsername string
	SmtpPassword string
	SmtpFrom string
	FeUrl string
}

func Load() *Config {
	return &Config{
		MqUrl: env.GetString("RABBITMQ_URL", "rbtmq"),
		SmtpUsername: env.GetString("SMTP_USER", "secret"),
		SmtpPassword: env.GetString("SMTP_PASS", "secret"),
		SmtpFrom: env.GetString("SMTP_FROM", "secret"),
		FeUrl: env.GetString("FE_URL", "secret"),
	}
}


