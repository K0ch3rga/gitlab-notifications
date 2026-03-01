package config

type Config struct {
	Port          int
	TokenLength   int
	TokenAttempts int
}

func NewConfig() (*Config, error) {
	cfg := &Config{
		Port:          8080,
		TokenLength:   6,
		TokenAttempts: 30,
	}
	return cfg, nil
}

func (c Config) GetTokenLength() int {
	return c.TokenLength
}

func (c Config) GetTokenAttempts() int {
	return c.TokenAttempts
}
