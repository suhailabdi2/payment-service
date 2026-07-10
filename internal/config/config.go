package config

import "os"

type Config struct {
	Port         string
	DBURL        string
	StripeSecret string
}

func Load() *Config {
	return &Config{
		Port:         os.Getenv("PORT"),
		DBURL:        os.Getenv("DATABASE_CONNECTION"),
		StripeSecret: os.Getenv("STRIPE_SECRET_KEY"),
	}
}
